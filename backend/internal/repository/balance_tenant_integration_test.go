//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/enterprise"
	"github.com/Wei-Shaw/sub2api/internal/enterpriseidentity"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBalanceTenantLifecycle(t *testing.T) {
	ctx := context.Background()
	db := integrationDB
	name := fmt.Sprintf("balance%d", time.Now().UnixNano())
	var uid, gid, eid int64
	require.NoError(t, db.QueryRow(`INSERT INTO users(email, password_hash,balance) VALUES($1,'test',10) RETURNING id`, name+"@example.com").Scan(&uid))
	require.NoError(t, db.QueryRow(`INSERT INTO groups(name,subscription_type) VALUES($1,'standard') RETURNING id`, name).Scan(&gid))
	_, err := db.Exec(`INSERT INTO user_allowed_groups(user_id,group_id) VALUES($1,$2)`, uid, gid)
	require.NoError(t, err)
	svc := enterpriseidentity.NewService(db, &config.Config{}, nil, nil, enterpriseNoopAuthCacheInvalidator{})
	tenant, err := svc.CreateEnterprise(ctx, enterpriseidentity.CreateEnterpriseInput{Name: name, Host: name + ".example.com", BillingMode: "balance", SeatCount: 2, DedicatedUpstreamUser: uid, Reason: "integration"}, uid)
	require.NoError(t, err)
	require.Equal(t, "balance", tenant.BillingMode)
	_, err = db.Exec(`UPDATE enterprises SET billing_mode='subscription' WHERE id=$1`, tenant.ID)
	require.Error(t, err)
	require.NoError(t, db.QueryRow(`INSERT INTO enterprise_employees(enterprise_id,email,current_email,password_hash,status) VALUES($1,$2,$2,'test','active') RETURNING id`, tenant.ID, name+"-staff@example.com").Scan(&eid))
	repo := enterprise.NewRepository(db, enterpriseNoopAuthCacheInvalidator{})
	p := enterprise.EmployeeKeyMutationParams{EnterpriseID: tenant.ID, EmployeeID: eid, Plaintext: "sk-" + name, ActorRef: "test:employee", IdempotencyKey: "first"}
	first, err := repo.CreateEmployeeKey(ctx, p)
	require.NoError(t, err)
	keys := NewAPIKeyRepository(testEntClient(t), db).(*apiKeyRepository)
	identity, err := keys.ResolveEnterpriseUsageAttributionIdentity(ctx, first.Key.ID, p.Plaintext, nil)
	require.NoError(t, err)
	require.NotNil(t, identity)
	require.True(t, identity.BalanceMode)
	require.Equal(t, eid, *identity.EmployeeID)
	client := testEntClient(t)
	account := mustCreateAccount(t, client, &service.Account{Name: name, Type: service.AccountTypeAPIKey})
	billing := NewUsageBillingRepository(client, db)
	cmd := &service.UsageBillingCommand{RequestID: name, APIKeyID: first.Key.ID, UserID: uid, AccountID: account.ID, AccountType: service.AccountTypeAPIKey, BalanceCost: 1.25}
	for _, applied := range []bool{true, false} {
		result, err := billing.Apply(ctx, cmd)
		require.NoError(t, err)
		require.Equal(t, applied, result.Applied)
	}
	var balance float64
	require.NoError(t, db.QueryRow(`SELECT balance FROM users WHERE id=$1`, uid).Scan(&balance))
	require.Equal(t, 8.75, balance)
	detail, err := svc.GetPlatformEnterprise(ctx, tenant.ID)
	require.NoError(t, err)
	require.NotNil(t, detail.RemainingBalance)
	require.Equal(t, "8.75000000", *detail.RemainingBalance)
	listed, err := svc.ListPlatformEnterprises(ctx, name, "")
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.NotNil(t, listed[0].RemainingBalance)
	require.Equal(t, "8.75000000", *listed[0].RemainingBalance)
	p.ExpectedAPIKeyID = first.Key.ID
	p.Plaintext += "-next"
	p.IdempotencyKey = "next"
	next, err := repo.RotateEmployeeKey(ctx, p)
	require.NoError(t, err)
	require.NotEqual(t, first.Key.ID, next.Key.ID)
}
