package enterpriseidentity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/enterprise"
	"github.com/Wei-Shaw/sub2api/internal/enterpriseallocation"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

const (
	workbenchDefaultPage     = 1
	workbenchDefaultPageSize = 20
	workbenchMaxPageSize     = 100
)

// defaultAuditEventCondition 让管理列表默认聚焦成功的企业管理变更；安全自助和拒绝记录仍保留在追加审计中，填写审计筛选条件后可查询。
const defaultAuditEventCondition = `COALESCE(payload->>'result', payload->>'status', 'success') = 'success'
	AND event_type IN (
		'enterprise.created', 'enterprise.disabled', 'enterprise.enabled', 'enterprise.host_updated',
		'subscription.activated',
		'department.created', 'department.deleted',
		'employee.created', 'employee.updated', 'employee.terminated', 'employee.password_reset_by_admin',
		'allocation.credit_changed',
		'key.employee_create', 'key.employee_disable', 'key.employee_rotate',
		'brand.updated', 'brand.background_updated'
	)`

type WorkbenchHandler struct {
	owner *Handler
}

func NewWorkbenchHandler(owner *Handler) *WorkbenchHandler {
	return &WorkbenchHandler{owner: owner}
}

type workbenchQuery struct {
	DepartmentID *int64
	EmployeeID   *int64
	APIKeyID     *int64
	Model        string
	WindowType   string
	WindowAnchor *time.Time
	StartAt      *time.Time
	EndAt        *time.Time
	Page         int
	PageSize     int
}

type WorkbenchEmployeeSummary struct {
	EmployeeID       int64  `json:"employee_id"`
	Email            string `json:"email"`
	DepartmentID     *int64 `json:"department_id,omitempty"`
	Requests         int64  `json:"requests"`
	ConfiguredCredit string `json:"configured_credit"`
	UsageCredit      string `json:"usage_credit"`
	RemainingCredit  string `json:"remaining_credit"`
	OverageCredit    string `json:"overage_credit"`
	Recommendation   string `json:"recommendation"`
}

type WorkbenchUsageTrendPoint struct {
	At          time.Time `json:"at"`
	Requests    int64     `json:"requests"`
	UsageCredit string    `json:"usage_credit"`
}

type WorkbenchSummary struct {
	BillingMode                string                     `json:"billing_mode"`
	RemainingBalance           *string                    `json:"remaining_balance,omitempty"`
	AllocatedTotal             string                     `json:"allocated_total,omitempty"`
	AllocatedRemainingTotal    string                     `json:"allocated_remaining_total,omitempty"`
	UnallocatedBalance         *string                    `json:"unallocated_balance,omitempty"`
	TotalOverageCredit         string                     `json:"total_overage_credit,omitempty"`
	TotalUsageCredit           string                     `json:"total_usage_credit"`
	TotalRequests              int64                      `json:"total_requests"`
	EmployeeCount              int64                      `json:"employee_count"`
	ActiveEmployeeCount        int64                      `json:"active_employee_count"`
	SubscriptionID             *int64                     `json:"subscription_id,omitempty"`
	SubscriptionStatus         string                     `json:"subscription_status"`
	SubscriptionPlan           string                     `json:"subscription_plan"`
	SubscriptionExpiresAt      *time.Time                 `json:"subscription_expires_at,omitempty"`
	WeeklyResetAt              *time.Time                 `json:"weekly_reset_at,omitempty"`
	EnterprisePoolLimit        string                     `json:"enterprise_pool_limit"`
	EnterprisePoolUsed         string                     `json:"enterprise_pool_used"`
	EnterprisePoolRemaining    string                     `json:"enterprise_pool_remaining"`
	EnterprisePoolExhausted    bool                       `json:"enterprise_pool_exhausted"`
	PoolSourceStatus           string                     `json:"pool_source_status"`
	PoolSource                 string                     `json:"pool_source"`
	PoolWindowType             string                     `json:"pool_window_type"`
	PoolWindowAnchor           *time.Time                 `json:"pool_window_anchor,omitempty"`
	PoolObservedAt             *time.Time                 `json:"pool_observed_at,omitempty"`
	ScheduledSubscriptionPlan  string                     `json:"scheduled_subscription_plan,omitempty"`
	ScheduledSubscriptionSince *time.Time                 `json:"scheduled_subscription_since,omitempty"`
	EmployeeSummaries          []WorkbenchEmployeeSummary `json:"employee_summaries"`
	UsageTrend                 []WorkbenchUsageTrendPoint `json:"usage_trend"`
}

type WorkbenchUsageRow struct {
	AttributionID        int64      `json:"attribution_id"`
	UsageLogID           int64      `json:"usage_log_id"`
	EmployeeID           *int64     `json:"employee_id,omitempty"`
	EmployeeEmail        string     `json:"employee_email,omitempty"`
	DepartmentID         *int64     `json:"department_id,omitempty"`
	APIKeyID             int64      `json:"api_key_id"`
	APIKeyMasked         string     `json:"api_key_masked"`
	Model                string     `json:"model,omitempty"`
	WindowType           string     `json:"window_type"`
	WindowAnchor         *time.Time `json:"window_anchor,omitempty"`
	RequestAt            time.Time  `json:"request_at"`
	Classification       string     `json:"classification"`
	AssignmentGeneration int64      `json:"assignment_generation"`
	UsageCredit          string     `json:"usage_credit"`
	ConfiguredCredit     string     `json:"configured_credit"`
}

type WorkbenchAuditEvent struct {
	ID         int64          `json:"id"`
	EventType  string         `json:"event_type"`
	EntityType string         `json:"entity_type"`
	EntityID   *int64         `json:"entity_id,omitempty"`
	Result     string         `json:"result"`
	Reason     string         `json:"reason,omitempty"`
	Payload    map[string]any `json:"payload"`
	ActorRef   string         `json:"actor_ref"`
	CreatedAt  time.Time      `json:"created_at"`
}

func (h *WorkbenchHandler) registerRoutes(admin *gin.RouterGroup) {
	workbench := admin.Group("/workbench")
	workbench.GET("/summary", h.summary)
	workbench.GET("/usage", h.usage)
	workbench.GET("/audit-events", h.auditEvents)
	// 兼容直接以资源命名的客户端，保持同一认证和查询实现。
	admin.GET("/usage", h.usage)
	admin.GET("/audit-events", h.auditEvents)
}

func (h *WorkbenchHandler) summary(c *gin.Context) {
	claims := mustClaims(c)
	query, ok := parseWorkbenchQuery(c, false)
	if !ok {
		return
	}
	result, err := h.getSummary(c.Request.Context(), claims.EnterpriseID, query)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, result)
}

func (h *WorkbenchHandler) usage(c *gin.Context) {
	claims := mustClaims(c)
	query, ok := parseWorkbenchQuery(c, true)
	if !ok {
		return
	}
	items, total, err := h.listUsage(c.Request.Context(), claims.EnterpriseID, query)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Paginated(c, items, total, query.Page, query.PageSize)
}

func (h *WorkbenchHandler) auditEvents(c *gin.Context) {
	claims := mustClaims(c)
	query, ok := parseWorkbenchQuery(c, true)
	if !ok {
		return
	}
	eventType := strings.TrimSpace(c.Query("event_type"))
	entityType := strings.TrimSpace(c.Query("entity_type"))
	actorRef := strings.TrimSpace(c.Query("actor_ref"))
	result := strings.TrimSpace(c.Query("result"))
	reason := strings.TrimSpace(c.Query("reason"))
	search := strings.TrimSpace(c.Query("search"))
	items, total, err := h.listAuditEvents(c.Request.Context(), claims.EnterpriseID, query, eventType, entityType, actorRef, result, reason, search)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Paginated(c, items, total, query.Page, query.PageSize)
}

func parseWorkbenchQuery(c *gin.Context, requirePage bool) (workbenchQuery, bool) {
	q := workbenchQuery{Page: workbenchDefaultPage, PageSize: workbenchDefaultPageSize}
	for name, target := range map[string]**int64{
		"department_id": &q.DepartmentID,
		"employee_id":   &q.EmployeeID,
		"api_key_id":    &q.APIKeyID,
	} {
		raw := strings.TrimSpace(c.Query(name))
		if raw == "" {
			continue
		}
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 {
			response.BadRequest(c, "invalid "+name)
			return workbenchQuery{}, false
		}
		*target = &value
	}

	q.Model = strings.TrimSpace(c.Query("model"))

	q.WindowType = strings.TrimSpace(c.Query("window_type"))
	if q.WindowType != "" && q.WindowType != "week" && q.WindowType != "balance" {
		response.BadRequest(c, "invalid window_type")
		return workbenchQuery{}, false
	}
	windowAnchor, ok := parseOptionalTime(c, "window_anchor")
	if !ok {
		return workbenchQuery{}, false
	}
	q.WindowAnchor = windowAnchor
	if q.WindowAnchor != nil && q.WindowType == "" {
		response.BadRequest(c, "window_type is required with window_anchor")
		return workbenchQuery{}, false
	}
	q.StartAt, ok = parseOptionalTime(c, "start_at")
	if !ok {
		return workbenchQuery{}, false
	}
	q.EndAt, ok = parseOptionalTime(c, "end_at")
	if !ok {
		return workbenchQuery{}, false
	}
	if q.StartAt != nil && q.EndAt != nil && !q.StartAt.Before(*q.EndAt) {
		response.BadRequest(c, "end_at must be after start_at")
		return workbenchQuery{}, false
	}
	if requirePage {
		var valid bool
		q.Page, valid = parsePositiveQuery(c, "page", workbenchDefaultPage)
		if !valid {
			return workbenchQuery{}, false
		}
		q.PageSize, valid = parsePositiveQuery(c, "page_size", workbenchDefaultPageSize)
		if !valid {
			return workbenchQuery{}, false
		}
		if q.PageSize > workbenchMaxPageSize {
			q.PageSize = workbenchMaxPageSize
		}
	}
	return q, true
}

func parseOptionalTime(c *gin.Context, name string) (*time.Time, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	value, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		response.BadRequest(c, "invalid "+name)
		return nil, false
	}
	return &value, true
}

func parsePositiveQuery(c *gin.Context, name string, fallback int) (int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		response.BadRequest(c, "invalid "+name)
		return fallback, false
	}
	return value, true
}

type workbenchSQLScope struct {
	where string
	args  []any
}

func buildWorkbenchUsageScope(enterpriseID int64, q workbenchQuery, currentWeek *currentEnterpriseWeek) workbenchSQLScope {
	conditions := []string{"attribution.enterprise_id = $1"}
	args := []any{enterpriseID}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if q.DepartmentID != nil {
		add("employee.department_id = $%d", *q.DepartmentID)
	}
	if q.EmployeeID != nil {
		add("attribution.employee_id = $%d", *q.EmployeeID)
	}
	if q.APIKeyID != nil {
		add("attribution.api_key_id = $%d", *q.APIKeyID)
	}
	if q.Model != "" {
		add("usage_log.model = $%d", q.Model)
	}
	if q.WindowType != "" {
		add("attribution.window_type = $%d", q.WindowType)
	} else {
		// 一条请求会落三条窗口快照；未指定窗口时用周快照作为唯一统计口径。
		conditions = append(conditions, "attribution.window_type = 'week'")
	}
	if q.WindowAnchor != nil {
		add("attribution.window_anchor = $%d", *q.WindowAnchor)
	}
	if q.StartAt != nil {
		add("attribution.request_at >= $%d", *q.StartAt)
	}
	if q.EndAt != nil {
		add("attribution.request_at < $%d", *q.EndAt)
	}
	if q.WindowAnchor == nil && q.StartAt == nil && q.EndAt == nil && currentWeek != nil {
		add("attribution.subscription_id = $%d", currentWeek.SubscriptionID)
		add("attribution.window_anchor = $%d", currentWeek.Anchor)
	}
	return workbenchSQLScope{where: strings.Join(conditions, " AND "), args: args}
}

func (h *WorkbenchHandler) loadEnterpriseBillingSummary(ctx context.Context, enterpriseID int64) (string, *string, error) {
	var billingMode string
	var remainingBalance sql.NullString
	err := h.owner.service.db.QueryRowContext(ctx, `
		SELECT billing_mode,
		       CASE WHEN billing_mode = 'balance' THEN
		           (SELECT balance::text FROM users WHERE id = dedicated_upstream_user_id AND deleted_at IS NULL)
		       END
		FROM enterprises
		WHERE id = $1
	`, enterpriseID).Scan(&billingMode, &remainingBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return "subscription", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	if billingMode == "" {
		billingMode = "subscription"
	}
	if !remainingBalance.Valid {
		return billingMode, nil, nil
	}
	bal := remainingBalance.String
	return billingMode, &bal, nil
}

func buildBalanceWorkbenchUsageScope(enterpriseID int64, q workbenchQuery) workbenchSQLScope {
	conditions := []string{"attribution.enterprise_id = $1", "attribution.window_type = 'balance'"}
	args := []any{enterpriseID}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if q.DepartmentID != nil {
		add("employee.department_id = $%d", *q.DepartmentID)
	}
	if q.EmployeeID != nil {
		add("attribution.employee_id = $%d", *q.EmployeeID)
	}
	if q.APIKeyID != nil {
		add("attribution.api_key_id = $%d", *q.APIKeyID)
	}
	if q.Model != "" {
		add("usage_log.model = $%d", q.Model)
	}
	if q.StartAt != nil {
		add("attribution.request_at >= $%d", *q.StartAt)
	}
	if q.EndAt != nil {
		add("attribution.request_at < $%d", *q.EndAt)
	}
	return workbenchSQLScope{where: strings.Join(conditions, " AND "), args: args}
}

func (h *WorkbenchHandler) getBalanceSummary(ctx context.Context, enterpriseID int64, q workbenchQuery, remainingBalance *string) (*WorkbenchSummary, error) {
	result := &WorkbenchSummary{
		BillingMode:             "balance",
		RemainingBalance:        remainingBalance,
		TotalUsageCredit:        "0",
		EnterprisePoolLimit:     "0",
		EnterprisePoolUsed:      "0",
		EnterprisePoolRemaining: "0",
		PoolSourceStatus:        "unavailable",
		PoolSource:              "upstream balance",
		PoolWindowType:          "balance",
		EmployeeSummaries:       make([]WorkbenchEmployeeSummary, 0),
		UsageTrend:              make([]WorkbenchUsageTrendPoint, 0),
	}
	if remainingBalance != nil {
		result.PoolSourceStatus = "available"
		result.EnterprisePoolRemaining = *remainingBalance
		if bal, err := decimal.NewFromString(strings.TrimSpace(*remainingBalance)); err == nil && !bal.IsPositive() {
			result.EnterprisePoolExhausted = true
		}
	}

	scope := buildBalanceWorkbenchUsageScope(enterpriseID, q)
	if err := h.owner.service.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(COALESCE(usage_log.actual_cost, 0)), 0)::text, COUNT(*)
		FROM enterprise_usage_attributions AS attribution
		LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
		LEFT JOIN enterprise_employees AS employee
		  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
		WHERE `+scope.where, scope.args...).Scan(&result.TotalUsageCredit, &result.TotalRequests); err != nil {
		return nil, err
	}

	activeArgs := []any{enterpriseID}
	activeWhere := "enterprise_id = $1 AND status = 'active'"
	if q.DepartmentID != nil {
		activeArgs = append(activeArgs, *q.DepartmentID)
		activeWhere += " AND department_id = $2"
	}
	if err := h.owner.service.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM enterprise_employees WHERE `+activeWhere, activeArgs...).Scan(&result.ActiveEmployeeCount); err != nil {
		return nil, err
	}

	var allocated, remaining, overage decimal.Decimal
	if err := h.owner.service.db.QueryRowContext(ctx, `WITH cumulative AS (`+enterprise.BalanceUsage+`)
		SELECT COALESCE(SUM(a.amount), 0),
		       COALESCE(SUM(GREATEST(COALESCE(a.amount, 0) - COALESCE(u.used, 0), 0)), 0),
		       COALESCE(SUM(GREATEST(COALESCE(u.used, 0) - COALESCE(a.amount, 0), 0)), 0)
		FROM enterprise_employees e
		LEFT JOIN enterprise_balance_allocations a ON a.enterprise_id = e.enterprise_id AND a.employee_id = e.id
		LEFT JOIN cumulative u ON u.employee_id = e.id
		WHERE e.enterprise_id = $1`, enterpriseID).Scan(&allocated, &remaining, &overage); err != nil {
		return nil, err
	}
	result.AllocatedTotal, result.AllocatedRemainingTotal, result.TotalOverageCredit = allocated.String(), remaining.String(), overage.String()
	if remainingBalance != nil {
		value := decimalMaxDifference(*remainingBalance, result.AllocatedRemainingTotal)
		result.UnallocatedBalance = &value
	}

	rows, err := h.owner.service.db.QueryContext(ctx, `
		WITH cumulative AS (`+enterprise.BalanceUsage+`), filtered AS (
			SELECT attribution.employee_id, COUNT(*) AS requests, COALESCE(SUM(usage_log.actual_cost), 0) AS used
			FROM enterprise_usage_attributions AS attribution
			LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
			JOIN enterprise_employees AS employee ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
			WHERE `+scope.where+` AND attribution.classification = 'employee'
			GROUP BY attribution.employee_id
		)
		SELECT employee.id, COALESCE(employee.current_email, employee.email, ''), employee.department_id,
		       COALESCE(f.requests, 0), COALESCE(f.used, 0)::text, COALESCE(a.amount, 0)::text,
		       GREATEST(COALESCE(a.amount, 0) - COALESCE(c.used, 0), 0)::text,
		       GREATEST(COALESCE(c.used, 0) - COALESCE(a.amount, 0), 0)::text,
		       COUNT(*) OVER ()
		FROM enterprise_employees employee
		LEFT JOIN enterprise_balance_allocations a ON a.enterprise_id = employee.enterprise_id AND a.employee_id = employee.id
		LEFT JOIN filtered f ON f.employee_id = employee.id
		LEFT JOIN cumulative c ON c.employee_id = employee.id
		WHERE employee.enterprise_id = $1 AND (a.id IS NOT NULL OR f.employee_id IS NOT NULL)
		  AND ($`+strconv.Itoa(len(scope.args)+1)+`::bigint IS NULL OR employee.department_id = $`+strconv.Itoa(len(scope.args)+1)+`)
		  AND ($`+strconv.Itoa(len(scope.args)+2)+`::bigint IS NULL OR employee.id = $`+strconv.Itoa(len(scope.args)+2)+`)
		ORDER BY COALESCE(f.used, 0) DESC, employee.id LIMIT 100`, append(scope.args, q.DepartmentID, q.EmployeeID)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item WorkbenchEmployeeSummary
		if err := rows.Scan(&item.EmployeeID, &item.Email, &item.DepartmentID, &item.Requests, &item.UsageCredit,
			&item.ConfiguredCredit, &item.RemainingCredit, &item.OverageCredit, &result.EmployeeCount); err != nil {
			return nil, err
		}
		result.EmployeeSummaries = append(result.EmployeeSummaries, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	trendRows, err := h.owner.service.db.QueryContext(ctx, `
		SELECT DATE_TRUNC('day', attribution.request_at),
		       COUNT(*), COALESCE(SUM(COALESCE(usage_log.actual_cost, 0)), 0)::text
		FROM enterprise_usage_attributions AS attribution
		LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
		LEFT JOIN enterprise_employees AS employee
		  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
		WHERE `+scope.where+`
		GROUP BY 1 ORDER BY 1`, scope.args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = trendRows.Close() }()
	for trendRows.Next() {
		var point WorkbenchUsageTrendPoint
		if err := trendRows.Scan(&point.At, &point.Requests, &point.UsageCredit); err != nil {
			return nil, err
		}
		result.UsageTrend = append(result.UsageTrend, point)
	}
	return result, trendRows.Err()
}

func (h *WorkbenchHandler) getSummary(ctx context.Context, enterpriseID int64, q workbenchQuery) (*WorkbenchSummary, error) {
	billingMode, remainingBalance, err := h.loadEnterpriseBillingSummary(ctx, enterpriseID)
	if err != nil {
		return nil, err
	}
	if billingMode == "balance" {
		return h.getBalanceSummary(ctx, enterpriseID, q, remainingBalance)
	}

	result := &WorkbenchSummary{
		BillingMode:             "subscription",
		TotalUsageCredit:        "0",
		EnterprisePoolLimit:     "0",
		EnterprisePoolUsed:      "0",
		EnterprisePoolRemaining: "0",
		PoolSourceStatus:        "unavailable",
		PoolSource:              "upstream subscription",
		PoolWindowType:          "week",
		EmployeeSummaries:       make([]WorkbenchEmployeeSummary, 0),
		UsageTrend:              make([]WorkbenchUsageTrendPoint, 0),
	}
	var currentWeek *currentEnterpriseWeek
	if q.WindowAnchor == nil && q.StartAt == nil && q.EndAt == nil {
		var err error
		currentWeek, err = h.owner.service.resolveCurrentEnterpriseWeek(ctx, enterpriseID)
		if err != nil {
			return nil, err
		}
		if currentWeek == nil {
			// The subscription is not eligible to provide a current pool (it may
			// be expired or unavailable), but its expiry is still useful context.
			// This read does not revive any historical usage or reset countdown.
			return h.populateUnavailableSubscription(ctx, enterpriseID, result)
		}
		// 当前周解析是无筛选工作台的权威订阅范围。总池、到期时间和下次
		// 周重置都从这个同一条上游订阅派生，不能回退到历史归因或观测快照。
		subscriptionID := currentWeek.SubscriptionID
		windowAnchor := currentWeek.Anchor
		expiresAt := currentWeek.ExpiresAt
		result.SubscriptionID = &subscriptionID
		result.PoolWindowAnchor = &windowAnchor
		result.SubscriptionExpiresAt = &expiresAt
		result.WeeklyResetAt = currentWeek.WeeklyResetAt(h.owner.service.now())
	}
	scope := buildWorkbenchUsageScope(enterpriseID, q, currentWeek)
	if err := h.owner.service.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(COALESCE(usage_log.actual_cost, 0)), 0)::text, COUNT(*)
		FROM enterprise_usage_attributions AS attribution
		LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
		LEFT JOIN enterprise_employees AS employee
		  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
		WHERE `+scope.where, scope.args...).Scan(&result.TotalUsageCredit, &result.TotalRequests); err != nil {
		return nil, err
	}
	activeArgs := []any{enterpriseID}
	activeWhere := "enterprise_id = $1 AND status = 'active'"
	if q.DepartmentID != nil {
		activeArgs = append(activeArgs, *q.DepartmentID)
		activeWhere += " AND department_id = $2"
	}
	if err := h.owner.service.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM enterprise_employees WHERE `+activeWhere, activeArgs...).Scan(&result.ActiveEmployeeCount); err != nil {
		return nil, err
	}
	// 员工额度面板与计数必须同源：无筛选（当前权威周）时以在职员工为基表，
	// 仅有额度分配、尚无调用的员工也要出现，否则「N 名员工有用量」实际表达的是
	// 「本周有调用」，会把已配置额度的员工误报为不存在。
	summaryQuery, countQuery, summaryArgs := buildEmployeeSummaryQueries(enterpriseID, q, currentWeek, scope)
	if err := h.owner.service.db.QueryRowContext(ctx, countQuery, summaryArgs...).Scan(&result.EmployeeCount); err != nil {
		return nil, err
	}

	rows, err := h.owner.service.db.QueryContext(ctx, summaryQuery, summaryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var item WorkbenchEmployeeSummary
		var departmentID sql.NullInt64
		if err := rows.Scan(&item.EmployeeID, &item.Email, &departmentID, &item.Requests, &item.ConfiguredCredit, &item.UsageCredit, &item.RemainingCredit, &item.OverageCredit); err != nil {
			return nil, err
		}
		item.DepartmentID = nullableInt64(departmentID)
		// overage 由数据库 NUMERIC 定长 ::text 输出，零值形态不固定（"0" 或 "0.00000000"），
		// 必须按数值语义判断；解析失败视为无法确认，保留人工核对提示。
		item.Recommendation = "当前额度分配范围内"
		if overage, err := decimal.NewFromString(item.OverageCredit); err != nil || overage.IsPositive() {
			item.Recommendation = "核对个人超用，并按业务需要调整额度分配"
		}
		result.EmployeeSummaries = append(result.EmployeeSummaries, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var poolStatus, plan, subscriptionStatus sql.NullString
	var poolLimit, poolUsed, poolRemaining sql.NullString
	var poolExhausted sql.NullBool
	var poolAnchor sql.NullTime
	var subscriptionID sql.NullInt64
	poolJoin := `enterprise_subscription.enterprise_id = enterprise.id AND enterprise_subscription.status = 'active'`
	poolArgs := []any{enterpriseID}
	if currentWeek != nil {
		// 订阅轮换期间，池额度必须与 usage 和返回给分配控件的订阅保持一致。
		poolJoin += ` AND enterprise_subscription.id = $2`
		poolArgs = append(poolArgs, currentWeek.SubscriptionID)
	}
	if err := h.owner.service.db.QueryRowContext(ctx, `
		SELECT enterprise_subscription.id,
		       CASE WHEN enterprise_subscription.id IS NULL OR upstream_subscription.id IS NULL
		                 OR subscription_group.weekly_limit_usd IS NULL OR subscription_group.weekly_limit_usd <= 0
		            THEN 'unavailable' ELSE 'available' END,
		       COALESCE(subscription_group.name, ''), COALESCE(upstream_subscription.status, ''),
		       COALESCE(CASE WHEN subscription_group.weekly_limit_usd > 0 THEN subscription_group.weekly_limit_usd END, 0)::NUMERIC(20, 8)::text,
		       COALESCE(upstream_subscription.weekly_usage_usd, 0)::NUMERIC(20, 8)::text,
		       CASE WHEN subscription_group.weekly_limit_usd IS NULL OR subscription_group.weekly_limit_usd <= 0 THEN '0'
		            ELSE GREATEST(subscription_group.weekly_limit_usd - COALESCE(upstream_subscription.weekly_usage_usd, 0), 0)::NUMERIC(20, 8)::text END,
		       (subscription_group.weekly_limit_usd IS NOT NULL AND subscription_group.weekly_limit_usd > 0
		        AND COALESCE(upstream_subscription.weekly_usage_usd, 0) >= subscription_group.weekly_limit_usd),
		       upstream_subscription.weekly_window_start
		FROM enterprises AS enterprise
		LEFT JOIN enterprise_subscriptions AS enterprise_subscription
			  ON `+poolJoin+`
		LEFT JOIN user_subscriptions AS upstream_subscription
		  ON upstream_subscription.id = enterprise_subscription.upstream_user_subscription_id
		 AND upstream_subscription.user_id = enterprise.dedicated_upstream_user_id
		 AND upstream_subscription.deleted_at IS NULL
		LEFT JOIN groups AS subscription_group ON subscription_group.id = upstream_subscription.group_id
			WHERE enterprise.id = $1`, poolArgs...).Scan(
		&subscriptionID, &poolStatus, &plan, &subscriptionStatus, &poolLimit, &poolUsed, &poolRemaining, &poolExhausted, &poolAnchor); err != nil {
		return nil, err
	}
	if poolStatus.Valid {
		result.PoolSourceStatus = poolStatus.String
	}
	if currentWeek == nil {
		result.SubscriptionID = nullableInt64(subscriptionID)
	}
	result.SubscriptionPlan = plan.String
	result.SubscriptionStatus = subscriptionStatus.String
	if poolLimit.Valid {
		result.EnterprisePoolLimit = poolLimit.String
	}
	if poolUsed.Valid {
		result.EnterprisePoolUsed = poolUsed.String
	}
	if poolRemaining.Valid {
		result.EnterprisePoolRemaining = poolRemaining.String
	}
	result.EnterprisePoolExhausted = poolExhausted.Valid && poolExhausted.Bool
	if poolAnchor.Valid && currentWeek == nil {
		anchor := poolAnchor.Time
		result.PoolWindowAnchor = &anchor
	}
	observedSubscriptionID := subscriptionID
	if currentWeek != nil {
		observedSubscriptionID = sql.NullInt64{Int64: currentWeek.SubscriptionID, Valid: true}
	}
	if observedSubscriptionID.Valid {
		var observedAt sql.NullTime
		if err := h.owner.service.db.QueryRowContext(ctx, `
			SELECT observed_at
			FROM enterprise_subscription_windows
			WHERE enterprise_id = $1 AND subscription_id = $2
			ORDER BY observed_weekly_window_start DESC, observed_at DESC
				LIMIT 1`, enterpriseID, observedSubscriptionID.Int64).Scan(&observedAt); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if observedAt.Valid {
			observed := observedAt.Time
			result.PoolObservedAt = &observed
		}
	}

	var scheduledPlan sql.NullString
	var scheduledSince sql.NullTime
	if err := h.owner.service.db.QueryRowContext(ctx, `
		SELECT COALESCE(subscription_group.name, ''), enterprise_subscription.created_at
		FROM enterprise_subscriptions AS enterprise_subscription
		JOIN enterprises AS enterprise ON enterprise.id = enterprise_subscription.enterprise_id
		LEFT JOIN user_subscriptions AS upstream_subscription
		  ON upstream_subscription.id = enterprise_subscription.upstream_user_subscription_id
		 AND upstream_subscription.user_id = enterprise.dedicated_upstream_user_id
		 AND upstream_subscription.deleted_at IS NULL
		LEFT JOIN groups AS subscription_group ON subscription_group.id = upstream_subscription.group_id
		WHERE enterprise_subscription.enterprise_id = $1 AND enterprise_subscription.status = 'scheduled'
		ORDER BY enterprise_subscription.created_at DESC
		LIMIT 1`, enterpriseID).Scan(&scheduledPlan, &scheduledSince); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if scheduledSince.Valid {
		result.ScheduledSubscriptionPlan = scheduledPlan.String
		since := scheduledSince.Time
		result.ScheduledSubscriptionSince = &since
	}
	if q.WindowType != "" && q.WindowType != "week" {
		// 当前产品契约只冻结 weekly 总池；其他窗口的 usage 可以查询，但不得借用 weekly 权威值。
		result.PoolSourceStatus = "unavailable"
		result.EnterprisePoolLimit = "0"
		result.EnterprisePoolUsed = "0"
		result.EnterprisePoolRemaining = "0"
		result.EnterprisePoolExhausted = false
		result.PoolWindowAnchor = nil
	}

	granularity := "hour"
	if q.WindowType == "" || q.WindowType == "week" {
		granularity = "day"
	}
	trendRows, err := h.owner.service.db.QueryContext(ctx, `
		SELECT DATE_TRUNC('`+granularity+`', attribution.request_at),
		       COUNT(*), COALESCE(SUM(COALESCE(usage_log.actual_cost, 0)), 0)::text
		FROM enterprise_usage_attributions AS attribution
		LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
		LEFT JOIN enterprise_employees AS employee
		  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
		WHERE `+scope.where+`
		GROUP BY 1 ORDER BY 1`, scope.args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = trendRows.Close() }()
	for trendRows.Next() {
		var point WorkbenchUsageTrendPoint
		if err := trendRows.Scan(&point.At, &point.Requests, &point.UsageCredit); err != nil {
			return nil, err
		}
		result.UsageTrend = append(result.UsageTrend, point)
	}
	return result, trendRows.Err()
}

func (h *WorkbenchHandler) populateUnavailableSubscription(ctx context.Context, enterpriseID int64, result *WorkbenchSummary) (*WorkbenchSummary, error) {
	var plan, status sql.NullString
	var expiresAt sql.NullTime
	err := h.owner.service.db.QueryRowContext(ctx, `
		SELECT COALESCE(subscription_group.name, ''), COALESCE(upstream_subscription.status, ''),
		       upstream_subscription.expires_at
		FROM enterprises AS enterprise
		JOIN enterprise_subscriptions AS enterprise_subscription
		  ON enterprise_subscription.enterprise_id = enterprise.id
		 AND enterprise_subscription.status = 'active'
		JOIN user_subscriptions AS upstream_subscription
		  ON upstream_subscription.id = enterprise_subscription.upstream_user_subscription_id
		 AND upstream_subscription.user_id = enterprise.dedicated_upstream_user_id
		 AND upstream_subscription.deleted_at IS NULL
		LEFT JOIN groups AS subscription_group ON subscription_group.id = upstream_subscription.group_id
		WHERE enterprise.id = $1 AND enterprise.status = 'active'
		ORDER BY upstream_subscription.expires_at DESC, enterprise_subscription.id DESC
		LIMIT 1`, enterpriseID).Scan(&plan, &status, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	result.SubscriptionPlan = plan.String
	result.SubscriptionStatus = status.String
	if expiresAt.Valid {
		expires := expiresAt.Time.UTC()
		result.SubscriptionExpiresAt = &expires
	}
	return result, nil
}

// buildEmployeeSummaryQueries 返回员工额度面板的列表与计数 SQL（含各自参数）。
// 无筛选的当前权威周以在职员工为基表，把「有额度或无调用」作为纳入条件；
// 显式按 api_key/model 筛选用量时仍只保留有匹配用量的员工，避免把筛选结果扩大成全员。
// 其他筛选窗口（window_anchor/start_at/end_at）没有权威订阅周语义，沿用只读用量的旧口径。
func buildEmployeeSummaryQueries(
	enterpriseID int64,
	q workbenchQuery,
	week *currentEnterpriseWeek,
	scope workbenchSQLScope,
) (summarySQL, countSQL string, args []any) {
	if week == nil {
		return buildEmployeeSummaryQuery(scope), buildEmployeeCountQuery(scope), scope.args
	}

	args = []any{enterpriseID, week.SubscriptionID, week.Anchor}
	usageConditions := []string{
		"attribution.enterprise_id = $1",
		"attribution.window_type = 'week'",
		"attribution.subscription_id = $2",
		"attribution.window_anchor = $3",
		"attribution.employee_id IS NOT NULL",
	}
	employeeConditions := []string{
		"employee.enterprise_id = $1",
		"employee.status = 'active'",
	}
	if q.DepartmentID != nil {
		args = append(args, *q.DepartmentID)
		position := len(args)
		usageConditions = append(usageConditions, fmt.Sprintf("employee.department_id = $%d", position))
		employeeConditions = append(employeeConditions, fmt.Sprintf("employee.department_id = $%d", position))
	}
	if q.EmployeeID != nil {
		args = append(args, *q.EmployeeID)
		position := len(args)
		usageConditions = append(usageConditions, fmt.Sprintf("attribution.employee_id = $%d", position))
		employeeConditions = append(employeeConditions, fmt.Sprintf("employee.id = $%d", position))
	}
	if q.APIKeyID != nil {
		args = append(args, *q.APIKeyID)
		usageConditions = append(usageConditions, fmt.Sprintf("attribution.api_key_id = $%d", len(args)))
	}
	if q.Model != "" {
		args = append(args, q.Model)
		usageConditions = append(usageConditions, fmt.Sprintf("usage_log.model = $%d", len(args)))
	}

	// api_key/model 是纯用量维度：没有匹配调用的员工不应凭「有额度」留在结果里。
	inclusion := "(COALESCE(allocation.amount, 0) > 0 OR COALESCE(usage.requests, 0) > 0)"
	if q.APIKeyID != nil || q.Model != "" {
		inclusion = "COALESCE(usage.requests, 0) > 0"
	}

	base := `
		FROM enterprise_employees AS employee
		LEFT JOIN employee_window_usage AS usage ON usage.employee_id = employee.id
		LEFT JOIN LATERAL (` + enterpriseallocation.EffectiveWeeklyAllocationQuery(
		"employee.enterprise_id", "$2", "employee.id", "$3",
	) + `) AS allocation ON TRUE
		WHERE ` + strings.Join(employeeConditions, " AND ") + ` AND ` + inclusion

	usageCTE := `
		WITH employee_window_usage AS (
			SELECT attribution.employee_id,
			       COUNT(*) AS requests,
			       COALESCE(SUM(COALESCE(usage_log.actual_cost, 0)), 0) AS usage_credit
			FROM enterprise_usage_attributions AS attribution
			LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
			LEFT JOIN enterprise_employees AS employee
			  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
			WHERE ` + strings.Join(usageConditions, " AND ") + `
			GROUP BY attribution.employee_id
		)`

	summarySQL = usageCTE + `
		SELECT employee.id, COALESCE(employee.current_email, employee.email, ''), employee.department_id,
		       COALESCE(usage.requests, 0),
		       COALESCE(allocation.amount, 0)::NUMERIC(20, 8)::text,
		       COALESCE(usage.usage_credit, 0)::NUMERIC(20, 8)::text,
		       GREATEST(COALESCE(allocation.amount, 0) - COALESCE(usage.usage_credit, 0), 0)::NUMERIC(20, 8)::text,
		       GREATEST(COALESCE(usage.usage_credit, 0) - COALESCE(allocation.amount, 0), 0)::NUMERIC(20, 8)::text` +
		base + `
		ORDER BY COALESCE(usage.usage_credit, 0) DESC, employee.id
		LIMIT 100`

	countSQL = usageCTE + `
		SELECT COUNT(*)` + base
	return summarySQL, countSQL, args
}

// buildEmployeeCountQuery 是显式历史窗口的计数口径：与只读用量的摘要查询同源。
func buildEmployeeCountQuery(scope workbenchSQLScope) string {
	return `
		SELECT COUNT(DISTINCT attribution.employee_id)
		FROM enterprise_usage_attributions AS attribution
		LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
		LEFT JOIN enterprise_employees AS employee
		  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
		WHERE ` + scope.where + ` AND attribution.employee_id IS NOT NULL`
}

func buildEmployeeSummaryQuery(scope workbenchSQLScope) string {
	return `
		WITH employee_window_usage AS (
			SELECT attribution.enterprise_id, attribution.employee_id,
			       COALESCE(employee.current_email, employee.email, '') AS email,
			       employee.department_id, attribution.subscription_id,
			       attribution.window_type, attribution.window_anchor,
			       COUNT(*) AS requests,
			       COALESCE(SUM(COALESCE(usage_log.actual_cost, 0)), 0) AS usage_credit
			FROM enterprise_usage_attributions AS attribution
			LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
			LEFT JOIN enterprise_employees AS employee
			  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
			WHERE ` + scope.where + ` AND attribution.employee_id IS NOT NULL
			GROUP BY attribution.enterprise_id, attribution.employee_id,
			         COALESCE(employee.current_email, employee.email, ''), employee.department_id,
			         attribution.subscription_id, attribution.window_type, attribution.window_anchor
		)
		SELECT usage.employee_id, usage.email, usage.department_id,
		       SUM(usage.requests), COALESCE(SUM(allocation.amount), 0)::text,
		       COALESCE(SUM(usage.usage_credit), 0)::text,
		       GREATEST(COALESCE(SUM(allocation.amount), 0) - COALESCE(SUM(usage.usage_credit), 0), 0)::text,
		       GREATEST(COALESCE(SUM(usage.usage_credit), 0) - COALESCE(SUM(allocation.amount), 0), 0)::text
		FROM employee_window_usage AS usage
		LEFT JOIN LATERAL (` + enterpriseallocation.EffectiveWeeklyAllocationQuery(
		"usage.enterprise_id", "usage.subscription_id", "usage.employee_id", "usage.window_anchor",
	) + `) AS allocation ON TRUE
		GROUP BY usage.employee_id, usage.email, usage.department_id
		ORDER BY SUM(usage.usage_credit) DESC, usage.employee_id
		LIMIT 100`
}

func (h *WorkbenchHandler) listUsage(ctx context.Context, enterpriseID int64, q workbenchQuery) ([]WorkbenchUsageRow, int64, error) {
	var billingMode string
	err := h.owner.service.db.QueryRowContext(ctx, `SELECT billing_mode FROM enterprises WHERE id = $1`, enterpriseID).Scan(&billingMode)
	if errors.Is(err, sql.ErrNoRows) {
		billingMode = "subscription"
	} else if err != nil {
		return nil, 0, err
	}

	var scope workbenchSQLScope
	if billingMode == "balance" {
		scope = buildBalanceWorkbenchUsageScope(enterpriseID, q)
	} else {
		var currentWeek *currentEnterpriseWeek
		if q.WindowAnchor == nil && q.StartAt == nil && q.EndAt == nil {
			currentWeek, err = h.owner.service.resolveCurrentEnterpriseWeek(ctx, enterpriseID)
			if err != nil {
				return nil, 0, err
			}
			if currentWeek == nil {
				return []WorkbenchUsageRow{}, 0, nil
			}
		}
		scope = buildWorkbenchUsageScope(enterpriseID, q, currentWeek)
	}
	var total int64
	countQuery := `SELECT COUNT(*) FROM enterprise_usage_attributions AS attribution
		LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
		LEFT JOIN enterprise_employees AS employee
		  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
		WHERE ` + scope.where
	if err := h.owner.service.db.QueryRowContext(ctx, countQuery, scope.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limitPos := len(scope.args) + 1
	offsetPos := len(scope.args) + 2
	args := append(append([]any{}, scope.args...), q.PageSize, (q.Page-1)*q.PageSize)
	configuredExpr := `COALESCE((` + enterpriseallocation.EffectiveWeeklyAllocationQuery(
		"attribution.enterprise_id", "attribution.subscription_id", "attribution.employee_id", "attribution.window_anchor",
	) + `), '0')`
	if billingMode == "balance" {
		configuredExpr = `COALESCE((SELECT a.amount FROM enterprise_balance_allocations a
			WHERE a.enterprise_id = attribution.enterprise_id AND a.employee_id = attribution.employee_id), 0)::text`
	}
	rows, err := h.owner.service.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT attribution.id, attribution.usage_log_id, attribution.employee_id,
		       COALESCE(employee.current_email, employee.email, ''), employee.department_id,
		       attribution.api_key_id,
		       CASE WHEN LENGTH(api_key.key) <= 10 THEN '********'
		            ELSE SUBSTRING(api_key.key FROM 1 FOR 6) || '...' || RIGHT(api_key.key, 4) END,
		       COALESCE(usage_log.model, ''),
		       attribution.window_type, attribution.window_anchor, attribution.request_at,
		       attribution.classification, attribution.assignment_generation,
		       COALESCE(usage_log.actual_cost, 0)::text,
		       %s
		FROM enterprise_usage_attributions AS attribution
		LEFT JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
		LEFT JOIN enterprise_employees AS employee
		  ON employee.enterprise_id = attribution.enterprise_id AND employee.id = attribution.employee_id
		LEFT JOIN api_keys AS api_key ON api_key.id = attribution.api_key_id
		WHERE %s
		ORDER BY attribution.request_at DESC, attribution.id DESC
		LIMIT $%d OFFSET $%d`, configuredExpr, scope.where, limitPos, offsetPos), args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]WorkbenchUsageRow, 0)
	for rows.Next() {
		var item WorkbenchUsageRow
		var employeeID, departmentID sql.NullInt64
		var windowAnchor sql.NullTime
		if err := rows.Scan(&item.AttributionID, &item.UsageLogID, &employeeID, &item.EmployeeEmail,
			&departmentID, &item.APIKeyID, &item.APIKeyMasked, &item.Model, &item.WindowType, &windowAnchor,
			&item.RequestAt, &item.Classification, &item.AssignmentGeneration, &item.UsageCredit,
			&item.ConfiguredCredit); err != nil {
			return nil, 0, err
		}
		item.EmployeeID = nullableInt64(employeeID)
		item.DepartmentID = nullableInt64(departmentID)
		if windowAnchor.Valid {
			anchor := windowAnchor.Time
			item.WindowAnchor = &anchor
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func hasAuditFilters(q workbenchQuery, eventType, entityType, actorRef, result, reason, search string) bool {
	return q.EmployeeID != nil || q.DepartmentID != nil || q.APIKeyID != nil ||
		q.WindowType != "" || q.WindowAnchor != nil || q.StartAt != nil || q.EndAt != nil ||
		eventType != "" || entityType != "" || actorRef != "" || result != "" || reason != "" || search != ""
}

func (h *WorkbenchHandler) listAuditEvents(ctx context.Context, enterpriseID int64, q workbenchQuery, eventType, entityType, actorRef, result, reason, search string) ([]WorkbenchAuditEvent, int64, error) {
	conditions := []string{"enterprise_id = $1"}
	args := []any{enterpriseID}
	if !hasAuditFilters(q, eventType, entityType, actorRef, result, reason, search) {
		conditions = append(conditions, defaultAuditEventCondition)
	}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if q.EmployeeID != nil {
		args = append(args, *q.EmployeeID)
		position := len(args)
		conditions = append(conditions, fmt.Sprintf("payload->>'employee_id' = $%d::text", position))
	}
	if q.APIKeyID != nil {
		args = append(args, *q.APIKeyID)
		position := len(args)
		conditions = append(conditions, fmt.Sprintf("(entity_type = 'api_key' AND (entity_id = $%d OR payload->>'api_key_id' = $%d::text OR payload->>'previous_api_key_id' = $%d::text))", position, position, position))
	}
	if q.DepartmentID != nil {
		args = append(args, *q.DepartmentID)
		position := len(args)
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM enterprise_employees AS employee_filter
			WHERE employee_filter.enterprise_id = enterprise_audit_events.enterprise_id
			  AND employee_filter.department_id = $%d
			  AND enterprise_audit_events.payload->>'employee_id' = $%d::text
		)`, position, position))
	}
	if q.WindowType != "" {
		add("payload->>'window_type' = $%d", q.WindowType)
	}
	if q.WindowAnchor != nil {
		add("NULLIF(payload->>'window_anchor', '')::timestamptz = $%d", *q.WindowAnchor)
	}
	if eventType != "" {
		add("event_type = $%d", eventType)
	}
	if entityType != "" {
		add("entity_type = $%d", entityType)
	}
	if actorRef != "" {
		add("actor_ref = $%d", actorRef)
	}
	if result != "" {
		args = append(args, result)
		position := len(args)
		conditions = append(conditions, fmt.Sprintf("COALESCE(payload->>'result', payload->>'status', 'success') = $%d", position))
	}
	if reason != "" {
		add("payload->>'reason' ILIKE '%%' || $%d || '%%'", reason)
	}
	if search != "" {
		args = append(args, search)
		position := len(args)
		conditions = append(conditions, fmt.Sprintf("(event_type ILIKE '%%' || $%d || '%%' OR entity_type ILIKE '%%' || $%d || '%%' OR actor_ref ILIKE '%%' || $%d || '%%' OR payload::text ILIKE '%%' || $%d || '%%')", position, position, position, position))
	}
	if q.StartAt != nil {
		add("created_at >= $%d", *q.StartAt)
	}
	if q.EndAt != nil {
		add("created_at < $%d", *q.EndAt)
	}
	where := strings.Join(conditions, " AND ")
	var total int64
	if err := h.owner.service.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM enterprise_audit_events WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	listArgs := append(append([]any{}, args...), q.PageSize, (q.Page-1)*q.PageSize)
	rows, err := h.owner.service.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, event_type, entity_type, entity_id,
		       COALESCE(payload->>'result', payload->>'status', 'success'),
		       COALESCE(payload->>'reason', ''), payload, actor_ref, created_at
		FROM enterprise_audit_events
		WHERE %s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d`, where, limitPos, offsetPos), listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]WorkbenchAuditEvent, 0)
	for rows.Next() {
		var item WorkbenchAuditEvent
		var entityID sql.NullInt64
		var payload []byte
		if err := rows.Scan(&item.ID, &item.EventType, &item.EntityType, &entityID, &item.Result, &item.Reason, &payload, &item.ActorRef, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		item.EntityID = nullableInt64(entityID)
		item.ActorRef = sanitizeAuditActorRef(item.ActorRef)
		item.Payload = sanitizeAuditPayload(payload)
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func sanitizeAuditActorRef(actorRef string) string {
	if strings.Contains(strings.ToLower(actorRef), "session") {
		return "enterprise_actor"
	}
	return actorRef
}

func nullableInt64(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

// auditPayloadFieldWhitelist enumerates every payload field any audit writer
// in this codebase is known to emit. The detail drawer must never render a
// field outside this set — unknown/unexpected keys are dropped rather than
// passed through, so a future audit writer that accidentally includes a
// secret-bearing field fails closed instead of leaking it.
var auditPayloadFieldWhitelist = map[string]struct{}{
	"result": {}, "reason": {},
	"employee_id": {}, "department_id": {}, "api_key_id": {},
	"subscription_id": {}, "upstream_subscription_id": {}, "upstream_group_id": {},
	"upstream_user_subscription_id": {}, "enterprise_subscription_id": {}, "action": {},
	"cancelled_subscription_id": {}, "scheduled_subscription_id": {},
	"previous_assignment_id": {}, "new_assignment_id": {},
	"previous_api_key_id": {}, "previous_masked_key": {}, "masked_key": {},
	"window_type": {}, "window_anchor": {},
	"previous_window_start": {}, "observed_window_start": {},
	"assignment_segment_boundary": {},
	"expected_version":            {}, "current_version": {}, "actual_version": {}, "version": {}, "credit": {},
	"name": {}, "status": {}, "affected_employees": {},
	"initial": {}, "keys_disabled": {}, "fields": {},
	"previous_portal_host": {}, "portal_host": {},
	"previous_seat_count": {}, "seat_count": {},
	"previous_dedicated_upstream_user_concurrency": {}, "dedicated_upstream_user_concurrency": {},
	"content_type": {}, "size_bytes": {}, "storage_backend": {}, "slot": {}, "scope": {},
	"allow_employee_allocation_overcommit": {}, "previous_allow_employee_allocation_overcommit": {},
	"quota": {}, "quota_used": {},
	"rate_limit_5h": {}, "rate_limit_1d": {}, "rate_limit_7d": {},
	"usage_5h": {}, "usage_1d": {}, "usage_7d": {},
	"window_5h_start": {}, "window_1d_start": {}, "window_7d_start": {},
}

func sanitizeAuditPayload(raw []byte) map[string]any {
	var decoded map[string]any
	if len(raw) == 0 || json.Unmarshal(raw, &decoded) != nil {
		return map[string]any{}
	}
	sanitized := make(map[string]any, len(decoded))
	for key, value := range decoded {
		if _, allowed := auditPayloadFieldWhitelist[key]; !allowed {
			continue
		}
		sanitized[key] = value
	}
	return sanitized
}
