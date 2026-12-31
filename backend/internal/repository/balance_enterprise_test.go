package repository

import (
	"context"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/enterprise"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestBalanceEnterpriseAttribution(t *testing.T) {
	db, m, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	at := time.Now().UTC().Truncate(time.Microsecond)
	employee := int64(4)
	log := &service.UsageLog{ID: 6, APIKeyID: 5}
	key := &service.APIKey{ID: 5, EnterpriseAttributionCandidate: true, EnterpriseAttributionIdentity: &service.EnterpriseUsageAttributionIdentity{EnterpriseID: 3, EmployeeID: &employee, AssignmentGeneration: 2, Classification: "employee", WindowAnchorsResolved: true, BalanceMode: true}}
	service.ApplyEnterpriseUsageAttribution(log, key, nil, at)
	require.NotNil(t, log.EnterpriseAttribution)
	m.ExpectExec(`INSERT INTO enterprise_usage_attributions .*'balance', NULL`).WithArgs(3, 4, 5, 6, 2, at, "employee").WillReturnResult(sqlmock.NewResult(1, 1))
	for i, id := range []int{4, 4, 7} {
		m.ExpectQuery(`SELECT enterprise_id, subscription_id`).WithArgs(6).WillReturnRows(sqlmock.NewRows([]string{"enterprise", "subscription", "employee", "key", "generation", "type", "anchor", "request", "classification"}).AddRow(3, nil, id, 5, 2, "balance", nil, at, "employee"))
		err = createEnterpriseUsageAttributions(context.Background(), db, log, i == 0)
		if i == 2 {
			require.ErrorIs(t, err, enterprise.ErrUsageAttributionMismatch)
		} else {
			require.NoError(t, err)
		}
	}
	require.NoError(t, m.ExpectationsWereMet())
}
