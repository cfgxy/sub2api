package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

type enterpriseBalanceTestReader struct {
	apiKeyRateLimitLoader
	state EnterpriseBalanceState
	err   error
}

func (r *enterpriseBalanceTestReader) SyncEnterpriseEmployeeBalanceState(context.Context, *EnterpriseUsageAttributionIdentity, int64) (*EnterpriseBalanceState, error) {
	state := r.state
	return &state, r.err
}

type enterpriseBalanceTestCache struct {
	BillingCache
	balance, scope map[string]float64
	fail           bool
}

func (c *enterpriseBalanceTestCache) ReserveInflightBalanceStrict(_ context.Context, _ int64, id string, amount, balance float64, _ time.Duration) (bool, float64, error) {
	if c.fail {
		return false, 0, errors.New("redis unavailable")
	}
	var pending float64
	for _, v := range c.balance {
		pending += v
	}
	if pending+amount > balance {
		return false, pending, nil
	}
	c.balance[id] = amount
	return true, pending, nil
}
func (c *enterpriseBalanceTestCache) ReserveInflightBalance(ctx context.Context, id int64, request string, amount, balance float64, ttl time.Duration) (bool, float64, error) {
	panic("legacy reservation called for balance enterprise")
}
func (c *enterpriseBalanceTestCache) ReleaseInflightBalance(_ context.Context, _ int64, id string) error {
	delete(c.balance, id)
	return nil
}
func (c *enterpriseBalanceTestCache) ReserveInflightScope(_ context.Context, scope, id string, estimate float64, _ time.Duration) (float64, error) {
	if scope != "ent_emp_bal:10:20" {
		return 0, errors.New("unexpected scope")
	}
	var pending float64
	for _, v := range c.scope {
		pending += v
	}
	c.scope[id] = estimate
	return pending, nil
}
func (c *enterpriseBalanceTestCache) ReleaseInflightScope(_ context.Context, _, id string) error {
	delete(c.scope, id)
	return nil
}

func TestEnterpriseBalanceOptionBThroughSettlement(t *testing.T) {
	ctx := t.Context()
	employeeID := int64(20)
	reader := &enterpriseBalanceTestReader{state: EnterpriseBalanceState{Balance: decimal.NewFromInt(10), Allocated: decimal.NewFromInt(1), Settled: decimal.RequireFromString("0.95")}}
	cache := &enterpriseBalanceTestCache{balance: map[string]float64{}, scope: map[string]float64{}}
	s := &BillingCacheService{cache: cache, apiKeyRateLimitLoader: reader}
	key := &APIKey{ID: 1, User: &User{ID: 30}, EnterpriseAttributionIdentity: &EnterpriseUsageAttributionIdentity{BalanceMode: true, EnterpriseID: 10, EmployeeID: &employeeID}, EnterpriseEmployeeBalanceLimit: true, EnterpriseBalance: &reader.state}
	_, err := s.ReserveEnterpriseBalance(ctx, key, 10.01)
	require.ErrorIs(t, err, ErrInsufficientBalance)
	require.Empty(t, cache.balance)
	first, err := s.ReserveFixedCharge(ctx, key.User, key, nil, nil, 0.1)
	require.NoError(t, err, "one request can exceed the remaining employee $0.05")
	settleDone := first.Acquire()
	first.HandlerDone()
	require.Len(t, cache.scope, 1)
	key.ID = 2 // Rotation changes neither employee scope nor cumulative usage.
	_, err = s.ReserveEnterpriseBalance(ctx, key, 0.1)
	require.ErrorIs(t, err, ErrEnterpriseEmployeeBalanceAllocationExceeded)
	require.Len(t, cache.balance, 1)
	reader.state.Settled = decimal.RequireFromString("1.05")
	settleDone()
	require.Empty(t, cache.balance)
	require.Empty(t, cache.scope)
	_, err = s.ReserveEnterpriseBalance(ctx, key, 0.1)
	require.ErrorIs(t, err, ErrEnterpriseEmployeeBalanceAllocationExceeded)
	reader.state.Balance = decimal.Zero
	require.ErrorIs(t, key.CheckEnterpriseBalance(0.01), ErrInsufficientBalance)
	reader.state.Balance = decimal.NewFromInt(10)
	reader.state.Allocated, reader.state.Settled = decimal.Zero, decimal.Zero
	require.ErrorIs(t, key.CheckEnterpriseBalance(0), ErrEnterpriseEmployeeBalanceAllocationExceeded)
	reader.state.Allocated = decimal.NewFromInt(1)
	cache.fail = true
	_, err = s.ReserveEnterpriseBalance(ctx, key, 0.1)
	require.ErrorIs(t, err, ErrInsufficientBalance)
}
