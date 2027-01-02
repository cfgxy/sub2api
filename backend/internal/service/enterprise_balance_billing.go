package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var ErrEnterpriseInsufficientBalance = fmt.Errorf("enterprise balance admission: %w", ErrInsufficientBalance)

// EnterpriseBalanceState is an authoritative, request-local read, not auth-cache data.
type EnterpriseBalanceState struct {
	Balance, Allocated, Settled decimal.Decimal
}

type enterpriseBalanceStateReader interface {
	SyncEnterpriseEmployeeBalanceState(context.Context, *EnterpriseUsageAttributionIdentity, int64) (*EnterpriseBalanceState, error)
}

func (k *APIKey) IsEnterpriseBalance() bool {
	return k != nil && k.EnterpriseAttributionIdentity != nil && k.EnterpriseAttributionIdentity.BalanceMode
}

func (k *APIKey) CheckEnterpriseBalance(minimum float64) error {
	if !k.IsEnterpriseBalance() {
		return nil
	}
	if k.EnterpriseBalance == nil {
		return ErrInsufficientBalance
	}
	return k.checkEnterpriseBalanceState(k.EnterpriseBalance, minimum)
}

func (k *APIKey) checkEnterpriseBalanceState(state *EnterpriseBalanceState, minimum float64) error {
	if state == nil || !state.Balance.IsPositive() || (minimum > 0 && state.Balance.LessThan(decimal.NewFromFloat(minimum))) {
		return ErrInsufficientBalance
	}
	if k.EnterpriseEmployeeBalanceLimit && (!state.Allocated.IsPositive() || state.Settled.GreaterThanOrEqual(state.Allocated)) {
		return ErrEnterpriseEmployeeBalanceAllocationExceeded
	}
	return nil
}

type strictInflightBalanceCache interface {
	InflightBalanceReservationCache
	ReserveInflightBalanceStrict(context.Context, int64, string, float64, float64, time.Duration) (bool, float64, error)
}

type inflightScopeRenewer interface {
	RenewInflightScope(context.Context, string, string, time.Duration) (bool, error)
}

// ReserveEnterpriseBalance registers before the final authoritative read. A
// predecessor is therefore either still reserved or included in settled usage
// and committed balance. Seeing both is conservative; seeing neither is unsafe.
func (s *BillingCacheService) ReserveEnterpriseBalance(ctx context.Context, k *APIKey, estimate float64) (*InflightReservation, error) {
	if s == nil || k == nil || k.User == nil || estimate < 0 || math.IsNaN(estimate) || math.IsInf(estimate, 0) {
		return nil, ErrInsufficientBalance
	}
	if err := k.CheckEnterpriseBalance(s.minimumBalanceReserve()); err != nil {
		return nil, err
	}
	if estimate == 0 {
		return nil, nil
	}
	reader, ok := s.apiKeyRateLimitLoader.(enterpriseBalanceStateReader)
	if !ok {
		return nil, ErrInsufficientBalance
	}
	read := func() (*EnterpriseBalanceState, error) {
		state, err := reader.SyncEnterpriseEmployeeBalanceState(ctx, k.EnterpriseAttributionIdentity, k.User.ID)
		if err != nil {
			return nil, ErrInsufficientBalance
		}
		return state, k.checkEnterpriseBalanceState(state, s.minimumBalanceReserve())
	}
	amount := decimal.NewFromFloat(estimate).Shift(UsageBillingMonetaryScale).Ceil().Shift(-UsageBillingMonetaryScale)
	estimate, _ = amount.Float64()
	current, err := read()
	if err != nil {
		return nil, err
	}
	if current.Balance.LessThan(amount) {
		return nil, ErrInsufficientBalance
	}
	// Without a shared reservation store, do not admit metered traffic: a DB
	// balance check alone cannot exclude concurrent requests on other workers.
	cache, ok := s.cache.(strictInflightBalanceCache)
	if !ok {
		return nil, ErrInsufficientBalance
	}
	ttl := defaultInflightReservationTTL
	if s.cfg != nil && s.cfg.Billing.InflightReservation.TTLSeconds > 0 {
		ttl = time.Duration(s.cfg.Billing.InflightReservation.TTLSeconds) * time.Second
	}
	r := &InflightReservation{cache: cache, userID: k.User.ID, requestID: uuid.NewString(), amount: estimate, ttl: ttl, keepRenewalThroughSettlement: true}
	r.refs.Store(1)
	success := false
	defer func() {
		if !success {
			r.Release()
		}
	}()
	reserveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), inflightReservationReserveTimeout)
	defer cancel()
	balance, _ := current.Balance.Float64()
	allowed, pending, err := cache.ReserveInflightBalanceStrict(reserveCtx, k.User.ID, r.requestID, estimate, balance, ttl)
	if err != nil || !allowed || pending < 0 || math.IsNaN(pending) || math.IsInf(pending, 0) {
		return nil, ErrInsufficientBalance
	}
	var employeePending float64
	if k.EnterpriseEmployeeBalanceLimit {
		scopeCache, ok := s.cache.(InflightScopeReservationCache)
		id := k.EnterpriseAttributionIdentity
		if !ok || id.EmployeeID == nil {
			return nil, ErrInsufficientBalance
		}
		scope := fmt.Sprintf("ent_emp_bal:%d:%d", id.EnterpriseID, *id.EmployeeID)
		r.scopeCache, r.scopes = scopeCache, []string{scope}
		employeePending, err = scopeCache.ReserveInflightScope(reserveCtx, scope, r.requestID, estimate, ttl)
		if err != nil || employeePending < 0 || math.IsNaN(employeePending) || math.IsInf(employeePending, 0) {
			return nil, ErrInsufficientBalance
		}
	}
	latest, err := read()
	if err != nil {
		return nil, err
	}
	if latest.Balance.LessThan(amount.Add(decimal.NewFromFloat(pending))) {
		return nil, ErrInsufficientBalance
	}
	if k.EnterpriseEmployeeBalanceLimit && latest.Settled.Add(decimal.NewFromFloat(employeePending)).GreaterThanOrEqual(latest.Allocated) {
		return nil, ErrEnterpriseEmployeeBalanceAllocationExceeded
	}
	if renewer, ok := cache.(InflightBalanceReservationRenewer); ok {
		r.startRenewal(renewer)
	}
	success = true
	return r, nil
}
