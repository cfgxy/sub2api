//go:build integration

package repository

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/enterprise"
	"github.com/stretchr/testify/require"
)

func TestEnterpriseBalanceAllocationRevisionsAndRemainingBudget(t *testing.T) {
	ctx := t.Context()
	fixture := seedEnterpriseFixture(t, ctx)
	repo := enterprise.NewRepository(integrationDB, enterpriseNoopAuthCacheInvalidator{})
	params := enterprise.SetBalanceAllocationParams{EnterpriseID: fixture.enterpriseID, RequesterUserID: fixture.enterpriseUserID, EmployeeID: fixture.employeeID, Credit: "6", Reason: "Initial allocation"}
	_, err := repo.ListBalanceAllocations(ctx, params.RequesterUserID, params.EnterpriseID)
	require.ErrorIs(t, err, enterprise.ErrEnterpriseAccessDenied)
	_, err = repo.SetBalanceAllocation(ctx, params)
	require.ErrorIs(t, err, enterprise.ErrEnterpriseAccessDenied)
	var userID, enterpriseID, employeeID, otherEmployeeID int64
	// Create the tenant in balance mode; billing mode is immutable after insert.
	require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO users (email, password_hash, balance)
		SELECT 'balance-' || email, password_hash, 10 FROM users WHERE id=$1 RETURNING id`, fixture.enterpriseUserID).Scan(&userID))
	require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO enterprises (name, dedicated_upstream_user_id, admin_user_id, portal_host, billing_mode)
		SELECT name, $2, $2, 'balance-' || portal_host, 'balance' FROM enterprises WHERE id=$1 RETURNING id`, fixture.enterpriseID, userID).Scan(&enterpriseID))
	for _, employee := range []struct {
		source int64
		target *int64
	}{{fixture.employeeID, &employeeID}, {fixture.secondEmployee, &otherEmployeeID}} {
		require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO enterprise_employees (enterprise_id, email, current_email, password_hash, status)
			SELECT $2, email, current_email, password_hash, status FROM enterprise_employees WHERE id=$1 RETURNING id`, employee.source, enterpriseID).Scan(employee.target))
	}
	params.EnterpriseID, params.RequesterUserID, params.EmployeeID = enterpriseID, userID, employeeID
	first, err := repo.SetBalanceAllocation(ctx, params)
	require.NoError(t, err)
	require.Equal(t, int64(1), first.Version)
	require.Equal(t, "6.00000000", first.ConfiguredCredit)
	_, err = repo.SetBalanceAllocation(ctx, params)
	require.ErrorIs(t, err, enterprise.ErrAllocationVersionConflict)
	other := params
	other.EmployeeID = otherEmployeeID
	_, err = repo.SetBalanceAllocation(ctx, other)
	require.ErrorIs(t, err, enterprise.ErrEmployeeAllocationTotalExceeded)
	params.Credit, params.ExpectedVersion = "4", 1
	second, err := repo.SetBalanceAllocation(ctx, params)
	require.NoError(t, err)
	require.Equal(t, int64(2), second.Version)
	_, err = repo.SetBalanceAllocation(ctx, other)
	require.NoError(t, err)
	list, err := repo.ListBalanceAllocations(ctx, params.RequesterUserID, params.EnterpriseID)
	require.NoError(t, err)
	require.Len(t, list.Items, 2)
	require.Equal(t, "10", list.AllocatedRemainingTotal)
	require.NotNil(t, list.UnallocatedBalance)
	require.Equal(t, "0", *list.UnallocatedBalance)
	var conflicts int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM enterprise_audit_events
  WHERE enterprise_id=$1 AND event_type='allocation.version_conflict' AND payload->>'window_type'='balance'`, params.EnterpriseID).Scan(&conflicts))
	require.Equal(t, 1, conflicts)
	require.NotNil(t, first.AllocationID)
	_, err = integrationDB.ExecContext(ctx, `UPDATE enterprise_balance_allocation_revisions SET reason='changed' WHERE allocation_id=$1`, *first.AllocationID)
	require.ErrorContains(t, err, "append-only")
	_, err = integrationDB.ExecContext(ctx, `DELETE FROM enterprise_balance_allocations WHERE id=$1`, *first.AllocationID)
	require.ErrorContains(t, err, "append-only")
}
