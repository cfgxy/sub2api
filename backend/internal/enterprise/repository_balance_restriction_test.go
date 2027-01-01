package enterprise

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestSubscriptionAllocationEndpointsRejectBalanceEnterprise(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	repo := &Repository{db: db}
	anchor := time.Date(2026, 9, 14, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)SELECT COALESCE\(allow_employee_allocation_overcommit, FALSE\)\s+FROM enterprises\s+WHERE id = \$1 AND status = 'active' AND billing_mode = 'subscription'`).
		WithArgs(int64(7), int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"allow_employee_allocation_overcommit"}))
	_, err = repo.GetAllocationPolicy(context.Background(), 42, 7)
	require.ErrorIs(t, err, ErrEnterpriseAccessDenied)

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT COALESCE\(allow_employee_allocation_overcommit, FALSE\)\s+FROM enterprises\s+WHERE id = \$1 AND status = 'active' AND billing_mode = 'subscription'`).
		WithArgs(int64(7), int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"allow_employee_allocation_overcommit"}))
	mock.ExpectRollback()
	_, err = repo.UpdateAllocationPolicy(context.Background(), UpdateAllocationPolicyParams{
		RequesterUserID: 42, EnterpriseID: 7, AllowEmployeeAllocationOvercommit: true,
	})
	require.ErrorIs(t, err, ErrEnterpriseAccessDenied)

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT id FROM enterprise_employees`).
		WithArgs(int64(7), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(22)))
	mock.ExpectQuery(`(?s)SELECT dedicated_upstream_user_id FROM enterprises\s+WHERE id = \$1 AND status = 'active' AND billing_mode = 'subscription' FOR UPDATE`).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"dedicated_upstream_user_id"}))
	mock.ExpectRollback()
	_, err = repo.SetAllocation(context.Background(), SetAllocationParams{
		RequesterUserID: 42, EnterpriseID: 7, SubscriptionID: 11, EmployeeID: 22,
		WindowType: WindowTypeWeek, WindowAnchor: anchor, Credit: "10",
		ExpectedVersion: 0, Reason: "balance enterprise test",
	})
	require.ErrorIs(t, err, ErrEnterpriseAccessDenied)

	mock.ExpectQuery(`(?s)SELECT upstream_subscription.weekly_window_start.*enterprise.billing_mode = 'subscription'`).
		WithArgs(int64(7), int64(11), int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"current_anchor", "limit"}))
	_, err = repo.ListSubscriptionAllocations(context.Background(), ListSubscriptionAllocationsQuery{
		EnterpriseID: 7, SubscriptionID: 11, RequesterUserID: 42,
		WindowType: WindowTypeWeek, WindowAnchor: anchor,
	})
	require.ErrorIs(t, err, ErrEnterpriseAccessDenied)

	require.NoError(t, mock.ExpectationsWereMet())
}
