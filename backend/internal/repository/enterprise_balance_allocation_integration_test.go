//go:build integration

package repository

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/enterprise"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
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
	var keyID, rotatedKeyID, logID int64
	for i, target := range []*int64{&keyID, &rotatedKeyID} {
		require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO api_keys (user_id,group_id,key,name) VALUES ($1::bigint,$2,'test-balance-' || $1::bigint::text || '-' || $3::text,'balance-test') RETURNING id`, userID, fixture.groupID, i).Scan(target))
	}
	require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO usage_logs (user_id,api_key_id,account_id,model,actual_cost) VALUES ($1,$2,$3,'test-balance',5.25) RETURNING id`, userID, keyID, fixture.accountID).Scan(&logID))
	_, err = integrationDB.ExecContext(ctx, `INSERT INTO enterprise_usage_attributions (enterprise_id,employee_id,usage_log_id,api_key_id,assignment_generation,request_at,window_type,classification) VALUES ($1,$2,$3,$4,1,NOW(),'balance','employee')`, enterpriseID, employeeID, logID, keyID)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, `DELETE FROM usage_logs WHERE id=$1`, logID)
	require.NoError(t, err)
	ar := &apiKeyRepository{sql: integrationDB}
	state, err := ar.SyncEnterpriseEmployeeBalanceState(ctx, &service.EnterpriseUsageAttributionIdentity{BalanceMode: true, EnterpriseID: enterpriseID, EmployeeID: &employeeID, AssignmentGeneration: 2}, userID)
	require.NoError(t, err)
	require.True(t, state.Settled.Equal(decimal.RequireFromString("5.25")))
	require.NotEqual(t, keyID, rotatedKeyID)
	billingRepo := &usageBillingRepository{db: integrationDB}
	billed, err := billingRepo.Apply(ctx, &service.UsageBillingCommand{UserID: userID, APIKeyID: keyID, AccountID: fixture.accountID, RequestID: "balance-clamp-test", BalanceCost: 11, DisallowBalanceOverdraft: true})
	require.NoError(t, err)
	require.True(t, billed.BalanceOverdrafted)
	require.NotNil(t, billed.NewBalance)
	require.Zero(t, *billed.NewBalance)
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, userID).Scan(&state.Balance))
	require.True(t, state.Balance.IsZero())
	params.Credit, params.ExpectedVersion = "5", 2
	third, err := repo.SetBalanceAllocation(ctx, params)
	require.NoError(t, err)
	require.Equal(t, "0", third.RemainingCredit)
	// Refill the enterprise before granting the other employee any unused balance.
	_, err = integrationDB.ExecContext(ctx, `UPDATE users SET balance=10 WHERE id=$1`, userID)
	require.NoError(t, err)
	_, err = repo.SetBalanceAllocation(ctx, other)
	require.NoError(t, err)
	list, err := repo.ListBalanceAllocations(ctx, params.RequesterUserID, params.EnterpriseID)
	require.NoError(t, err)
	require.Len(t, list.Items, 2)
	require.Equal(t, "6", list.AllocatedRemainingTotal)
	require.NotNil(t, list.UnallocatedBalance)
	require.Equal(t, "4", *list.UnallocatedBalance)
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

func TestEnterpriseBalanceAllocationMigrationRoundTrip(t *testing.T) {
	ctx := t.Context()
	db := newIndependentMigrationDatabase(t, ctx)
	const migration = "255_enterprise_balance_allocations.sql"
	require.NoError(t, applyMigrationsFS(ctx, db, migrationsBefore(t, migration)))
	for i := 0; i < 2; i++ {
		require.NoError(t, applyMigrationsFS(ctx, db, migrationOnly(t, migration)))
		require.True(t, relationExists(t, ctx, db, "enterprise_balance_allocations"))
		require.True(t, columnExists(t, ctx, db, "enterprise_usage_attributions", "balance_actual_cost"))
		require.NoError(t, executeEnterpriseRollback(t, ctx, db, migration))
		require.False(t, relationExists(t, ctx, db, "enterprise_balance_allocations"))
		require.False(t, columnExists(t, ctx, db, "enterprise_usage_attributions", "balance_actual_cost"))
		require.True(t, relationExists(t, ctx, db, "enterprise_weekly_allocations"))
	}
}
