package enterprise

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

var (
	ErrAllocationVersionConflict          = errors.New("enterprise allocation version conflict")
	ErrActorRefRequired                   = errors.New("enterprise actor ref is required")
	ErrReasonRequired                     = errors.New("enterprise allocation reason is required")
	ErrEnterpriseOwnership                = errors.New("enterprise upstream ownership mismatch")
	ErrObservedWindowConflict             = errors.New("enterprise observed window conflict")
	ErrObservedWindowMismatch             = errors.New("enterprise observed window does not match upstream")
	ErrKeyGenerationRevoked               = errors.New("enterprise api key generation was revoked")
	ErrKeyAlreadyAssigned                 = errors.New("enterprise api key is assigned to another employee")
	ErrUsageAttributionMismatch           = errors.New("enterprise usage attribution snapshot mismatch")
	ErrInvalidWindowType                  = errors.New("invalid enterprise allocation window type")
	ErrInvalidWindowAnchor                = errors.New("invalid enterprise allocation window anchor")
	ErrEnterpriseAccessDenied             = errors.New("enterprise allocation access denied")
	ErrEmployeeAllocationLimitUnavailable = errors.New("enterprise allocation limit is unavailable; refresh the active subscription before increasing employee allocation")
	ErrEmployeeAllocationTotalExceeded    = errors.New("employee allocation total exceeds the enterprise pool; reduce another employee allocation or enable over-allocation")
)

const (
	WindowTypeDay   = "day"
	WindowTypeWeek  = "week"
	WindowTypeMonth = "month"

	AllocationWarningOverallocated = "allocated credit exceeds the authoritative subscription limit"
)

type Repository struct {
	db                   *sql.DB
	authCacheInvalidator AuthCacheInvalidator
}

type AuthCacheInvalidator interface {
	InvalidateAuthCacheByKey(ctx context.Context, key string)
}

type Allocation struct {
	ID                 int64     `json:"id"`
	EnterpriseID       int64     `json:"enterprise_id"`
	SubscriptionID     int64     `json:"subscription_id"`
	WeeklyWindowAnchor time.Time `json:"-"`
	WindowType         string    `json:"window_type"`
	WindowAnchor       time.Time `json:"window_anchor"`
	EmployeeID         int64     `json:"employee_id"`
	Credit             string    `json:"credit"`
	Amount             string    `json:"-"`
	Version            int64     `json:"version"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	ActorRef           string    `json:"actor_ref,omitempty"`
}

type AllocationPolicy struct {
	EnterpriseID                      int64 `json:"enterprise_id"`
	AllowEmployeeAllocationOvercommit bool  `json:"allow_employee_allocation_overcommit"`
}

type UpdateAllocationPolicyParams struct {
	RequesterUserID                   int64
	EnterpriseID                      int64
	AllowEmployeeAllocationOvercommit bool
}

type CreateAllocationParams struct {
	EnterpriseID       int64
	SubscriptionID     int64
	WeeklyWindowAnchor time.Time
	EmployeeID         int64
	Amount             string
	Reason             string
	ActorRef           string
}

type ReviseAllocationParams struct {
	AllocationID    int64
	ExpectedVersion int64
	Amount          string
	Reason          string
	ActorRef        string
}

type AllocationUsageSummaryQuery struct {
	RequesterUserID    int64
	EnterpriseID       int64
	SubscriptionID     int64
	WeeklyWindowAnchor time.Time
	EmployeeID         int64
	WindowType         string
	WindowAnchor       time.Time
}

type SetAllocationParams struct {
	RequesterUserID int64
	EnterpriseID    int64
	SubscriptionID  int64
	EmployeeID      int64
	WindowType      string
	WindowAnchor    time.Time
	Credit          string
	Amount          string
	ExpectedVersion int64
	Reason          string
}

type AllocationUsageSummary struct {
	AllocationID       int64   `json:"allocation_id"`
	AllocationVersion  int64   `json:"allocation_version"`
	ConfiguredCredit   string  `json:"configured_credit"`
	UsageCredit        string  `json:"usage_credit"`
	RemainingCredit    string  `json:"remaining_credit"`
	OverageCredit      string  `json:"overage_credit"`
	AllocatedTotal     string  `json:"allocated_total"`
	AuthoritativeLimit *string `json:"authoritative_limit"`
	OverallocatedBy    string  `json:"overallocated_by"`
	Warning            string  `json:"warning,omitempty"`
}

type ListSubscriptionAllocationsQuery struct {
	RequesterUserID int64
	EnterpriseID    int64
	SubscriptionID  int64
	WindowType      string
	WindowAnchor    time.Time
}

type AllocationListItem struct {
	EmployeeID        int64  `json:"employee_id"`
	Email             string `json:"email"`
	DepartmentID      *int64 `json:"department_id,omitempty"`
	AllocationID      int64  `json:"allocation_id"`
	AllocationVersion int64  `json:"allocation_version"`
	ConfiguredCredit  string `json:"configured_credit"`
	UsageCredit       string `json:"usage_credit"`
	RemainingCredit   string `json:"remaining_credit"`
	OverageCredit     string `json:"overage_credit"`
	Status            string `json:"status"`
}

const (
	AllocationStatusNormal  = "normal"
	AllocationStatusOverage = "overage"
)

type AllocationListResult struct {
	SubscriptionID     int64                `json:"subscription_id"`
	WindowType         string               `json:"window_type"`
	WindowAnchor       time.Time            `json:"window_anchor"`
	AuthoritativeLimit *string              `json:"authoritative_limit"`
	AllocatedTotal     string               `json:"allocated_total"`
	UnallocatedTotal   string               `json:"unallocated_total"`
	OverallocatedBy    string               `json:"overallocated_by"`
	PoolSourceStatus   string               `json:"pool_source_status"`
	Warning            string               `json:"warning,omitempty"`
	Items              []AllocationListItem `json:"items"`
}

type ReplaceScheduledSubscriptionParams struct {
	EnterpriseID           int64
	UpstreamSubscriptionID int64
	ActorRef               string
}

type ScheduledSubscriptionReplacement struct {
	ScheduledSubscriptionID int64
	CancelledSubscriptionID *int64
}

type ObserveWeeklyWindowParams struct {
	EnterpriseID           int64
	UpstreamSubscriptionID int64
	ExpectedWindowStart    *time.Time
	ObservedWindowStart    *time.Time
	ActorRef               string
}

type ObservedWeeklyWindowResult struct {
	Advanced           bool
	CurrentWindowStart *time.Time
}

type RebindKeyAssignmentParams struct {
	EnterpriseID           int64
	EmployeeID             int64
	APIKeyID               int64
	UpstreamSubscriptionID int64
	ActorRef               string
}

type KeyAssignment struct {
	ID                     int64
	EnterpriseID           int64
	EmployeeID             int64
	APIKeyID               int64
	UpstreamSubscriptionID int64
	UpstreamGroupID        int64
	Generation             int64
	AssignedAt             time.Time
}

type RevokeKeyGenerationParams struct {
	EnterpriseID int64
	APIKeyID     int64
	ActorRef     string
}

type CreateUsageAttributionParams struct {
	EnterpriseID       int64
	SubscriptionID     int64
	EmployeeID         *int64
	UsageLogID         int64
	WeeklyWindowAnchor time.Time
	Classification     string
}

type CreateUsageAttributionSnapshotParams struct {
	RequesterUserID        int64
	EnterpriseID           int64
	SubscriptionID         int64
	EmployeeID             *int64
	APIKeyID               int64
	UsageLogID             int64
	UpstreamSubscriptionID int64
	RequestAt              time.Time
	DailyWindowAnchor      time.Time
	WeeklyWindowAnchor     time.Time
	MonthlyWindowAnchor    time.Time
	Classification         string
}

type UsageAttribution struct {
	ID                   int64
	EnterpriseID         int64
	SubscriptionID       int64
	EmployeeID           *int64
	APIKeyID             int64
	UsageLogID           int64
	AssignmentGeneration int64
	WindowType           string
	WindowAnchor         time.Time
	WeeklyWindowAnchor   time.Time
	RequestAt            time.Time
	Classification       string
	CreatedAt            time.Time
}

type AllocationRevision struct {
	ID             int64
	AllocationID   int64
	Version        int64
	PreviousAmount *string
	NewAmount      string
	Reason         string
	ActorRef       string
	CreatedAt      time.Time
}

type AuditEvent struct {
	ID         int64
	EventType  string
	EntityType string
	EntityID   *int64
	Payload    json.RawMessage
	ActorRef   string
	CreatedAt  time.Time
}

func NewRepository(db *sql.DB, authCacheInvalidator AuthCacheInvalidator) *Repository {
	if authCacheInvalidator == nil {
		panic("enterprise auth cache invalidator is required")
	}
	return &Repository{db: db, authCacheInvalidator: authCacheInvalidator}
}

func ValidateAllocationWindow(windowType string, windowAnchor time.Time) error {
	if windowType != WindowTypeDay && windowType != WindowTypeWeek && windowType != WindowTypeMonth {
		return ErrInvalidWindowType
	}
	if windowAnchor.IsZero() {
		return ErrInvalidWindowAnchor
	}
	return nil
}

func (r *Repository) GetAllocationPolicy(ctx context.Context, requesterUserID, enterpriseID int64) (*AllocationPolicy, error) {
	policy := &AllocationPolicy{EnterpriseID: enterpriseID}
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(allow_employee_allocation_overcommit, FALSE)
		FROM enterprises
		WHERE id = $1 AND status = 'active' AND billing_mode = 'subscription'
		  AND ($2 = 0 OR dedicated_upstream_user_id = $2)
	`, enterpriseID, requesterUserID).Scan(&policy.AllowEmployeeAllocationOvercommit)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnterpriseAccessDenied
	}
	if err != nil {
		return nil, err
	}
	return policy, nil
}

func (r *Repository) UpdateAllocationPolicy(ctx context.Context, params UpdateAllocationPolicyParams) (*AllocationPolicy, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	policy := &AllocationPolicy{EnterpriseID: params.EnterpriseID}
	var previous bool
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(allow_employee_allocation_overcommit, FALSE)
		FROM enterprises
		WHERE id = $1 AND status = 'active' AND billing_mode = 'subscription'
		  AND ($2 = 0 OR dedicated_upstream_user_id = $2)
		FOR UPDATE
	`, params.EnterpriseID, params.RequesterUserID).Scan(&previous)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnterpriseAccessDenied
	}
	if err != nil {
		return nil, err
	}
	if previous != params.AllowEmployeeAllocationOvercommit {
		if _, err = tx.ExecContext(ctx, `
			UPDATE enterprises SET allow_employee_allocation_overcommit = $2, updated_at = NOW() WHERE id = $1
		`, params.EnterpriseID, params.AllowEmployeeAllocationOvercommit); err != nil {
			return nil, err
		}
		payload, marshalErr := json.Marshal(map[string]any{
			"result": "success", "previous_allow_employee_allocation_overcommit": previous,
			"allow_employee_allocation_overcommit": params.AllowEmployeeAllocationOvercommit,
		})
		if marshalErr != nil {
			return nil, marshalErr
		}
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO enterprise_audit_events (enterprise_id, event_type, entity_type, entity_id, payload, actor_ref)
			VALUES ($1, 'allocation.overcommit_policy_changed', 'enterprise', $1, $2::jsonb, $3)
		`, params.EnterpriseID, payload, fmt.Sprintf("user:%d", params.RequesterUserID)); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	policy.AllowEmployeeAllocationOvercommit = params.AllowEmployeeAllocationOvercommit
	return policy, nil
}

func (r *Repository) SetAllocation(ctx context.Context, params SetAllocationParams) (*Allocation, error) {
	var err error
	params.Reason, err = NormalizeAllocationReason(params.Reason)
	if err != nil {
		return nil, err
	}
	if err := ValidateAllocationWindow(params.WindowType, params.WindowAnchor); err != nil {
		return nil, err
	}
	requestedCredit := params.Credit
	if requestedCredit == "" {
		requestedCredit = params.Amount
	}
	credit, err := NormalizeAmount(requestedCredit)
	if err != nil {
		return nil, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Keep allocation changes in the same lock order as employee-key lifecycle
	// and billing: employee, enterprise, assignment/key, subscription, window
	// allocation. Do not add locks after the subscription row is held.
	var ignoredEmployeeID int64
	if err = tx.QueryRowContext(ctx, `
		SELECT id FROM enterprise_employees
		WHERE enterprise_id = $1 AND id = $2 AND status = 'active'
		FOR UPDATE`, params.EnterpriseID, params.EmployeeID).Scan(&ignoredEmployeeID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrEnterpriseAccessDenied
		}
		return nil, err
	}
	var dedicatedUserID int64
	if err = tx.QueryRowContext(ctx, `
		SELECT dedicated_upstream_user_id FROM enterprises
		WHERE id = $1 AND status = 'active' AND billing_mode = 'subscription' FOR UPDATE`, params.EnterpriseID).Scan(&dedicatedUserID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrEnterpriseAccessDenied
		}
		return nil, err
	}
	if dedicatedUserID != params.RequesterUserID {
		return nil, ErrEnterpriseAccessDenied
	}
	var activeKeyID sql.NullInt64
	var activeKey string
	err = tx.QueryRowContext(ctx, `
		SELECT assignment.api_key_id, api_key.key
		FROM enterprise_key_assignments AS assignment
		JOIN api_keys AS api_key ON api_key.id = assignment.api_key_id AND api_key.deleted_at IS NULL
		WHERE assignment.enterprise_id = $1 AND assignment.employee_id = $2 AND assignment.status = 'active'
		ORDER BY assignment.generation DESC, assignment.assigned_at DESC, assignment.id DESC
		LIMIT 1 FOR UPDATE OF assignment, api_key`, params.EnterpriseID, params.EmployeeID).Scan(&activeKeyID, &activeKey)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	var canonicalAnchorValue sql.NullTime
	var authoritativeLimit sql.NullString
	err = tx.QueryRowContext(ctx, `
			SELECT CASE $1::text
				WHEN 'day' THEN upstream_subscription.daily_window_start
				WHEN 'week' THEN upstream_subscription.weekly_window_start
				WHEN 'month' THEN upstream_subscription.monthly_window_start
			END,
			CASE $1::text
				WHEN 'day' THEN CASE WHEN subscription_group.daily_limit_usd > 0 THEN subscription_group.daily_limit_usd END
				WHEN 'week' THEN CASE WHEN subscription_group.weekly_limit_usd > 0 THEN subscription_group.weekly_limit_usd END
				WHEN 'month' THEN CASE WHEN subscription_group.monthly_limit_usd > 0 THEN subscription_group.monthly_limit_usd END
			END::NUMERIC(20,8)::text
			FROM enterprise_subscriptions AS enterprise_subscription
			JOIN user_subscriptions AS upstream_subscription
		  ON upstream_subscription.id = enterprise_subscription.upstream_user_subscription_id
			 AND upstream_subscription.user_id = $4
			 AND upstream_subscription.deleted_at IS NULL
			JOIN groups AS subscription_group ON subscription_group.id = upstream_subscription.group_id
		WHERE enterprise_subscription.enterprise_id = $2
		  AND enterprise_subscription.id = $3
			  AND enterprise_subscription.status = 'active'
			FOR UPDATE OF enterprise_subscription, upstream_subscription
		`, params.WindowType, params.EnterpriseID, params.SubscriptionID,
		dedicatedUserID).Scan(&canonicalAnchorValue, &authoritativeLimit)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnterpriseAccessDenied
	}
	if err != nil {
		return nil, err
	}
	if !canonicalAnchorValue.Valid {
		return nil, ErrInvalidWindowAnchor
	}
	canonicalAnchor := canonicalAnchorValue.Time.UTC()
	if !params.WindowAnchor.UTC().Equal(canonicalAnchor) {
		return nil, ErrInvalidWindowAnchor
	}

	allocation := &Allocation{}
	var previousAmount sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT id, amount::text, version, created_at, updated_at
		FROM enterprise_weekly_allocations
		WHERE enterprise_id = $1 AND subscription_id = $2 AND employee_id = $3
		  AND window_type = $4 AND window_anchor = $5
		FOR UPDATE
	`, params.EnterpriseID, params.SubscriptionID, params.EmployeeID,
		params.WindowType, canonicalAnchor).Scan(
		&allocation.ID, &previousAmount, &allocation.Version, &allocation.CreatedAt, &allocation.UpdatedAt,
	)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		var previousVersion int64
		previousErr := tx.QueryRowContext(ctx, `
			SELECT amount::text, version
			FROM enterprise_weekly_allocations
			WHERE enterprise_id = $1 AND subscription_id = $2 AND employee_id = $3
			  AND window_type = $4 AND window_anchor < $5
			ORDER BY window_anchor DESC, version DESC
			LIMIT 1
			FOR UPDATE
		`, params.EnterpriseID, params.SubscriptionID, params.EmployeeID,
			params.WindowType, canonicalAnchor).Scan(&previousAmount, &previousVersion)
		if previousErr != nil && !errors.Is(previousErr, sql.ErrNoRows) {
			return nil, previousErr
		}
		if (errors.Is(previousErr, sql.ErrNoRows) && params.ExpectedVersion != 0) ||
			(previousErr == nil && params.ExpectedVersion != previousVersion) {
			r.recordAllocationVersionConflictAudit(ctx, params, previousVersion)
			return nil, ErrAllocationVersionConflict
		}
		newVersion := previousVersion + 1
		err = tx.QueryRowContext(ctx, `
				INSERT INTO enterprise_weekly_allocations (
					enterprise_id, subscription_id, employee_id, window_type, window_anchor, amount, version
				) VALUES ($1, $2, $3, $4, $5, $6::numeric, $7)
				RETURNING id, version, created_at, updated_at
			`, params.EnterpriseID, params.SubscriptionID, params.EmployeeID, params.WindowType,
			canonicalAnchor, credit, newVersion).Scan(
			&allocation.ID, &allocation.Version, &allocation.CreatedAt, &allocation.UpdatedAt,
		)
	case err != nil:
		return nil, err
	case allocation.Version != params.ExpectedVersion:
		r.recordAllocationVersionConflictAudit(ctx, params, allocation.Version)
		return nil, ErrAllocationVersionConflict
	default:
		err = tx.QueryRowContext(ctx, `
			UPDATE enterprise_weekly_allocations
			SET amount = $1::numeric, version = version + 1, updated_at = NOW()
			WHERE id = $2 AND version = $3
			RETURNING version, updated_at
		`, credit, allocation.ID, params.ExpectedVersion).Scan(&allocation.Version, &allocation.UpdatedAt)
	}
	if err != nil {
		return nil, err
	}
	var allowEmployeeAllocationOvercommit bool
	if err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(allow_employee_allocation_overcommit, FALSE)
		FROM enterprises WHERE id = $1
	`, params.EnterpriseID).Scan(&allowEmployeeAllocationOvercommit); err != nil {
		return nil, err
	}
	if !allowEmployeeAllocationOvercommit {
		previousCredit := decimal.Zero
		if previousAmount.Valid {
			previousCredit, err = decimal.NewFromString(previousAmount.String)
			if err != nil {
				return nil, err
			}
		}
		if creditValue, parseErr := decimal.NewFromString(credit); parseErr != nil {
			return nil, parseErr
		} else if creditValue.GreaterThan(previousCredit) {
			if !authoritativeLimit.Valid {
				return nil, ErrEmployeeAllocationLimitUnavailable
			}
			limit, parseErr := decimal.NewFromString(authoritativeLimit.String)
			if parseErr != nil {
				return nil, parseErr
			}
			var allocatedTotalText string
			if err = tx.QueryRowContext(ctx, `
				WITH latest_configurations AS (
					SELECT DISTINCT ON (employee_id) employee_id, amount
					FROM enterprise_weekly_allocations
					WHERE enterprise_id = $1 AND subscription_id = $2
					  AND window_type = $3 AND window_anchor <= $4
					ORDER BY employee_id, window_anchor DESC, version DESC
				)
				SELECT COALESCE(SUM(amount), 0)::NUMERIC(20,8)::text FROM latest_configurations
			`, params.EnterpriseID, params.SubscriptionID, params.WindowType, canonicalAnchor).Scan(&allocatedTotalText); err != nil {
				return nil, err
			}
			allocatedTotal, parseErr := decimal.NewFromString(allocatedTotalText)
			if parseErr != nil {
				return nil, parseErr
			}
			if allocatedTotal.GreaterThan(limit) {
				return nil, ErrEmployeeAllocationTotalExceeded
			}
		}
	}
	if params.WindowType == WindowTypeWeek && activeKeyID.Valid {
		if _, err = tx.ExecContext(ctx, `
			UPDATE api_keys
			SET rate_limit_7d = $1::numeric,
			    usage_7d = CASE WHEN window_7d_start = $2 THEN usage_7d ELSE 0 END,
			    window_7d_start = $2,
			    updated_at = NOW()
			WHERE id = $3 AND deleted_at IS NULL`, credit, canonicalAnchor, activeKeyID.Int64); err != nil {
			return nil, err
		}
	}

	allocation.EnterpriseID = params.EnterpriseID
	allocation.SubscriptionID = params.SubscriptionID
	allocation.EmployeeID = params.EmployeeID
	allocation.WindowType = params.WindowType
	allocation.WindowAnchor = canonicalAnchor
	allocation.WeeklyWindowAnchor = allocation.WindowAnchor
	allocation.Credit = credit
	allocation.Amount = credit
	actorRef := fmt.Sprintf("user:%d", params.RequesterUserID)
	allocation.ActorRef = actorRef
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_allocation_revisions (
			enterprise_id, allocation_id, version, previous_amount, new_amount, reason, actor_ref
		) VALUES ($1, $2, $3, $4::numeric, $5::numeric, $6, $7)
		`, allocation.EnterpriseID, allocation.ID, allocation.Version, previousAmount,
		allocation.Credit, params.Reason, actorRef); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]any{
		"employee_id": params.EmployeeID, "window_type": params.WindowType,
		"window_anchor": canonicalAnchor, "credit": allocation.Credit,
		"version": allocation.Version, "reason": params.Reason,
	})
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_audit_events (
			enterprise_id, event_type, entity_type, entity_id, payload, actor_ref
		) VALUES ($1, 'allocation.credit_changed', 'enterprise_allocation', $2, $3::jsonb, $4)
	`, allocation.EnterpriseID, allocation.ID, payload, actorRef); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if activeKeyID.Valid {
		r.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, activeKey)
	}
	return allocation, nil
}

// recordAllocationVersionConflictAudit best-effort logs a rejected allocation
// write to the append-only audit trail. It intentionally runs against r.db
// (not the caller's tx) because the caller's transaction is about to be
// rolled back on this conflict path.
func (r *Repository) recordAllocationVersionConflictAudit(ctx context.Context, params SetAllocationParams, actualVersion int64) {
	actorRef := fmt.Sprintf("user:%d", params.RequesterUserID)
	payload, err := json.Marshal(map[string]any{
		"result":           "rejected",
		"reason":           "version_conflict",
		"subscription_id":  params.SubscriptionID,
		"employee_id":      params.EmployeeID,
		"window_type":      params.WindowType,
		"expected_version": params.ExpectedVersion,
		"actual_version":   actualVersion,
	})
	if err != nil {
		return
	}
	_, _ = r.db.ExecContext(ctx, `
		INSERT INTO enterprise_audit_events (
			enterprise_id, event_type, entity_type, entity_id, payload, actor_ref
		) VALUES ($1, 'allocation.version_conflict', 'enterprise_allocation', NULL, $2::jsonb, $3)
	`, params.EnterpriseID, payload, actorRef)
}

// SHAN-322 audit: no production caller yet (tests only); live allocation writes
// go through SetAllocation. Kept as the R1 wiring target for the
// scheduled-subscription lifecycle (ADR-001 decision 3).
func (r *Repository) CreateAllocation(ctx context.Context, params CreateAllocationParams) (*Allocation, error) {
	params.ActorRef = strings.TrimSpace(params.ActorRef)
	if params.ActorRef == "" {
		return nil, ErrActorRefRequired
	}
	params.Reason = strings.TrimSpace(params.Reason)
	if params.Reason == "" {
		return nil, ErrReasonRequired
	}
	amount, err := NormalizeAmount(params.Amount)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	allocation := &Allocation{}
	err = tx.QueryRowContext(ctx, `
			INSERT INTO enterprise_weekly_allocations (
				enterprise_id, subscription_id, window_type, window_anchor, employee_id, amount, version
				) VALUES ($1, $2, 'week', $3, $4, $5::numeric, 1)
			RETURNING id, enterprise_id, subscription_id, window_anchor, employee_id,
		          amount::text, version, created_at, updated_at
	`, params.EnterpriseID, params.SubscriptionID, params.WeeklyWindowAnchor, params.EmployeeID, amount).Scan(
		&allocation.ID,
		&allocation.EnterpriseID,
		&allocation.SubscriptionID,
		&allocation.WeeklyWindowAnchor,
		&allocation.EmployeeID,
		&allocation.Amount,
		&allocation.Version,
		&allocation.CreatedAt,
		&allocation.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	allocation.Credit = allocation.Amount

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_allocation_revisions (
			enterprise_id, allocation_id, version, previous_amount, new_amount, reason, actor_ref
		) VALUES ($1, $2, $3, NULL, $4::numeric, $5, $6)
	`, allocation.EnterpriseID, allocation.ID, allocation.Version, allocation.Amount, params.Reason, params.ActorRef); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return allocation, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the actor-attributed allocation revision chain.
func (r *Repository) ReviseAllocation(ctx context.Context, params ReviseAllocationParams) (*Allocation, error) {
	params.ActorRef = strings.TrimSpace(params.ActorRef)
	if params.ActorRef == "" {
		return nil, ErrActorRefRequired
	}
	params.Reason = strings.TrimSpace(params.Reason)
	if params.Reason == "" {
		return nil, ErrReasonRequired
	}
	amount, err := NormalizeAmount(params.Amount)
	if err != nil {
		return nil, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	allocation := &Allocation{}
	var previousAmount string
	err = tx.QueryRowContext(ctx, `
			SELECT id, enterprise_id, subscription_id, window_anchor, employee_id,
		       amount::text, version, created_at, updated_at
		FROM enterprise_weekly_allocations
		WHERE id = $1
		FOR UPDATE
	`, params.AllocationID).Scan(
		&allocation.ID,
		&allocation.EnterpriseID,
		&allocation.SubscriptionID,
		&allocation.WeeklyWindowAnchor,
		&allocation.EmployeeID,
		&previousAmount,
		&allocation.Version,
		&allocation.CreatedAt,
		&allocation.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAllocationVersionConflict
	}
	if err != nil {
		return nil, err
	}
	if allocation.Version != params.ExpectedVersion {
		return nil, ErrAllocationVersionConflict
	}

	err = tx.QueryRowContext(ctx, `
		UPDATE enterprise_weekly_allocations
		SET amount = $1::numeric,
		    version = version + 1,
		    updated_at = NOW()
		WHERE id = $2 AND version = $3
			RETURNING id, enterprise_id, subscription_id, window_anchor, employee_id,
		          amount::text, version, created_at, updated_at
	`, amount, params.AllocationID, params.ExpectedVersion).Scan(
		&allocation.ID,
		&allocation.EnterpriseID,
		&allocation.SubscriptionID,
		&allocation.WeeklyWindowAnchor,
		&allocation.EmployeeID,
		&allocation.Amount,
		&allocation.Version,
		&allocation.CreatedAt,
		&allocation.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAllocationVersionConflict
	}
	if err != nil {
		return nil, err
	}
	allocation.Credit = allocation.Amount

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_allocation_revisions (
			enterprise_id, allocation_id, version, previous_amount, new_amount, reason, actor_ref
		) VALUES ($1, $2, $3, $4::numeric, $5::numeric, $6, $7)
	`, allocation.EnterpriseID, allocation.ID, allocation.Version, previousAmount, allocation.Amount, params.Reason, params.ActorRef); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return allocation, nil
}

func (r *Repository) GetAllocationUsageSummary(ctx context.Context, query AllocationUsageSummaryQuery) (*AllocationUsageSummary, error) {
	if query.WindowType == "" {
		query.WindowType = WindowTypeWeek
		query.WindowAnchor = query.WeeklyWindowAnchor
	}
	if err := ValidateAllocationWindow(query.WindowType, query.WindowAnchor); err != nil {
		return nil, err
	}

	var currentAnchor sql.NullTime
	var authoritativeLimit sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT CASE $4::text
				WHEN 'day' THEN upstream_subscription.daily_window_start
				WHEN 'week' THEN upstream_subscription.weekly_window_start
				WHEN 'month' THEN upstream_subscription.monthly_window_start
			END,
			CASE $4::text
				WHEN 'day' THEN CASE WHEN subscription_group.daily_limit_usd > 0 THEN subscription_group.daily_limit_usd END
				WHEN 'week' THEN CASE WHEN subscription_group.weekly_limit_usd > 0 THEN subscription_group.weekly_limit_usd END
				WHEN 'month' THEN CASE WHEN subscription_group.monthly_limit_usd > 0 THEN subscription_group.monthly_limit_usd END
			END::NUMERIC(20,8)::text
		FROM enterprise_subscriptions AS subscription
		JOIN enterprises AS enterprise
		  ON enterprise.id = subscription.enterprise_id
		JOIN enterprise_employees AS employee
		  ON employee.enterprise_id = subscription.enterprise_id
		 AND employee.id = $3
		JOIN user_subscriptions AS upstream_subscription
		  ON upstream_subscription.id = subscription.upstream_user_subscription_id
		 AND upstream_subscription.user_id = enterprise.dedicated_upstream_user_id
		 AND upstream_subscription.deleted_at IS NULL
		JOIN groups AS subscription_group ON subscription_group.id = upstream_subscription.group_id
		WHERE subscription.enterprise_id = $1
		  AND subscription.id = $2
		  AND ($5 = 0 OR enterprise.dedicated_upstream_user_id = $5)
		  AND enterprise.status = 'active'
		  AND enterprise.billing_mode = 'subscription'
	`, query.EnterpriseID, query.SubscriptionID, query.EmployeeID,
		query.WindowType, query.RequesterUserID).Scan(&currentAnchor, &authoritativeLimit)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnterpriseAccessDenied
	}
	if err != nil {
		return nil, err
	}

	anchorAllowed := currentAnchor.Valid && query.WindowAnchor.UTC().Equal(currentAnchor.Time.UTC())
	if !anchorAllowed {
		err = r.db.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM enterprise_weekly_allocations
				WHERE enterprise_id = $1 AND subscription_id = $2
				  AND window_type = $3 AND window_anchor = $4
			) OR EXISTS (
				SELECT 1 FROM enterprise_usage_attributions
				WHERE enterprise_id = $1 AND subscription_id = $2
				  AND window_type = $3 AND window_anchor = $4
			)
		`, query.EnterpriseID, query.SubscriptionID, query.WindowType, query.WindowAnchor.UTC()).Scan(&anchorAllowed)
		if err != nil {
			return nil, err
		}
	}
	if !anchorAllowed {
		return nil, ErrInvalidWindowAnchor
	}

	var authoritativeLimitArg any
	summary := &AllocationUsageSummary{}
	if authoritativeLimit.Valid {
		value := authoritativeLimit.String
		summary.AuthoritativeLimit = &value
		authoritativeLimitArg = value
	}
	err = r.db.QueryRowContext(ctx, `
		WITH latest_configurations AS (
				SELECT DISTINCT ON (employee_id) employee_id, id, amount, version
				FROM enterprise_weekly_allocations
			WHERE enterprise_id = $1 AND subscription_id = $2
			  AND window_type = $5 AND window_anchor <= $3
			ORDER BY employee_id, window_anchor DESC, version DESC
				), configured AS (
					SELECT COALESCE((SELECT id FROM latest_configurations WHERE employee_id = $4), 0) AS id,
					       COALESCE((SELECT version FROM latest_configurations WHERE employee_id = $4), 0) AS version,
					       COALESCE((SELECT amount FROM latest_configurations WHERE employee_id = $4), 0)::NUMERIC(20,8) AS amount
		), allocation_total AS (
			SELECT COALESCE(SUM(amount), 0)::NUMERIC(20,8) AS allocated_total
			FROM latest_configurations
		), usage_total AS (
			SELECT COALESCE(SUM(usage_log.actual_cost), 0)::NUMERIC(20,8) AS actual_cost
			FROM enterprise_usage_attributions AS attribution
			JOIN enterprise_subscriptions AS subscription
			  ON subscription.enterprise_id = attribution.enterprise_id
			 AND subscription.id = attribution.subscription_id
			JOIN enterprises AS enterprise
			  ON enterprise.id = attribution.enterprise_id
			JOIN usage_logs AS usage_log
			  ON usage_log.id = attribution.usage_log_id
			 AND usage_log.api_key_id = attribution.api_key_id
			 AND usage_log.user_id = enterprise.dedicated_upstream_user_id
			 AND usage_log.subscription_id = subscription.upstream_user_subscription_id
			WHERE attribution.enterprise_id = $1
			  AND attribution.subscription_id = $2
			  AND attribution.window_anchor = $3
			  AND attribution.employee_id = $4
			  AND attribution.window_type = $5
			  AND attribution.classification = 'employee'
		)
			SELECT configured.id, configured.version, configured.amount::NUMERIC(20,8)::text,
		       usage_total.actual_cost::text,
		       GREATEST(configured.amount - usage_total.actual_cost, 0)::NUMERIC(20,8)::text,
		       GREATEST(usage_total.actual_cost - configured.amount, 0)::NUMERIC(20,8)::text,
		       allocation_total.allocated_total::text,
		       CASE WHEN $6::numeric IS NULL THEN 0
		            ELSE GREATEST(allocation_total.allocated_total - $6::numeric, 0)
		       END::NUMERIC(20,8)::text
		FROM configured
		CROSS JOIN usage_total
		CROSS JOIN allocation_total
		`, query.EnterpriseID, query.SubscriptionID, query.WindowAnchor.UTC(), query.EmployeeID,
		query.WindowType, authoritativeLimitArg).Scan(
		&summary.AllocationID,
		&summary.AllocationVersion,
		&summary.ConfiguredCredit,
		&summary.UsageCredit,
		&summary.RemainingCredit,
		&summary.OverageCredit,
		&summary.AllocatedTotal,
		&summary.OverallocatedBy,
	)
	if err != nil {
		return nil, err
	}
	if summary.OverallocatedBy != "0.00000000" {
		summary.Warning = AllocationWarningOverallocated
	}
	return summary, nil
}

// ListSubscriptionAllocations 返回订阅当前 weekly 窗口下全部在职员工的 allocation 合计视图，
// 用于管理员额度分配页面：企业总池权威上限、已分配合计、未分配差额与逐员工超配状态。
func (r *Repository) ListSubscriptionAllocations(ctx context.Context, query ListSubscriptionAllocationsQuery) (*AllocationListResult, error) {
	if err := ValidateAllocationWindow(query.WindowType, query.WindowAnchor); err != nil {
		return nil, err
	}
	if query.WindowType != WindowTypeWeek {
		return nil, ErrInvalidWindowType
	}

	var currentAnchor sql.NullTime
	var authoritativeLimit sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT upstream_subscription.weekly_window_start,
		       CASE WHEN subscription_group.weekly_limit_usd > 0 THEN subscription_group.weekly_limit_usd END::NUMERIC(20,8)::text
		FROM enterprise_subscriptions AS subscription
		JOIN enterprises AS enterprise
		  ON enterprise.id = subscription.enterprise_id
		JOIN user_subscriptions AS upstream_subscription
		  ON upstream_subscription.id = subscription.upstream_user_subscription_id
		 AND upstream_subscription.user_id = enterprise.dedicated_upstream_user_id
		 AND upstream_subscription.deleted_at IS NULL
		JOIN groups AS subscription_group ON subscription_group.id = upstream_subscription.group_id
		WHERE subscription.enterprise_id = $1
		  AND subscription.id = $2
		  AND ($3 = 0 OR enterprise.dedicated_upstream_user_id = $3)
		  AND enterprise.status = 'active'
		  AND enterprise.billing_mode = 'subscription'
	`, query.EnterpriseID, query.SubscriptionID, query.RequesterUserID).Scan(&currentAnchor, &authoritativeLimit)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnterpriseAccessDenied
	}
	if err != nil {
		return nil, err
	}

	anchorAllowed := currentAnchor.Valid && query.WindowAnchor.UTC().Equal(currentAnchor.Time.UTC())
	if !anchorAllowed {
		if err = r.db.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM enterprise_weekly_allocations
				WHERE enterprise_id = $1 AND subscription_id = $2
				  AND window_type = $3 AND window_anchor = $4
			) OR EXISTS (
				SELECT 1 FROM enterprise_usage_attributions
				WHERE enterprise_id = $1 AND subscription_id = $2
				  AND window_type = $3 AND window_anchor = $4
			)
		`, query.EnterpriseID, query.SubscriptionID, query.WindowType, query.WindowAnchor.UTC()).Scan(&anchorAllowed); err != nil {
			return nil, err
		}
	}
	if !anchorAllowed {
		return nil, ErrInvalidWindowAnchor
	}

	result := &AllocationListResult{
		SubscriptionID: query.SubscriptionID, WindowType: query.WindowType, WindowAnchor: query.WindowAnchor.UTC(),
		PoolSourceStatus: "unavailable", Items: make([]AllocationListItem, 0),
	}
	if authoritativeLimit.Valid {
		value := authoritativeLimit.String
		result.AuthoritativeLimit = &value
		result.PoolSourceStatus = "available"
	}

	rows, err := r.db.QueryContext(ctx, `
		WITH latest_configurations AS (
			SELECT DISTINCT ON (employee_id) employee_id, id, amount, version
			FROM enterprise_weekly_allocations
			WHERE enterprise_id = $1 AND subscription_id = $2
			  AND window_type = $4 AND window_anchor <= $3
			ORDER BY employee_id, window_anchor DESC, version DESC
		), usage_totals AS (
			SELECT attribution.employee_id, COALESCE(SUM(usage_log.actual_cost), 0)::NUMERIC(20,8) AS actual_cost
			FROM enterprise_usage_attributions AS attribution
			JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
			WHERE attribution.enterprise_id = $1 AND attribution.subscription_id = $2
			  AND attribution.window_type = $4 AND attribution.window_anchor = $3
			  AND attribution.classification = 'employee' AND attribution.employee_id IS NOT NULL
			GROUP BY attribution.employee_id
		)
		SELECT employee.id, COALESCE(employee.current_email, employee.email, ''), employee.department_id,
		       COALESCE(configuration.id, 0), COALESCE(configuration.version, 0),
		       COALESCE(configuration.amount, 0)::NUMERIC(20,8)::text,
		       COALESCE(usage_totals.actual_cost, 0)::NUMERIC(20,8)::text,
		       GREATEST(COALESCE(configuration.amount, 0) - COALESCE(usage_totals.actual_cost, 0), 0)::NUMERIC(20,8)::text,
		       GREATEST(COALESCE(usage_totals.actual_cost, 0) - COALESCE(configuration.amount, 0), 0)::NUMERIC(20,8)::text
		FROM enterprise_employees AS employee
		LEFT JOIN latest_configurations AS configuration ON configuration.employee_id = employee.id
		LEFT JOIN usage_totals ON usage_totals.employee_id = employee.id
		WHERE employee.enterprise_id = $1 AND employee.status = 'active'
		ORDER BY employee.id
	`, query.EnterpriseID, query.SubscriptionID, query.WindowAnchor.UTC(), query.WindowType)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	allocatedTotal := decimal.Zero
	for rows.Next() {
		var item AllocationListItem
		var departmentID sql.NullInt64
		if err := rows.Scan(&item.EmployeeID, &item.Email, &departmentID, &item.AllocationID, &item.AllocationVersion,
			&item.ConfiguredCredit, &item.UsageCredit, &item.RemainingCredit, &item.OverageCredit); err != nil {
			return nil, err
		}
		item.DepartmentID = nullInt64Pointer(departmentID)
		item.Status = AllocationStatusNormal
		if item.OverageCredit != "0.00000000" {
			item.Status = AllocationStatusOverage
		}
		configured, err := decimal.NewFromString(item.ConfiguredCredit)
		if err != nil {
			return nil, err
		}
		allocatedTotal = allocatedTotal.Add(configured)
		result.Items = append(result.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result.AllocatedTotal = allocatedTotal.StringFixed(8)
	result.UnallocatedTotal = "0.00000000"
	result.OverallocatedBy = "0.00000000"
	if result.AuthoritativeLimit != nil {
		limit, err := decimal.NewFromString(*result.AuthoritativeLimit)
		if err != nil {
			return nil, err
		}
		if limit.GreaterThan(allocatedTotal) {
			result.UnallocatedTotal = limit.Sub(allocatedTotal).StringFixed(8)
		} else if allocatedTotal.GreaterThan(limit) {
			result.OverallocatedBy = allocatedTotal.Sub(limit).StringFixed(8)
			result.Warning = AllocationWarningOverallocated
		}
	}
	return result, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the scheduled→active subscription replacement step of the weekly
// window observation chain (ADR-001 decision 3); baseline A wires platform
// creation only, real window observation stays out of scope this phase.
func (r *Repository) ReplaceScheduledSubscription(
	ctx context.Context,
	params ReplaceScheduledSubscriptionParams,
) (*ScheduledSubscriptionReplacement, error) {
	params.ActorRef = strings.TrimSpace(params.ActorRef)
	if params.ActorRef == "" {
		return nil, ErrActorRefRequired
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var enterpriseUserID int64
	if err = tx.QueryRowContext(ctx, `
		SELECT dedicated_upstream_user_id
		FROM enterprises
		WHERE id = $1
		FOR UPDATE
	`, params.EnterpriseID).Scan(&enterpriseUserID); err != nil {
		return nil, err
	}

	var subscriptionUserID int64
	if err = tx.QueryRowContext(ctx, `
		SELECT user_id
		FROM user_subscriptions
		WHERE id = $1 AND deleted_at IS NULL
	`, params.UpstreamSubscriptionID).Scan(&subscriptionUserID); err != nil {
		return nil, err
	}
	if subscriptionUserID != enterpriseUserID {
		return nil, ErrEnterpriseOwnership
	}

	replacement := &ScheduledSubscriptionReplacement{}
	var cancelledID int64
	err = tx.QueryRowContext(ctx, `
		UPDATE enterprise_subscriptions
		SET status = 'cancelled', ended_at = NOW(), actor_ref = $2, updated_at = NOW()
		WHERE enterprise_id = $1 AND status = 'scheduled'
		RETURNING id
	`, params.EnterpriseID, params.ActorRef).Scan(&cancelledID)
	switch {
	case err == nil:
		replacement.CancelledSubscriptionID = &cancelledID
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return nil, err
	}

	if err = tx.QueryRowContext(ctx, `
		INSERT INTO enterprise_subscriptions (
			enterprise_id, upstream_user_subscription_id, status,
			observed_weekly_window_start, actor_ref
		) VALUES ($1, $2, 'scheduled', NULL, $3)
		RETURNING id
	`, params.EnterpriseID, params.UpstreamSubscriptionID, params.ActorRef).Scan(
		&replacement.ScheduledSubscriptionID,
	); err != nil {
		return nil, err
	}

	payload, err := json.Marshal(map[string]any{
		"cancelled_subscription_id": replacement.CancelledSubscriptionID,
		"scheduled_subscription_id": replacement.ScheduledSubscriptionID,
		"upstream_subscription_id":  params.UpstreamSubscriptionID,
	})
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_audit_events (
			enterprise_id, event_type, entity_type, entity_id, payload, actor_ref
		) VALUES ($1, 'subscription.scheduled_replaced', 'enterprise_subscription', $2, $3::jsonb, $4)
	`, params.EnterpriseID, replacement.ScheduledSubscriptionID, payload, params.ActorRef); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return replacement, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the weekly window observation/renewal step of the subscription
// lifecycle chain; baseline A deliberately does not wire real window observation.
func (r *Repository) ObserveWeeklyWindow(
	ctx context.Context,
	params ObserveWeeklyWindowParams,
) (*ObservedWeeklyWindowResult, error) {
	params.ActorRef = strings.TrimSpace(params.ActorRef)
	if params.ActorRef == "" {
		return nil, ErrActorRefRequired
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var subscriptionID int64
	var currentWindow, upstreamWindow sql.NullTime
	if err = tx.QueryRowContext(ctx, `
		SELECT enterprise_subscription.id,
		       enterprise_subscription.observed_weekly_window_start,
		       upstream_subscription.weekly_window_start
		FROM enterprise_subscriptions AS enterprise_subscription
		JOIN user_subscriptions AS upstream_subscription
		  ON upstream_subscription.id = enterprise_subscription.upstream_user_subscription_id
		WHERE enterprise_subscription.enterprise_id = $1
		  AND enterprise_subscription.upstream_user_subscription_id = $2
		  AND enterprise_subscription.status = 'active'
		FOR UPDATE OF enterprise_subscription, upstream_subscription
	`, params.EnterpriseID, params.UpstreamSubscriptionID).Scan(
		&subscriptionID,
		&currentWindow,
		&upstreamWindow,
	); err != nil {
		return nil, err
	}

	result := &ObservedWeeklyWindowResult{CurrentWindowStart: nullTimePointer(currentWindow)}
	if params.ObservedWindowStart == nil {
		return result, tx.Commit()
	}
	observed := params.ObservedWindowStart.UTC()
	if currentWindow.Valid && !observed.After(currentWindow.Time) {
		return result, tx.Commit()
	}
	if !upstreamWindow.Valid || !observed.Equal(upstreamWindow.Time) {
		return nil, ErrObservedWindowMismatch
	}
	if !sameNullableTime(params.ExpectedWindowStart, currentWindow) {
		return nil, ErrObservedWindowConflict
	}

	if _, err = tx.ExecContext(ctx, `
		UPDATE enterprise_subscriptions
		SET observed_weekly_window_start = $2, updated_at = NOW(), actor_ref = $3
		WHERE id = $1
	`, subscriptionID, observed, params.ActorRef); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_subscription_windows (
			enterprise_id, subscription_id, upstream_user_subscription_id,
			observed_weekly_window_start, window_start, window_end
		) VALUES ($1, $2, $3, $4::timestamptz, $4::timestamptz, $4::timestamptz + INTERVAL '7 days')
		ON CONFLICT (upstream_user_subscription_id, observed_weekly_window_start) DO NOTHING
	`, params.EnterpriseID, subscriptionID, params.UpstreamSubscriptionID, observed); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]any{
		"upstream_subscription_id": params.UpstreamSubscriptionID,
		"previous_window_start":    result.CurrentWindowStart,
		"observed_window_start":    observed,
	})
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_audit_events (
			enterprise_id, event_type, entity_type, entity_id, payload, actor_ref
		) VALUES ($1, 'subscription.weekly_window_observed', 'enterprise_subscription', $2, $3::jsonb, $4)
	`, params.EnterpriseID, subscriptionID, payload, params.ActorRef); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	result.Advanced = true
	result.CurrentWindowStart = &observed
	return result, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the employee key self-service rebind flow.
func (r *Repository) RebindKeyAssignment(
	ctx context.Context,
	params RebindKeyAssignmentParams,
) (*KeyAssignment, error) {
	params.ActorRef = strings.TrimSpace(params.ActorRef)
	if params.ActorRef == "" {
		return nil, ErrActorRefRequired
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Match lifecycle and billing: employee -> enterprise -> assignment -> API key.
	// NO KEY UPDATE still serializes mutations while allowing FK KEY SHARE checks.
	if err = tx.QueryRowContext(ctx, `
		SELECT id FROM enterprise_employees
		WHERE enterprise_id = $1 AND id = $2
		FOR NO KEY UPDATE`, params.EnterpriseID, params.EmployeeID).Scan(new(int64)); err != nil {
		return nil, err
	}
	if err = tx.QueryRowContext(ctx, `
		SELECT id FROM enterprises
		WHERE id = $1
		FOR NO KEY UPDATE`, params.EnterpriseID).Scan(new(int64)); err != nil {
		return nil, err
	}

	var activeAssignment KeyAssignment
	assignmentErr := tx.QueryRowContext(ctx, `
		SELECT id, enterprise_id, employee_id, api_key_id,
		       upstream_user_subscription_id, upstream_group_id, generation, assigned_at
		FROM enterprise_key_assignments
		WHERE api_key_id = $1 AND status = 'active'
		ORDER BY generation DESC, assigned_at DESC, id DESC
		LIMIT 1
		FOR UPDATE
	`, params.APIKeyID).Scan(
		&activeAssignment.ID,
		&activeAssignment.EnterpriseID,
		&activeAssignment.EmployeeID,
		&activeAssignment.APIKeyID,
		&activeAssignment.UpstreamSubscriptionID,
		&activeAssignment.UpstreamGroupID,
		&activeAssignment.Generation,
		&activeAssignment.AssignedAt,
	)
	if assignmentErr != nil && !errors.Is(assignmentErr, sql.ErrNoRows) {
		return nil, assignmentErr
	}

	var enterpriseUserID, keyUserID, upstreamUserID, upstreamGroupID int64
	var keyGroupID sql.NullInt64
	var keyStatus, apiKey string
	if err = tx.QueryRowContext(ctx, `
		SELECT user_id, group_id, status, key
		FROM api_keys
		WHERE id = $1 AND deleted_at IS NULL
		FOR UPDATE
	`, params.APIKeyID).Scan(&keyUserID, &keyGroupID, &keyStatus, &apiKey); err != nil {
		return nil, err
	}

	if err = tx.QueryRowContext(ctx, `
		SELECT dedicated_upstream_user_id
		FROM enterprises
		WHERE id = $1
		FOR UPDATE
	`, params.EnterpriseID).Scan(&enterpriseUserID); err != nil {
		return nil, err
	}
	if err = tx.QueryRowContext(ctx, `
		SELECT user_id, group_id
		FROM user_subscriptions
		WHERE id = $1 AND deleted_at IS NULL
		FOR UPDATE
	`, params.UpstreamSubscriptionID).Scan(&upstreamUserID, &upstreamGroupID); err != nil {
		return nil, err
	}
	if keyUserID != enterpriseUserID || upstreamUserID != enterpriseUserID {
		return nil, ErrEnterpriseOwnership
	}
	if keyStatus != "active" {
		return nil, ErrKeyGenerationRevoked
	}

	var wasRevoked bool
	if err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM enterprise_key_assignments
			WHERE api_key_id = $1 AND status = 'revoked'
		)
	`, params.APIKeyID).Scan(&wasRevoked); err != nil {
		return nil, err
	}
	if wasRevoked {
		return nil, ErrKeyGenerationRevoked
	}

	groupChanged := !keyGroupID.Valid || keyGroupID.Int64 != upstreamGroupID
	if groupChanged {
		if _, err = tx.ExecContext(ctx, `
			UPDATE api_keys
			SET group_id = $2, updated_at = clock_timestamp()
			WHERE id = $1
		`, params.APIKeyID, upstreamGroupID); err != nil {
			return nil, err
		}
	}

	var segmentBoundary time.Time
	if err = tx.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&segmentBoundary); err != nil {
		return nil, err
	}
	var overlapsExternalAttribution bool
	if err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM enterprise_usage_attributions AS attribution
			JOIN usage_logs AS usage_log ON usage_log.id = attribution.usage_log_id
			WHERE attribution.enterprise_id = $1
			  AND attribution.classification = 'controlled_external'
			  AND usage_log.api_key_id = $2
			  AND usage_log.created_at >= $3
		)
	`, params.EnterpriseID, params.APIKeyID, segmentBoundary).
		Scan(&overlapsExternalAttribution); err != nil {
		return nil, err
	}
	if overlapsExternalAttribution {
		return nil, ErrUsageAttributionMismatch
	}

	switch {
	case assignmentErr == nil && activeAssignment.EmployeeID != params.EmployeeID:
		return nil, ErrKeyAlreadyAssigned
	case assignmentErr == nil && activeAssignment.UpstreamSubscriptionID == params.UpstreamSubscriptionID &&
		activeAssignment.UpstreamGroupID == upstreamGroupID:
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		if groupChanged {
			r.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, apiKey)
		}
		return &activeAssignment, nil
	case assignmentErr == nil:
		if _, err = tx.ExecContext(ctx, `
			UPDATE enterprise_key_assignments
			SET status = 'ended', ended_at = $3, actor_ref = $2, updated_at = $3
			WHERE id = $1
		`, activeAssignment.ID, params.ActorRef, segmentBoundary); err != nil {
			return nil, err
		}
	case errors.Is(assignmentErr, sql.ErrNoRows):
	case assignmentErr != nil:
		return nil, assignmentErr
	}

	assignment := &KeyAssignment{}
	if err = tx.QueryRowContext(ctx, `
		INSERT INTO enterprise_key_assignments (
			enterprise_id, employee_id, api_key_id,
			upstream_user_subscription_id, upstream_group_id,
			generation, status, actor_ref, assigned_at
		) VALUES (
			$1, $2, $3, $4, $5,
			COALESCE((SELECT MAX(generation) FROM enterprise_key_assignments WHERE api_key_id = $3), 1),
			'active', $6, $7
		)
		RETURNING id, enterprise_id, employee_id, api_key_id,
		          upstream_user_subscription_id, upstream_group_id, generation, assigned_at
	`, params.EnterpriseID, params.EmployeeID, params.APIKeyID,
		params.UpstreamSubscriptionID, upstreamGroupID, params.ActorRef, segmentBoundary).Scan(
		&assignment.ID,
		&assignment.EnterpriseID,
		&assignment.EmployeeID,
		&assignment.APIKeyID,
		&assignment.UpstreamSubscriptionID,
		&assignment.UpstreamGroupID,
		&assignment.Generation,
		&assignment.AssignedAt,
	); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]any{
		"api_key_id":                  params.APIKeyID,
		"previous_assignment_id":      activeAssignment.ID,
		"new_assignment_id":           assignment.ID,
		"upstream_subscription_id":    params.UpstreamSubscriptionID,
		"upstream_group_id":           upstreamGroupID,
		"assignment_segment_boundary": segmentBoundary,
	})
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_audit_events (
			enterprise_id, event_type, entity_type, entity_id, payload, actor_ref
		) VALUES ($1, 'key.assignment_segment_rebound', 'enterprise_key_assignment', $2, $3::jsonb, $4)
	`, params.EnterpriseID, assignment.ID, payload, params.ActorRef); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if groupChanged {
		r.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, apiKey)
	}
	return assignment, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the per-generation key revocation flow.
func (r *Repository) RevokeKeyGeneration(ctx context.Context, params RevokeKeyGenerationParams) error {
	params.ActorRef = strings.TrimSpace(params.ActorRef)
	if params.ActorRef == "" {
		return ErrActorRefRequired
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var assignmentEmployeeID int64
	err = tx.QueryRowContext(ctx, `
		SELECT employee_id FROM enterprise_key_assignments
		WHERE enterprise_id = $1 AND api_key_id = $2
		ORDER BY generation DESC, assigned_at DESC, id DESC
		LIMIT 1`, params.EnterpriseID, params.APIKeyID).Scan(&assignmentEmployeeID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil {
		if err = tx.QueryRowContext(ctx, `
			SELECT id FROM enterprise_employees
			WHERE enterprise_id = $1 AND id = $2
			FOR UPDATE`, params.EnterpriseID, assignmentEmployeeID).Scan(new(int64)); err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `
			SELECT id FROM enterprises
			WHERE id = $1
			FOR UPDATE`, params.EnterpriseID).Scan(new(int64)); err != nil {
			return err
		}
	} else if err = tx.QueryRowContext(ctx, `
		SELECT id FROM enterprises
		WHERE id = $1
		FOR UPDATE`, params.EnterpriseID).Scan(new(int64)); err != nil {
		return err
	}

	var originalKey string
	if err = tx.QueryRowContext(ctx, `
		SELECT key FROM api_keys
		WHERE id = $1 AND deleted_at IS NULL`, params.APIKeyID).Scan(&originalKey); err != nil {
		return err
	}
	if err = lockEmployeeKeyCredential(ctx, tx, originalKey); err != nil {
		return err
	}

	if assignmentEmployeeID > 0 {
		if err = tx.QueryRowContext(ctx, `
			SELECT id FROM enterprise_key_assignments
			WHERE enterprise_id = $1 AND employee_id = $2 AND api_key_id = $3
			ORDER BY generation DESC, assigned_at DESC, id DESC
			LIMIT 1
			FOR UPDATE`, params.EnterpriseID, assignmentEmployeeID, params.APIKeyID).Scan(new(int64)); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}

	var keyStatus, apiKey string
	var keyUserID, enterpriseUserID int64
	if err = tx.QueryRowContext(ctx, `
			SELECT api_key.status, api_key.key, api_key.user_id, enterprise.dedicated_upstream_user_id
		FROM api_keys AS api_key
		JOIN enterprises AS enterprise ON enterprise.id = $1
		WHERE api_key.id = $2 AND api_key.key = $3 AND api_key.deleted_at IS NULL
		FOR UPDATE OF api_key, enterprise
		`, params.EnterpriseID, params.APIKeyID, originalKey).Scan(&keyStatus, &apiKey, &keyUserID, &enterpriseUserID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrKeyGenerationRevoked
		}
		return err
	}
	if keyUserID != enterpriseUserID {
		return ErrEnterpriseOwnership
	}
	wasDisabled := keyStatus == "disabled"
	if !wasDisabled {
		if _, err = tx.ExecContext(ctx, `
			UPDATE api_keys SET status = 'disabled', updated_at = clock_timestamp()
			WHERE id = $1
		`, params.APIKeyID); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE enterprise_key_assignments
		SET status = 'revoked', ended_at = NOW(), revoked_at = NOW(),
		    actor_ref = $2, updated_at = clock_timestamp()
		WHERE api_key_id = $1 AND status = 'active'
	`, params.APIKeyID, params.ActorRef)
	if err != nil {
		return err
	}
	if affected, rowsErr := result.RowsAffected(); rowsErr != nil {
		return rowsErr
	} else if affected == 0 && wasDisabled {
		if err = tx.Commit(); err != nil {
			return err
		}
		r.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, apiKey)
		return nil
	} else if affected != 1 {
		return ErrKeyGenerationRevoked
	}

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_audit_events (
			enterprise_id, event_type, entity_type, entity_id, payload, actor_ref
		) VALUES ($1, 'key.generation_revoked', 'api_key', $2, '{}'::jsonb, $3)
	`, params.EnterpriseID, params.APIKeyID, params.ActorRef); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	r.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, apiKey)
	return nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the usage attribution aggregation/replay chain; live attribution
// writes happen in the usage-log ingest path.
func (r *Repository) CreateUsageAttributionSnapshot(
	ctx context.Context,
	params CreateUsageAttributionSnapshotParams,
) ([]UsageAttribution, error) {
	if params.Classification != "employee" || params.EmployeeID == nil || params.RequestAt.IsZero() {
		return nil, ErrUsageAttributionMismatch
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var generation int64
	err = tx.QueryRowContext(ctx, `
			SELECT assignment.generation
			FROM enterprise_subscriptions AS enterprise_subscription
		JOIN enterprises AS enterprise
		  ON enterprise.id = enterprise_subscription.enterprise_id
		 AND enterprise.dedicated_upstream_user_id = $6
		 AND enterprise.status = 'active'
			JOIN enterprise_key_assignments AS assignment
		  ON assignment.enterprise_id = enterprise_subscription.enterprise_id
		 AND assignment.employee_id = $3
		 AND assignment.api_key_id = $4
		 AND assignment.upstream_user_subscription_id = $5
		 AND assignment.assigned_at <= $7::timestamptz
		 AND (assignment.ended_at IS NULL OR $7::timestamptz < assignment.ended_at)
		WHERE enterprise_subscription.enterprise_id = $1
		  AND enterprise_subscription.id = $2
		  AND enterprise_subscription.upstream_user_subscription_id = $5
			FOR KEY SHARE OF enterprise_subscription, assignment
		`, params.EnterpriseID, params.SubscriptionID, *params.EmployeeID, params.APIKeyID,
		params.UpstreamSubscriptionID, params.RequesterUserID, params.RequestAt.UTC()).Scan(&generation)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUsageAttributionMismatch
		}
		return nil, err
	}

	anchors := []struct {
		windowType string
		anchor     time.Time
	}{
		{WindowTypeDay, params.DailyWindowAnchor.UTC()},
		{WindowTypeWeek, params.WeeklyWindowAnchor.UTC()},
		{WindowTypeMonth, params.MonthlyWindowAnchor.UTC()},
	}
	attributions := make([]UsageAttribution, 0, len(anchors))
	for _, window := range anchors {
		if window.anchor.IsZero() {
			return nil, ErrUsageAttributionMismatch
		}
		attribution := UsageAttribution{}
		var employeeID sql.NullInt64
		err = tx.QueryRowContext(ctx, `
				INSERT INTO enterprise_usage_attributions (
					enterprise_id, subscription_id, employee_id, api_key_id, usage_log_id,
					assignment_generation, window_type, window_anchor, request_at, classification
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'employee')
				ON CONFLICT (usage_log_id, window_type) DO NOTHING
				RETURNING id, enterprise_id, subscription_id, employee_id, api_key_id, usage_log_id,
			          assignment_generation, window_type, window_anchor, request_at, classification, created_at
		`, params.EnterpriseID, params.SubscriptionID, params.EmployeeID, params.APIKeyID,
			params.UsageLogID, generation, window.windowType, window.anchor, params.RequestAt.UTC()).Scan(
			&attribution.ID, &attribution.EnterpriseID, &attribution.SubscriptionID, &employeeID,
			&attribution.APIKeyID, &attribution.UsageLogID, &attribution.AssignmentGeneration,
			&attribution.WindowType, &attribution.WindowAnchor, &attribution.RequestAt,
			&attribution.Classification, &attribution.CreatedAt,
		)
		if errors.Is(err, sql.ErrNoRows) {
			err = tx.QueryRowContext(ctx, `
					SELECT id, enterprise_id, subscription_id, employee_id, api_key_id, usage_log_id,
					       assignment_generation, window_type, window_anchor, request_at, classification, created_at
					FROM enterprise_usage_attributions
					WHERE usage_log_id = $1 AND window_type = $2
				`, params.UsageLogID, window.windowType).Scan(
				&attribution.ID, &attribution.EnterpriseID, &attribution.SubscriptionID, &employeeID,
				&attribution.APIKeyID, &attribution.UsageLogID, &attribution.AssignmentGeneration,
				&attribution.WindowType, &attribution.WindowAnchor, &attribution.RequestAt,
				&attribution.Classification, &attribution.CreatedAt,
			)
			if err == nil && (attribution.EnterpriseID != params.EnterpriseID ||
				attribution.SubscriptionID != params.SubscriptionID || attribution.APIKeyID != params.APIKeyID ||
				attribution.AssignmentGeneration != generation || !attribution.WindowAnchor.Equal(window.anchor) ||
				!attribution.RequestAt.Equal(params.RequestAt.UTC()) || !sameNullableInt64(nullInt64Pointer(employeeID), params.EmployeeID)) {
				return nil, ErrUsageAttributionMismatch
			}
		}
		if err != nil {
			return nil, err
		}
		attribution.EmployeeID = nullInt64Pointer(employeeID)
		attribution.WeeklyWindowAnchor = attribution.WindowAnchor
		attributions = append(attributions, attribution)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return attributions, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the usage attribution aggregation/replay chain.
func (r *Repository) CreateUsageAttribution(
	ctx context.Context,
	params CreateUsageAttributionParams,
) (*UsageAttribution, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var apiKeyID int64
	if err = tx.QueryRowContext(ctx, `
		SELECT api_key.id
		FROM usage_logs AS usage_log
		JOIN api_keys AS api_key
		  ON api_key.id = usage_log.api_key_id
		 AND api_key.deleted_at IS NULL
		WHERE usage_log.id = $1
		FOR UPDATE OF api_key
		FOR KEY SHARE OF usage_log
	`, params.UsageLogID).Scan(&apiKeyID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUsageAttributionMismatch
		}
		return nil, err
	}

	attribution := &UsageAttribution{}
	var employeeID sql.NullInt64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO enterprise_usage_attributions (
			enterprise_id, subscription_id, employee_id, api_key_id, usage_log_id,
			assignment_generation, window_type, window_anchor, request_at, classification
		)
		SELECT $1, enterprise_subscription.id, $3::bigint, usage_log.api_key_id, usage_log.id,
		       CASE WHEN $6::text = 'employee' THEN (
				SELECT assignment.generation
				FROM enterprise_key_assignments AS assignment
				WHERE assignment.enterprise_id = $1
				  AND assignment.employee_id = $3
				  AND assignment.api_key_id = usage_log.api_key_id
				  AND assignment.upstream_user_subscription_id = usage_log.subscription_id
				  AND assignment.assigned_at <= $5::timestamptz
				  AND (assignment.ended_at IS NULL OR $5::timestamptz < assignment.ended_at)
				ORDER BY assignment.generation DESC LIMIT 1
		       ) ELSE 0 END,
		       'week', $5::timestamptz, $5::timestamptz, $6::text
		FROM usage_logs AS usage_log
		JOIN enterprise_subscriptions AS enterprise_subscription
		  ON enterprise_subscription.id = $2
		 AND enterprise_subscription.enterprise_id = $1
		 AND enterprise_subscription.upstream_user_subscription_id = usage_log.subscription_id
		JOIN enterprises AS enterprise
		  ON enterprise.id = $1
		 AND enterprise.dedicated_upstream_user_id = usage_log.user_id
		JOIN enterprise_subscription_windows AS subscription_window
		  ON subscription_window.enterprise_id = $1
		 AND subscription_window.subscription_id = enterprise_subscription.id
		 AND subscription_window.upstream_user_subscription_id = usage_log.subscription_id
		 AND subscription_window.observed_weekly_window_start = $5::timestamptz
			 AND $5::timestamptz >= subscription_window.window_start
			 AND $5::timestamptz < subscription_window.window_end
		WHERE usage_log.id = $4
		  AND (
				(
					$6::text = 'controlled_external'
					AND $3::bigint IS NULL
					AND NOT EXISTS (
						SELECT 1
						FROM enterprise_key_assignments AS assignment
						WHERE assignment.enterprise_id = $1
						  AND assignment.api_key_id = usage_log.api_key_id
						  AND assignment.assigned_at <= $5::timestamptz
						  AND (assignment.ended_at IS NULL OR $5::timestamptz < assignment.ended_at)
					)
				)
			OR (
				$6::text = 'employee' AND $3::bigint IS NOT NULL AND EXISTS (
					SELECT 1
					FROM enterprise_key_assignments AS assignment
					WHERE assignment.enterprise_id = $1
					  AND assignment.employee_id = $3
					  AND assignment.api_key_id = usage_log.api_key_id
					  AND assignment.upstream_user_subscription_id = usage_log.subscription_id
						  AND assignment.assigned_at <= $5::timestamptz
						  AND (assignment.ended_at IS NULL OR $5::timestamptz < assignment.ended_at)
				)
			)
		  )
		ON CONFLICT (usage_log_id, window_type) DO NOTHING
		RETURNING id, enterprise_id, subscription_id, employee_id, api_key_id, usage_log_id,
		          assignment_generation, window_type, window_anchor, request_at, classification, created_at
	`, params.EnterpriseID, params.SubscriptionID, params.EmployeeID, params.UsageLogID,
		params.WeeklyWindowAnchor, params.Classification).Scan(
		&attribution.ID,
		&attribution.EnterpriseID,
		&attribution.SubscriptionID,
		&employeeID,
		&attribution.APIKeyID,
		&attribution.UsageLogID,
		&attribution.AssignmentGeneration,
		&attribution.WindowType,
		&attribution.WindowAnchor,
		&attribution.RequestAt,
		&attribution.Classification,
		&attribution.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		existing, existingErr := getUsageAttributionByUsageLogID(ctx, tx, params.UsageLogID)
		if existingErr == nil && existing.EnterpriseID == params.EnterpriseID &&
			existing.SubscriptionID == params.SubscriptionID &&
			existing.WindowAnchor.Equal(params.WeeklyWindowAnchor) &&
			existing.Classification == params.Classification &&
			sameNullableInt64(existing.EmployeeID, params.EmployeeID) {
			if err = tx.Commit(); err != nil {
				return nil, err
			}
			return existing, nil
		}
		if existingErr == nil || errors.Is(existingErr, sql.ErrNoRows) {
			return nil, ErrUsageAttributionMismatch
		}
		return nil, existingErr
	}
	if err != nil {
		return nil, err
	}
	attribution.EmployeeID = nullInt64Pointer(employeeID)
	attribution.WeeklyWindowAnchor = attribution.WindowAnchor
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return attribution, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for attribution lookup and replay verification.
func (r *Repository) GetUsageAttributionByUsageLogID(
	ctx context.Context,
	usageLogID int64,
) (*UsageAttribution, error) {
	return getUsageAttributionByUsageLogID(ctx, r.db, usageLogID)
}

type queryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func getUsageAttributionByUsageLogID(
	ctx context.Context,
	queryer queryRower,
	usageLogID int64,
) (*UsageAttribution, error) {
	attribution := &UsageAttribution{}
	var employeeID sql.NullInt64
	err := queryer.QueryRowContext(ctx, `
		SELECT id, enterprise_id, subscription_id, employee_id, api_key_id, usage_log_id,
		       assignment_generation, window_type, window_anchor, request_at, classification, created_at
		FROM enterprise_usage_attributions
			WHERE usage_log_id = $1 AND window_type = 'week'
	`, usageLogID).Scan(
		&attribution.ID,
		&attribution.EnterpriseID,
		&attribution.SubscriptionID,
		&employeeID,
		&attribution.APIKeyID,
		&attribution.UsageLogID,
		&attribution.AssignmentGeneration,
		&attribution.WindowType,
		&attribution.WindowAnchor,
		&attribution.RequestAt,
		&attribution.Classification,
		&attribution.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	attribution.EmployeeID = nullInt64Pointer(employeeID)
	attribution.WeeklyWindowAnchor = attribution.WindowAnchor
	return attribution, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the allocation revision history view.
func (r *Repository) ListAllocationRevisions(
	ctx context.Context,
	allocationID int64,
) ([]AllocationRevision, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, allocation_id, version, previous_amount::text, new_amount::text,
		       reason, actor_ref, created_at
		FROM enterprise_allocation_revisions
		WHERE allocation_id = $1
		ORDER BY version
	`, allocationID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var revisions []AllocationRevision
	for rows.Next() {
		var revision AllocationRevision
		var previousAmount sql.NullString
		if err = rows.Scan(
			&revision.ID,
			&revision.AllocationID,
			&revision.Version,
			&previousAmount,
			&revision.NewAmount,
			&revision.Reason,
			&revision.ActorRef,
			&revision.CreatedAt,
		); err != nil {
			return nil, err
		}
		if previousAmount.Valid {
			revision.PreviousAmount = &previousAmount.String
		}
		revisions = append(revisions, revision)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return revisions, nil
}

// SHAN-322 audit: no production caller yet (tests only). Kept as the R1 wiring
// target for the admin audit view; the write path into enterprise_audit_events
// is live.
func (r *Repository) ListAuditEvents(
	ctx context.Context,
	enterpriseID int64,
) ([]AuditEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, event_type, entity_type, entity_id, payload, actor_ref, created_at
		FROM enterprise_audit_events
		WHERE enterprise_id = $1
		ORDER BY created_at, id
	`, enterpriseID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var events []AuditEvent
	for rows.Next() {
		var event AuditEvent
		var entityID sql.NullInt64
		if err = rows.Scan(
			&event.ID,
			&event.EventType,
			&event.EntityType,
			&entityID,
			&event.Payload,
			&event.ActorRef,
			&event.CreatedAt,
		); err != nil {
			return nil, err
		}
		event.EntityID = nullInt64Pointer(entityID)
		events = append(events, event)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func sameNullableTime(expected *time.Time, actual sql.NullTime) bool {
	if expected == nil {
		return !actual.Valid
	}
	return actual.Valid && expected.Equal(actual.Time)
}

func nullTimePointer(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	result := value.Time
	return &result
}

func nullInt64Pointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func sameNullableInt64(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
