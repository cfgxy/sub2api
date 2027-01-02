package enterpriseidentity

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/enterprise"
	ippkg "github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestRegisterRoutesIncludesEnterpriseAuthSessionsAndAdminAPIs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	h := NewHandler(nil, nil, nil, redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"}))
	h.RegisterRoutes(router.Group("/api/v1"))

	routes := make(map[string]bool)
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, expected := range []string{
		"POST /api/v1/enterprise/auth/login",
		"POST /api/v1/enterprise/auth/refresh",
		"POST /api/v1/enterprise/auth/logout",
		"POST /api/v1/enterprise/auth/forgot-password",
		"POST /api/v1/enterprise/auth/reset-password",
		"POST /api/v1/enterprise/password/first-change",
		"POST /api/v1/enterprise/password/change",
		"GET /api/v1/enterprise/home",
		"GET /api/v1/enterprise/usage/me",
		"GET /api/v1/enterprise/usage/me/details",
		"GET /api/v1/enterprise/usage/me/trend",
		"GET /api/v1/enterprise/profile",
		"GET /api/v1/enterprise/sessions",
		"GET /api/v1/enterprise/sessions/:id",
		"DELETE /api/v1/enterprise/sessions/:id",
		"DELETE /api/v1/enterprise/sessions",
		"GET /api/v1/enterprise/keys/current",
		"GET /api/v1/enterprise/guide/models",
		"POST /api/v1/enterprise/keys",
		"POST /api/v1/enterprise/keys/disable",
		"POST /api/v1/enterprise/keys/rotate",
		"GET /api/v1/enterprise/admin/departments",
		"GET /api/v1/enterprise/admin/departments/:id/deletion-impact",
		"GET /api/v1/enterprise/admin/employees/:id",
		"POST /api/v1/enterprise/admin/employees/:id/keys",
		"POST /api/v1/enterprise/admin/employees/:id/keys/rotate",
		"GET /api/v1/enterprise/admin/keys",
		"POST /api/v1/enterprise/admin/keys/:id/revoke",
		"POST /api/v1/enterprise/admin/employees",
		"PUT /api/v1/enterprise/admin/brand",
		"POST /api/v1/enterprise/admin/brand/background",
		"POST /api/v1/enterprise/admin/brand/assets/:slot",
		"POST /api/v1/enterprise/admin/brand/restore-defaults",
		"GET /api/v1/enterprise/brand/background",
		"GET /api/v1/enterprise/brand/assets/:slot",
	} {
		require.True(t, routes[expected], expected)
	}
}

type employeeKeyStoreStub struct {
	current       *enterprise.EmployeeKey
	currentParams [2]int64
	createParams  []enterprise.EmployeeKeyMutationParams
	disableParams []enterprise.EmployeeKeyMutationParams
	rotateParams  []enterprise.EmployeeKeyMutationParams
	createResult  *enterprise.EmployeeKeyMutationResult
	disableResult *enterprise.EmployeeKeyMutationResult
	rotateResult  *enterprise.EmployeeKeyMutationResult
	revokeCalls   int
}

func (s *employeeKeyStoreStub) GetEmployeeCurrentKey(_ context.Context, enterpriseID, employeeID int64) (*enterprise.EmployeeKey, error) {
	s.currentParams = [2]int64{enterpriseID, employeeID}
	return s.current, nil
}

func (s *employeeKeyStoreStub) GetEmployeeCurrentKeyForOwner(ctx context.Context, enterpriseID, employeeID int64) (*enterprise.EmployeeKey, error) {
	return s.GetEmployeeCurrentKey(ctx, enterpriseID, employeeID)
}

func (s *employeeKeyStoreStub) CreateEmployeeKey(_ context.Context, params enterprise.EmployeeKeyMutationParams) (*enterprise.EmployeeKeyMutationResult, error) {
	s.createParams = append(s.createParams, params)
	return s.createResult, nil
}

func (s *employeeKeyStoreStub) DisableEmployeeKey(_ context.Context, params enterprise.EmployeeKeyMutationParams) (*enterprise.EmployeeKeyMutationResult, error) {
	s.disableParams = append(s.disableParams, params)
	return s.disableResult, nil
}

func (s *employeeKeyStoreStub) RotateEmployeeKey(_ context.Context, params enterprise.EmployeeKeyMutationParams) (*enterprise.EmployeeKeyMutationResult, error) {
	s.rotateParams = append(s.rotateParams, params)
	return s.rotateResult, nil
}

func (*employeeKeyStoreStub) ListEnterpriseKeys(context.Context, int64) ([]enterprise.EnterpriseKeySummary, error) {
	return nil, nil
}

func (s *employeeKeyStoreStub) RevokeEnterpriseKey(context.Context, int64, int64, string, string) (*enterprise.EmployeeKeyMutationResult, error) {
	s.revokeCalls++
	return nil, nil
}

type employeeKeyGeneratorStub struct {
	value string
}

func (s employeeKeyGeneratorStub) GenerateKey() (string, error) {
	return s.value, nil
}

type countingEmployeeKeyGenerator struct {
	value string
	calls int
}

func (s *countingEmployeeKeyGenerator) GenerateKey() (string, error) {
	s.calls++
	return s.value, nil
}

func TestEmployeeKeyHandlersUseAuthenticatedEmployeeClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &employeeKeyStoreStub{
		current: &enterprise.EmployeeKey{ID: 67, MaskedKey: "sk-tes...0001", Status: "active"},
		createResult: &enterprise.EmployeeKeyMutationResult{
			Key:       &enterprise.EmployeeKey{ID: 68, MaskedKey: "sk-tes...0002", Status: "active"},
			Plaintext: "test-generated-key",
		},
		rotateResult: &enterprise.EmployeeKeyMutationResult{
			Key:       &enterprise.EmployeeKey{ID: 69, MaskedKey: "sk-tes...0003", Status: "active"},
			Plaintext: "must-not-return-on-replay",
			Replayed:  true,
		},
	}
	h := NewHandler(nil, store, employeeKeyGeneratorStub{value: "test-generated-key"}, nil)
	claims := &Claims{EnterpriseID: 11, PrincipalType: "employee", PrincipalID: 22, Role: "enterprise_employee", SessionID: "session-1"}

	currentRecorder := httptest.NewRecorder()
	currentContext, _ := gin.CreateTestContext(currentRecorder)
	currentContext.Request = httptest.NewRequest(http.MethodGet, "/enterprise/keys/current", nil)
	currentContext.Set(claimsContextKey, claims)
	h.getCurrentKey(currentContext)
	require.Equal(t, http.StatusOK, currentRecorder.Code)
	require.Equal(t, [2]int64{11, 22}, store.currentParams)
	require.Contains(t, currentRecorder.Body.String(), "sk-tes...0001")
	require.NotContains(t, currentRecorder.Body.String(), "test-generated-key")

	createRecorder := httptest.NewRecorder()
	createContext, _ := gin.CreateTestContext(createRecorder)
	createContext.Request = httptest.NewRequest(http.MethodPost, "/enterprise/keys", nil)
	createContext.Request.Header.Set("Idempotency-Key", "create-once")
	createContext.Set(claimsContextKey, claims)
	h.createKey(createContext)
	require.Equal(t, http.StatusCreated, createRecorder.Code)
	require.Equal(t, "no-store", createRecorder.Header().Get("Cache-Control"))
	require.Equal(t, "no-cache", createRecorder.Header().Get("Pragma"))
	require.Len(t, store.createParams, 1)
	require.Equal(t, int64(11), store.createParams[0].EnterpriseID)
	require.Equal(t, int64(22), store.createParams[0].EmployeeID)
	require.Equal(t, "enterprise_employee:22", store.createParams[0].ActorRef)
	require.Contains(t, createRecorder.Body.String(), "test-generated-key")

	rotateRecorder := httptest.NewRecorder()
	rotateContext, _ := gin.CreateTestContext(rotateRecorder)
	rotateContext.Request = httptest.NewRequest(http.MethodPost, "/enterprise/keys/rotate", strings.NewReader(`{"expected_api_key_id":67}`))
	rotateContext.Request.Header.Set("Content-Type", "application/json")
	rotateContext.Request.Header.Set("Idempotency-Key", "rotate-once")
	rotateContext.Set(claimsContextKey, claims)
	h.rotateKey(rotateContext)
	require.Equal(t, http.StatusOK, rotateRecorder.Code)
	require.Len(t, store.rotateParams, 1)
	require.Equal(t, int64(11), store.rotateParams[0].EnterpriseID)
	require.Equal(t, int64(22), store.rotateParams[0].EmployeeID)
	require.Equal(t, int64(67), store.rotateParams[0].ExpectedAPIKeyID)
	require.NotContains(t, rotateRecorder.Body.String(), "must-not-return-on-replay")
}

func TestAdminEmployeeKeyHandlersUseAdminEnterpriseAndPathEmployee(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &employeeKeyStoreStub{
		createResult: &enterprise.EmployeeKeyMutationResult{
			Key:       &enterprise.EmployeeKey{ID: 68, MaskedKey: "sk-adm...0002", Status: "active"},
			Plaintext: "admin-generated-key",
		},
		rotateResult: &enterprise.EmployeeKeyMutationResult{
			Key:       &enterprise.EmployeeKey{ID: 69, MaskedKey: "sk-adm...0003", Status: "active"},
			Plaintext: "must-not-return-on-replay",
			Replayed:  true,
		},
	}
	h := NewHandler(nil, store, employeeKeyGeneratorStub{value: "admin-generated-key"}, nil)
	claims := &Claims{EnterpriseID: 11, PrincipalType: "admin", PrincipalID: 7, Role: "enterprise_admin", SessionID: "session-admin"}

	createRecorder := httptest.NewRecorder()
	createContext, _ := gin.CreateTestContext(createRecorder)
	createContext.Request = httptest.NewRequest(http.MethodPost, "/enterprise/admin/employees/22/keys", nil)
	createContext.Request.Header.Set("Idempotency-Key", "admin-create-once")
	createContext.Params = gin.Params{{Key: "id", Value: "22"}}
	createContext.Set(claimsContextKey, claims)
	h.createAdminEmployeeKey(createContext)

	require.Equal(t, http.StatusCreated, createRecorder.Code)
	require.Equal(t, "no-store", createRecorder.Header().Get("Cache-Control"))
	require.Len(t, store.createParams, 1)
	require.Equal(t, int64(11), store.createParams[0].EnterpriseID)
	require.Equal(t, int64(22), store.createParams[0].EmployeeID)
	require.Equal(t, "enterprise_admin:7", store.createParams[0].ActorRef)
	require.Contains(t, createRecorder.Body.String(), "admin-generated-key")

	rotateRecorder := httptest.NewRecorder()
	rotateContext, _ := gin.CreateTestContext(rotateRecorder)
	rotateContext.Request = httptest.NewRequest(http.MethodPost, "/enterprise/admin/employees/22/keys/rotate", strings.NewReader(`{"expected_api_key_id":68}`))
	rotateContext.Request.Header.Set("Content-Type", "application/json")
	rotateContext.Request.Header.Set("Idempotency-Key", "admin-rotate-once")
	rotateContext.Params = gin.Params{{Key: "id", Value: "22"}}
	rotateContext.Set(claimsContextKey, claims)
	h.rotateAdminEmployeeKey(rotateContext)

	require.Equal(t, http.StatusOK, rotateRecorder.Code)
	require.Len(t, store.rotateParams, 1)
	require.Equal(t, int64(11), store.rotateParams[0].EnterpriseID)
	require.Equal(t, int64(22), store.rotateParams[0].EmployeeID)
	require.Equal(t, int64(68), store.rotateParams[0].ExpectedAPIKeyID)
	require.Equal(t, "enterprise_admin:7", store.rotateParams[0].ActorRef)
	require.NotContains(t, rotateRecorder.Body.String(), "must-not-return-on-replay")
}

func TestAdminEmployeeKeyRoutesRejectEmployeePrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &employeeKeyStoreStub{}
	h := NewHandler(nil, store, employeeKeyGeneratorStub{value: "must-not-be-generated"}, nil)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(claimsContextKey, &Claims{
			EnterpriseID: 11, PrincipalType: "employee", PrincipalID: 22,
			Role: "enterprise_employee", SessionID: "session-employee",
		})
		c.Next()
	})
	router.POST("/employees/:id/keys", requireEnterpriseAdmin, h.createAdminEmployeeKey)

	req := httptest.NewRequest(http.MethodPost, "/employees/22/keys", nil)
	req.Header.Set("Idempotency-Key", "must-not-reach-repository")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusForbidden, recorder.Code)
	require.Empty(t, store.createParams)
}

// TestEmployeeHomeComposesPersonalPoolAndRecentTrendWithoutFabricatingData 验证 e-01 员工首页
// 在个人 allocation 之外同时返回企业总池状态与近 7 天真实趋势，且来源不可用时不伪装为可用数据。
func TestEmployeeHomeComposesPersonalPoolAndRecentTrendWithoutFabricatingData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, mock := newMockService(t)
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM enterprise_employees`).WithArgs(int64(11), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`SELECT enterprise_subscription\.id, upstream_subscription\.weekly_window_start`).WithArgs(int64(11)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "weekly_window_start"}))
	mock.ExpectQuery(`SELECT COALESCE\(SUM\(l.actual_cost\).*e.billing_mode='balance'`).WithArgs(int64(11), int64(22)).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`SELECT CASE WHEN enterprise_subscription\.id IS NOT NULL`).WithArgs(int64(11)).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`SELECT DATE_TRUNC\('day', attribution\.request_at\)`).
		WithArgs(int64(11), int64(22), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"day", "requests", "actual_cost"}))
	store := &employeeKeyStoreStub{}
	h := NewHandler(svc, store, employeeKeyGeneratorStub{value: "unused"}, nil)
	claims := &Claims{EnterpriseID: 11, PrincipalType: "employee", PrincipalID: 22, Role: "enterprise_employee", SessionID: "session-1"}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/enterprise/home", nil)
	c.Set(claimsContextKey, claims)
	h.employeeHome(c)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Contains(t, recorder.Body.String(), `"enterprise_pool"`)
	require.Contains(t, recorder.Body.String(), `"recent_trend"`)
	require.Contains(t, recorder.Body.String(), `"source_status":"unavailable"`)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestEmployeeQuotaSnapshotSkipsPoolLookupInBalanceMode(t *testing.T) {
	svc, mock := newMockService(t)
	h := NewHandler(svc, nil, nil, nil)
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM enterprise_employees`).WithArgs(int64(11), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`SELECT enterprise_subscription\.id, upstream_subscription\.weekly_window_start`).WithArgs(int64(11)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "weekly_window_start"}))
	mock.ExpectQuery(`SELECT COALESCE\(SUM\(l.actual_cost\).*e.billing_mode='balance'`).WithArgs(int64(11), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"actual_cost", "requests"}).AddRow("3.50000000", int64(4)))

	usage, pool, err := h.employeeQuotaSnapshot(context.Background(), 11, 22)
	require.NoError(t, err)
	require.Equal(t, "balance", usage.WindowType)
	require.Equal(t, "available", usage.SourceStatus)
	require.Equal(t, "3.50000000", usage.ActualCost)
	require.Equal(t, int64(4), usage.Requests)
	require.Empty(t, pool.UnavailableReason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestEmployeeQuotaSnapshotHidesMixedWeeklyWindows(t *testing.T) {
	svc, mock := newMockService(t)
	usageAnchor := time.Date(2026, 9, 8, 0, 0, 0, 0, time.UTC)
	poolAnchor := usageAnchor.Add(7 * 24 * time.Hour)
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM enterprise_employees`).WithArgs(int64(11), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`SELECT enterprise_subscription\.id, upstream_subscription\.weekly_window_start`).WithArgs(int64(11)).
		WillReturnRows(currentEnterpriseWeekRows(int64(31), usageAnchor))
	mock.ExpectQuery(`(?s)SELECT COALESCE\(\(.*FROM enterprise_weekly_allocations`).WithArgs(int64(11), int64(31), int64(22), usageAnchor).
		WillReturnRows(sqlmock.NewRows([]string{"allocation", "actual_cost", "requests"}).AddRow("12.00000000", "2.00000000", int64(1)))
	mock.ExpectQuery(`FROM enterprises AS enterprise`).WithArgs(int64(11)).
		WillReturnRows(sqlmock.NewRows([]string{"status", "limit", "used", "remaining", "exhausted", "anchor", "unavailable_reason"}).
			AddRow("available", "100.00000000", "2.00000000", "98.00000000", false, poolAnchor, nil))

	h := NewHandler(svc, nil, nil, nil)
	usage, pool, err := h.employeeQuotaSnapshot(context.Background(), 11, 22)

	require.NoError(t, err)
	require.Equal(t, "unavailable", usage.SourceStatus)
	require.Equal(t, "unavailable", pool.SourceStatus)
	require.Equal(t, "window_mismatch", usage.UnavailableReason)
	require.Equal(t, "window_mismatch", pool.UnavailableReason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmployeeHandlerAttachesMaskedCurrentKeyWithinTenantScope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, mock := newMockService(t)
	created := time.Date(2026, 1, 8, 9, 24, 0, 0, time.UTC)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT employee.id, COALESCE(employee.current_email, employee.email), employee.status")).
		WithArgs(int64(11), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "status", "department_id", "department_name", "must_change_password", "terminated_at", "version", "created_at"}).
			AddRow(int64(22), "employee-a@example.com", "active", int64(7), "研发中心", false, nil, int64(2), created))
	store := &employeeKeyStoreStub{current: &enterprise.EmployeeKey{ID: 67, MaskedKey: "sk-tes...0001", Status: "active"}}
	h := NewHandler(svc, store, employeeKeyGeneratorStub{value: "unused"}, nil)
	claims := &Claims{EnterpriseID: 11, PrincipalType: "admin", PrincipalID: 1, Role: "enterprise_admin", SessionID: "session-1"}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/enterprise/admin/employees/22", nil)
	c.Params = gin.Params{{Key: "id", Value: "22"}}
	c.Set(claimsContextKey, claims)
	h.getEmployee(c)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, [2]int64{11, 22}, store.currentParams)
	require.Contains(t, recorder.Body.String(), "sk-tes...0001")
	require.Contains(t, recorder.Body.String(), "研发中心")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetEmployeeHandlerReturnsNotFoundForForeignEmployee(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, mock := newMockService(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT employee.id, COALESCE(employee.current_email, employee.email), employee.status")).
		WithArgs(int64(11), int64(99)).
		WillReturnError(sql.ErrNoRows)
	store := &employeeKeyStoreStub{}
	h := NewHandler(svc, store, employeeKeyGeneratorStub{value: "unused"}, nil)
	claims := &Claims{EnterpriseID: 11, PrincipalType: "admin", PrincipalID: 1, Role: "enterprise_admin", SessionID: "session-1"}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/enterprise/admin/employees/99", nil)
	c.Params = gin.Params{{Key: "id", Value: "99"}}
	c.Set(claimsContextKey, claims)
	h.getEmployee(c)

	require.Equal(t, http.StatusNotFound, recorder.Code)
	require.Equal(t, [2]int64{}, store.currentParams)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestEmployeeKeyHandlersRejectUntrustedOrIncompleteRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &employeeKeyStoreStub{}
	h := NewHandler(nil, store, employeeKeyGeneratorStub{value: "test-generated-key"}, nil)

	missingIdempotencyRecorder := httptest.NewRecorder()
	missingIdempotencyContext, _ := gin.CreateTestContext(missingIdempotencyRecorder)
	missingIdempotencyContext.Request = httptest.NewRequest(http.MethodPost, "/enterprise/keys", nil)
	missingIdempotencyContext.Set(claimsContextKey, &Claims{EnterpriseID: 11, PrincipalType: "employee", PrincipalID: 22, Role: "enterprise_employee", SessionID: "session-1"})
	h.createKey(missingIdempotencyContext)
	require.Equal(t, http.StatusBadRequest, missingIdempotencyRecorder.Code)
	require.Empty(t, store.createParams)

	adminRecorder := httptest.NewRecorder()
	adminContext, _ := gin.CreateTestContext(adminRecorder)
	adminContext.Request = httptest.NewRequest(http.MethodGet, "/enterprise/keys/current", nil)
	adminContext.Set(claimsContextKey, &Claims{EnterpriseID: 11, PrincipalType: "admin", PrincipalID: 22, Role: "enterprise_admin", SessionID: "session-2"})
	h.getCurrentKey(adminContext)
	require.Equal(t, http.StatusForbidden, adminRecorder.Code)
	require.Equal(t, [2]int64{}, store.currentParams)
}

func TestEmployeeKeyMutationRateLimitFailsClosedBeforeGeneratorAndRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct {
		name string
		path string
		body string
	}{
		{name: "create", path: "/keys"},
		{name: "disable", path: "/keys/disable", body: `{"expected_api_key_id":67}`},
		{name: "rotate", path: "/keys/rotate", body: `{"expected_api_key_id":67}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			rdb := redis.NewClient(&redis.Options{
				Addr:         "127.0.0.1:1",
				DialTimeout:  25 * time.Millisecond,
				ReadTimeout:  25 * time.Millisecond,
				WriteTimeout: 25 * time.Millisecond,
			})
			t.Cleanup(func() { _ = rdb.Close() })
			store := &employeeKeyStoreStub{}
			generator := &countingEmployeeKeyGenerator{value: "must-not-be-generated"}
			h := NewHandler(nil, store, generator, rdb)
			router := gin.New()
			root := router.Group("")
			root.Use(func(c *gin.Context) {
				c.Set(claimsContextKey, &Claims{
					EnterpriseID: 11, PrincipalType: "employee", PrincipalID: 22,
					Role: "enterprise_employee", SessionID: "session-1",
				})
				c.Next()
			})
			root.POST("/keys", h.employeeKeyMutationRateLimit(), h.createKey)
			root.POST("/keys/disable", h.employeeKeyMutationRateLimit(), h.disableKey)
			root.POST("/keys/rotate", h.employeeKeyMutationRateLimit(), h.rotateKey)

			req := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", "must-not-reach-repository")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			require.Equal(t, http.StatusTooManyRequests, recorder.Code)
			require.Empty(t, store.createParams)
			require.Empty(t, store.disableParams)
			require.Empty(t, store.rotateParams)
			require.Zero(t, generator.calls)
		})
	}
}

func TestRegisteredAdminKeyRevokeRateLimitFailsClosedBeforeStore(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, mock := newMockService(t)
	const email = "admin@example.com"
	const passwordHash = "admin-password-hash"
	claims := Claims{
		EnterpriseID: 1, PrincipalType: "admin", PrincipalID: 5,
		AuthVersion: expectedUserTokenVersion(email, passwordHash), Role: "enterprise_admin", SessionID: "session-1",
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(svc.secret)
	require.NoError(t, err)
	mock.ExpectQuery("SELECT id, name, LOWER.*FROM enterprises").WithArgs("acme.example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "host", "admin_user_id", "status", "billing_mode"}).AddRow(1, "Acme", "acme.example.com", 5, "active", "subscription"))
	mock.ExpectQuery("SELECT users.email, users.password_hash, users.status").WithArgs(int64(1), int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"email", "password_hash", "status"}).AddRow(email, passwordHash, "active"))
	mock.ExpectQuery("SELECT EXISTS").WithArgs(int64(1), "session-1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	rdb := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:1",
		DialTimeout:  25 * time.Millisecond,
		ReadTimeout:  25 * time.Millisecond,
		WriteTimeout: 25 * time.Millisecond,
	})
	t.Cleanup(func() { _ = rdb.Close() })
	store := &employeeKeyStoreStub{}
	h := NewHandler(svc, store, nil, rdb)
	router := gin.New()
	h.RegisterRoutes(router.Group("/api/v1"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enterprise/admin/keys/67/revoke", nil)
	req.Host = "acme.example.com"
	req.Header.Set("Authorization", "Bearer "+raw)
	req.Header.Set("Idempotency-Key", "must-not-reach-store")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Zero(t, store.revokeCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestEmployeeKeyMutationRateLimitIsolatesPrincipalTypesWithSameID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	server := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	h := NewHandler(nil, nil, nil, rdb)
	router := gin.New()

	register := func(path, principalType string) {
		router.POST(path, func(c *gin.Context) {
			c.Set(claimsContextKey, &Claims{
				EnterpriseID: 11, PrincipalType: principalType, PrincipalID: 22,
			})
			c.Next()
		}, h.employeeKeyMutationRateLimit(), func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		})
	}
	register("/employee", "employee")
	register("/admin", "admin")

	perform := func(path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, path, nil))
		return recorder
	}
	for i := 0; i < employeeKeyMutationRateLimit; i++ {
		require.Equal(t, http.StatusNoContent, perform("/employee").Code)
	}
	require.Equal(t, http.StatusTooManyRequests, perform("/employee").Code)
	require.Equal(t, http.StatusNoContent, perform("/admin").Code)
}

func TestEmployeeKeyRotationPlaintextResponseIsNeverStoredByHTTPCaches(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &employeeKeyStoreStub{
		rotateResult: &enterprise.EmployeeKeyMutationResult{
			Key:       &enterprise.EmployeeKey{ID: 69, MaskedKey: "sk-tes...0003", Status: "active"},
			Plaintext: "test-rotation-key",
		},
	}
	h := NewHandler(nil, store, employeeKeyGeneratorStub{value: "test-rotation-key"}, nil)
	claims := &Claims{EnterpriseID: 11, PrincipalType: "employee", PrincipalID: 22, Role: "enterprise_employee", SessionID: "session-1"}
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/enterprise/keys/rotate", strings.NewReader(`{"expected_api_key_id":67}`))
	context.Request.Header.Set("Content-Type", "application/json")
	context.Request.Header.Set("Idempotency-Key", "rotate-once")
	context.Set(claimsContextKey, claims)

	h.rotateKey(context)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "no-store", recorder.Header().Get("Cache-Control"))
	require.Equal(t, "no-cache", recorder.Header().Get("Pragma"))
}

func TestEnterprisePublicAuthRateLimits(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name  string
		path  string
		limit int
	}{
		{name: "login", path: "/api/v1/enterprise/auth/login", limit: 20},
		{name: "refresh", path: "/api/v1/enterprise/auth/refresh", limit: 30},
		{name: "forgot password", path: "/api/v1/enterprise/auth/forgot-password", limit: 5},
		{name: "reset password", path: "/api/v1/enterprise/auth/reset-password", limit: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := miniredis.RunT(t)
			rdb := redis.NewClient(&redis.Options{Addr: server.Addr()})
			t.Cleanup(func() { _ = rdb.Close() })
			router := gin.New()
			newEnterpriseRateLimitTestHandler(rdb).RegisterRoutes(router.Group("/api/v1"))

			for i := 0; i < tt.limit; i++ {
				recorder := performEnterpriseAuthRequest(router, tt.path, "acme.example.com", "198.51.100.10")
				require.Equal(t, http.StatusBadRequest, recorder.Code, "allowed request must reach the handler")
			}

			recorder := performEnterpriseAuthRequest(router, tt.path, "acme.example.com", "198.51.100.10")
			require.Equal(t, http.StatusTooManyRequests, recorder.Code)
			require.Equal(t, "60", recorder.Header().Get("Retry-After"))
			require.Contains(t, recorder.Body.String(), "rate limit exceeded")
		})
	}
}

func TestEnterprisePublicAuthRateLimitFailsClosedWhenRedisUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rdb := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:1",
		DialTimeout:  25 * time.Millisecond,
		ReadTimeout:  25 * time.Millisecond,
		WriteTimeout: 25 * time.Millisecond,
	})
	t.Cleanup(func() { _ = rdb.Close() })
	router := gin.New()
	newEnterpriseRateLimitTestHandler(rdb).RegisterRoutes(router.Group("/api/v1"))

	for _, path := range []string{
		"/api/v1/enterprise/auth/login",
		"/api/v1/enterprise/auth/refresh",
		"/api/v1/enterprise/auth/forgot-password",
		"/api/v1/enterprise/auth/reset-password",
	} {
		recorder := performEnterpriseAuthRequest(router, path, "acme.example.com", "198.51.100.10")
		require.Equal(t, http.StatusTooManyRequests, recorder.Code, path)
		require.Contains(t, recorder.Body.String(), "rate limit exceeded", path)
	}
}

func TestEnterprisePublicAuthRateLimitIsolatesEnterpriseAndClientWithoutPIIKeys(t *testing.T) {
	gin.SetMode(gin.TestMode)
	server := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	router := gin.New()
	newEnterpriseRateLimitTestHandler(rdb).RegisterRoutes(router.Group("/api/v1"))

	for i := 0; i < 20; i++ {
		require.Equal(t, http.StatusBadRequest, performEnterpriseAuthRequest(
			router, "/api/v1/enterprise/auth/login", "acme.example.com", "198.51.100.10",
		).Code)
	}
	require.Equal(t, http.StatusTooManyRequests, performEnterpriseAuthRequest(
		router, "/api/v1/enterprise/auth/login", "acme.example.com", "198.51.100.10",
	).Code)
	require.Equal(t, http.StatusBadRequest, performEnterpriseAuthRequest(
		router, "/api/v1/enterprise/auth/login", "other.example.com", "198.51.100.10",
	).Code)
	require.Equal(t, http.StatusBadRequest, performEnterpriseAuthRequest(
		router, "/api/v1/enterprise/auth/login", "acme.example.com", "198.51.100.11",
	).Code)

	keys := server.Keys()
	require.Len(t, keys, 3)
	for _, key := range keys {
		require.True(t, strings.HasPrefix(key, "rate_limit:enterprise-auth-login"), key)
		require.NotContains(t, key, "acme.example.com")
		require.NotContains(t, key, "other.example.com")
		require.NotContains(t, key, "198.51.100.")
	}
}

func TestEnterprisePublicAuthRateLimitRejectsUnknownHostChurnBeforeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	server := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	h := newEnterpriseRateLimitTestHandler(rdb)
	handlerCalls := 0
	router := gin.New()
	handlers := append(h.publicAuthRateLimits("enterprise-auth-test", 1), func(c *gin.Context) {
		handlerCalls++
		c.Status(http.StatusNoContent)
	})
	router.POST("/test", handlers...)

	for i := 0; i < 10; i++ {
		recorder := performEnterpriseAuthRequest(router, "/test", fmt.Sprintf("unknown-%d.invalid", i), "198.51.100.10")
		require.Equal(t, http.StatusUnauthorized, recorder.Code)
	}
	require.Zero(t, handlerCalls)
	require.Empty(t, server.Keys())
}

func TestEnterprisePublicAuthRateLimitIgnoresUntrustedForwardedIPAndNormalizedHostChurn(t *testing.T) {
	gin.SetMode(gin.TestMode)
	server := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	h := newEnterpriseRateLimitTestHandler(rdb)

	handlerCalls := 0
	router := gin.New()
	require.NoError(t, router.SetTrustedProxies([]string{"10.0.0.0/8"}))
	router.Use(func(c *gin.Context) {
		ippkg.SetForwardedIPSettings(c, true, nil)
		c.Next()
	})
	handlers := append(h.publicAuthRateLimits("enterprise-auth-test", 1), func(c *gin.Context) {
		handlerCalls++
		c.Status(http.StatusNoContent)
	})
	router.POST("/test", handlers...)

	hosts := []string{"acme.example.com", "ACME.EXAMPLE.COM", "acme.example.com.", "acme.example.com:443"}
	for i, host := range hosts {
		req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader("{"))
		req.Host = host
		req.RemoteAddr = "198.51.100.10:1234"
		req.Header.Set("CF-Connecting-IP", fmt.Sprintf("203.0.113.%d", i+1))
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		if i == 0 {
			require.Equal(t, http.StatusNoContent, recorder.Code)
		} else {
			require.Equal(t, http.StatusTooManyRequests, recorder.Code)
		}
	}
	require.Equal(t, 1, handlerCalls)
}

func TestEnterprisePublicAuthRateLimitDoesNotShareTransportPeerAcrossTrustedClients(t *testing.T) {
	gin.SetMode(gin.TestMode)
	server := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	h := newEnterpriseRateLimitTestHandler(rdb)

	peerKey := "rate_limit:enterprise-auth-test-peer:" + hashRateLimitScope("10.0.0.2")
	if err := server.Set(peerKey, "1000"); err != nil {
		t.Fatalf("seed rate limit key: %v", err)
	}
	server.SetTTL(peerKey, time.Minute)

	handlerCalls := 0
	router := gin.New()
	require.NoError(t, router.SetTrustedProxies([]string{"10.0.0.0/8"}))
	handlers := append(h.publicAuthRateLimits("enterprise-auth-test", 1), func(c *gin.Context) {
		handlerCalls++
		c.Status(http.StatusNoContent)
	})
	router.POST("/test", handlers...)

	request := func(host, clientIP string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader("{"))
		req.Host = host
		req.RemoteAddr = "10.0.0.2:1234"
		req.Header.Set("X-Forwarded-For", clientIP)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		return recorder
	}

	require.Equal(t, http.StatusNoContent, request("acme.example.com", "198.51.100.10").Code)
	require.Equal(t, http.StatusNoContent, request("other.example.com", "198.51.100.10").Code)
	require.Equal(t, http.StatusNoContent, request("acme.example.com", "198.51.100.11").Code)
	require.Equal(t, http.StatusTooManyRequests, request("acme.example.com", "198.51.100.10").Code)
	require.Equal(t, 3, handlerCalls)
}

func TestEnterprisePublicAuthRateLimitSkipsHandlerWhenRedisUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rdb := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:1",
		DialTimeout:  25 * time.Millisecond,
		ReadTimeout:  25 * time.Millisecond,
		WriteTimeout: 25 * time.Millisecond,
	})
	t.Cleanup(func() { _ = rdb.Close() })
	h := newEnterpriseRateLimitTestHandler(rdb)

	handlerCalls := 0
	router := gin.New()
	handlers := append(h.publicAuthRateLimits("enterprise-auth-test", 1), func(c *gin.Context) {
		handlerCalls++
		c.Status(http.StatusNoContent)
	})
	router.POST("/test", handlers...)

	recorder := performEnterpriseAuthRequest(router, "/test", "acme.example.com", "198.51.100.10")
	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Contains(t, recorder.Body.String(), "rate limit exceeded")
	require.Zero(t, handlerCalls)
}

func performEnterpriseAuthRequest(router http.Handler, path, host, clientIP string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{"))
	req.Host = host
	req.RemoteAddr = clientIP + ":1234"
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func newEnterpriseRateLimitTestHandler(rdb *redis.Client) *Handler {
	h := NewHandler(nil, nil, nil, rdb)
	h.resolveRateLimitEnterprise = func(_ context.Context, host string) (int64, error) {
		switch host {
		case "acme.example.com":
			return 1, nil
		case "other.example.com":
			return 2, nil
		default:
			return 0, errWrongHost
		}
	}
	return h
}
