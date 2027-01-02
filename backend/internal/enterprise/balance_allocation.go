package enterprise

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// BalanceUsage selects settled employee usage independent of Key and assignment generation.
const BalanceUsage = `
 SELECT attribution.employee_id, SUM(log.actual_cost) AS used
 FROM enterprise_usage_attributions attribution
 JOIN usage_logs log ON log.id = attribution.usage_log_id
 WHERE attribution.enterprise_id = $1 AND attribution.window_type = 'balance'
   AND attribution.classification = 'employee'
 GROUP BY attribution.employee_id`

type BalanceAllocation struct {
	EmployeeID       int64      `json:"employee_id"`
	Email            string     `json:"email"`
	EmployeeStatus   string     `json:"employee_status"`
	DepartmentID     *int64     `json:"department_id"`
	AllocationID     *int64     `json:"allocation_id"`
	Version          int64      `json:"version"`
	ConfiguredCredit string     `json:"configured_credit"`
	UsageCredit      string     `json:"usage_credit"`
	RemainingCredit  string     `json:"remaining_credit"`
	OverageCredit    string     `json:"overage_credit"`
	UpdatedAt        *time.Time `json:"updated_at"`
}

type BalanceAllocationList struct {
	EnterpriseID            int64               `json:"enterprise_id"`
	BillingMode             string              `json:"billing_mode"`
	RemainingBalance        *string             `json:"remaining_balance"`
	BalanceSourceStatus     string              `json:"balance_source_status"`
	AllocatedTotal          string              `json:"allocated_total"`
	AllocatedRemainingTotal string              `json:"allocated_remaining_total"`
	UnallocatedBalance      *string             `json:"unallocated_balance"`
	TotalUsageCredit        string              `json:"total_usage_credit"`
	TotalOverageCredit      string              `json:"total_overage_credit"`
	Items                   []BalanceAllocation `json:"items"`
}

type SetBalanceAllocationParams struct {
	EnterpriseID, EmployeeID, RequesterUserID, ExpectedVersion int64
	Credit, Reason                                             string
}

const balanceAllocationColumns = `emp.id, COALESCE(emp.current_email, emp.email), emp.status, emp.department_id,
 a.id, COALESCE(a.version, 0), COALESCE(a.amount, 0)::text, COALESCE(u.used, 0)::text,
 GREATEST(COALESCE(a.amount, 0) - COALESCE(u.used, 0), 0)::text,
 GREATEST(COALESCE(u.used, 0) - COALESCE(a.amount, 0), 0)::text, a.updated_at`

func (r *Repository) ListBalanceAllocations(ctx context.Context, requester, enterpriseID int64) (*BalanceAllocationList, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	result := &BalanceAllocationList{EnterpriseID: enterpriseID, BillingMode: "balance", BalanceSourceStatus: "unavailable", Items: []BalanceAllocation{}}
	err = tx.QueryRowContext(ctx, `SELECT u.balance::text FROM enterprises e
 LEFT JOIN users u ON u.id = e.dedicated_upstream_user_id AND u.deleted_at IS NULL
 WHERE e.id = $1 AND e.dedicated_upstream_user_id = $2 AND e.status = 'active' AND e.billing_mode = 'balance'`, enterpriseID, requester).Scan(&result.RemainingBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnterpriseAccessDenied
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `WITH usage AS (`+BalanceUsage+`) SELECT `+balanceAllocationColumns+`
 FROM enterprise_employees emp LEFT JOIN enterprise_balance_allocations a ON a.enterprise_id = emp.enterprise_id AND a.employee_id = emp.id
 LEFT JOIN usage u ON u.employee_id = emp.id WHERE emp.enterprise_id = $1 ORDER BY emp.id`, enterpriseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var allocated, remaining, used, overage decimal.Decimal
	for rows.Next() {
		var item BalanceAllocation
		if err := scanBalanceAllocation(rows, &item); err != nil {
			return nil, err
		}
		result.Items = append(result.Items, item)
		allocated = allocated.Add(decimal.RequireFromString(item.ConfiguredCredit))
		remaining = remaining.Add(decimal.RequireFromString(item.RemainingCredit))
		used = used.Add(decimal.RequireFromString(item.UsageCredit))
		overage = overage.Add(decimal.RequireFromString(item.OverageCredit))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result.AllocatedTotal, result.AllocatedRemainingTotal = allocated.String(), remaining.String()
	result.TotalUsageCredit, result.TotalOverageCredit = used.String(), overage.String()
	if result.RemainingBalance != nil {
		balance, err := decimal.NewFromString(*result.RemainingBalance)
		if err != nil {
			return nil, err
		}
		unallocated := decimal.Max(balance.Sub(remaining), decimal.Zero).String()
		result.UnallocatedBalance = &unallocated
		result.BalanceSourceStatus = "available"
	}
	return result, tx.Commit()
}

func scanBalanceAllocation(row interface{ Scan(...any) error }, item *BalanceAllocation) error {
	return row.Scan(&item.EmployeeID, &item.Email, &item.EmployeeStatus, &item.DepartmentID, &item.AllocationID, &item.Version,
		&item.ConfiguredCredit, &item.UsageCredit, &item.RemainingCredit, &item.OverageCredit, &item.UpdatedAt)
}

func (r *Repository) SetBalanceAllocation(ctx context.Context, p SetBalanceAllocationParams) (*BalanceAllocation, error) {
	credit, err := NormalizeAmount(p.Credit)
	if err != nil {
		return nil, err
	}
	reason, err := NormalizeAllocationReason(p.Reason)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var employeeID, userID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM enterprise_employees WHERE enterprise_id=$1 AND id=$2 AND status='active' FOR UPDATE`, p.EnterpriseID, p.EmployeeID).Scan(&employeeID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnterpriseAccessDenied
	}
	if err != nil {
		return nil, err
	}
	err = tx.QueryRowContext(ctx, `SELECT dedicated_upstream_user_id FROM enterprises WHERE id=$1 AND dedicated_upstream_user_id=$2 AND status='active' AND billing_mode='balance' FOR UPDATE`, p.EnterpriseID, p.RequesterUserID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnterpriseAccessDenied
	}
	if err != nil {
		return nil, err
	}
	var balance *string
	err = tx.QueryRowContext(ctx, `SELECT balance::text FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, userID).Scan(&balance)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	var id, version int64
	var previous *string
	err = tx.QueryRowContext(ctx, `SELECT id, version, amount::text FROM enterprise_balance_allocations WHERE enterprise_id=$1 AND employee_id=$2 FOR UPDATE`, p.EnterpriseID, p.EmployeeID).Scan(&id, &version, &previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	actor := fmt.Sprintf("user:%d", p.RequesterUserID)
	if p.ExpectedVersion != version {
		if err := writeBalanceAllocationAudit(ctx, tx, p.EnterpriseID, id, "allocation.version_conflict", actor, map[string]any{"employee_id": p.EmployeeID, "window_type": "balance", "result": "rejected", "reason": "version_conflict", "expected_version": p.ExpectedVersion, "actual_version": version}); err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return nil, ErrAllocationVersionConflict
	}
	var increase, total string
	err = tx.QueryRowContext(ctx, `WITH usage AS (`+BalanceUsage+`)
 SELECT (GREATEST($3::numeric - COALESCE((SELECT used FROM usage WHERE employee_id=$2),0),0)
       - GREATEST(COALESCE($4::numeric,0) - COALESCE((SELECT used FROM usage WHERE employee_id=$2),0),0))::text,
       COALESCE((SELECT SUM(GREATEST(a.amount - COALESCE(u.used,0),0)) FROM enterprise_balance_allocations a
                 LEFT JOIN usage u ON u.employee_id=a.employee_id WHERE a.enterprise_id=$1),0)::text`, p.EnterpriseID, p.EmployeeID, credit, previous).Scan(&increase, &total)
	if err != nil {
		return nil, err
	}
	if delta := decimal.RequireFromString(increase); delta.IsPositive() {
		if balance == nil {
			return nil, ErrEmployeeAllocationLimitUnavailable
		}
		limit, err := decimal.NewFromString(*balance)
		if err != nil {
			return nil, ErrEmployeeAllocationLimitUnavailable
		}
		if decimal.RequireFromString(total).Add(delta).GreaterThan(limit) {
			return nil, ErrEmployeeAllocationTotalExceeded
		}
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO enterprise_balance_allocations (enterprise_id,employee_id,amount) VALUES ($1,$2,$3::numeric)
 ON CONFLICT (enterprise_id,employee_id) DO UPDATE SET amount=EXCLUDED.amount, version=enterprise_balance_allocations.version+1, updated_at=NOW()
 RETURNING id,version`, p.EnterpriseID, p.EmployeeID, credit).Scan(&id, &version)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO enterprise_balance_allocation_revisions
 (enterprise_id,allocation_id,employee_id,version,previous_amount,new_amount,reason,actor_ref)
 VALUES ($1,$2,$3,$4,$5::numeric,$6::numeric,$7,$8)`, p.EnterpriseID, id, p.EmployeeID, version, previous, credit, reason, actor)
	if err != nil {
		return nil, err
	}
	if err := writeBalanceAllocationAudit(ctx, tx, p.EnterpriseID, id, "allocation.credit_changed", actor, map[string]any{"employee_id": p.EmployeeID, "window_type": "balance", "previous_credit": previous, "credit": credit, "version": version, "reason": reason, "result": "success"}); err != nil {
		return nil, err
	}
	var item BalanceAllocation
	err = scanBalanceAllocation(tx.QueryRowContext(ctx, `WITH usage AS (`+BalanceUsage+`) SELECT `+balanceAllocationColumns+`
 FROM enterprise_employees emp JOIN enterprise_balance_allocations a ON a.enterprise_id=emp.enterprise_id AND a.employee_id=emp.id
 LEFT JOIN usage u ON u.employee_id=emp.id WHERE emp.enterprise_id=$1 AND emp.id=$2`, p.EnterpriseID, p.EmployeeID), &item)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	r.invalidateBalanceAllocationKey(ctx, p.EnterpriseID, p.EmployeeID)
	return &item, nil
}

func writeBalanceAllocationAudit(ctx context.Context, tx *sql.Tx, enterpriseID, id int64, event, actor string, payload map[string]any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO enterprise_audit_events (enterprise_id,event_type,entity_type,entity_id,payload,actor_ref)
 VALUES ($1,$2,'enterprise_balance_allocation',NULLIF($3::bigint,0),$4::jsonb,$5)`, enterpriseID, event, id, data, actor)
	return err
}

func (r *Repository) invalidateBalanceAllocationKey(ctx context.Context, enterpriseID, employeeID int64) {
	if r.authCacheInvalidator == nil {
		return
	}
	rows, err := r.db.QueryContext(ctx, `SELECT k.key FROM enterprise_key_assignments a JOIN api_keys k ON k.id=a.api_key_id
 WHERE a.enterprise_id=$1 AND a.employee_id=$2 AND a.status='active' AND k.deleted_at IS NULL`, enterpriseID, employeeID)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		if rows.Scan(&key) == nil {
			r.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, key)
		}
	}
}
