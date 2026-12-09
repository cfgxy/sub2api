package enterpriseidentity

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/enterprise"
	"github.com/Wei-Shaw/sub2api/internal/middleware"
	ippkg "github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

const (
	claimsContextKey                         = "enterprise_identity_claims"
	enterpriseAuthRateLimitScopeContextKey   = "enterprise_auth_rate_limit_scope"
	employeeKeyMutationRateLimitKey          = "enterprise-employee-key-mutation"
	employeeKeyMutationRateLimit             = 10
	employeeKeyMutationRateLimitWindow       = time.Minute
	employeeKeyAuditReasonTargetUnavailable  = "target_unavailable"
	employeeKeyAuditReasonKeyConflict        = "key_conflict"
	employeeKeyAuditReasonIdempotency        = "idempotency_conflict"
	employeeKeyAuditReasonProvisionLimit     = "provision_limit"
	employeeKeyAuditReasonSeatLimit          = "seat_limit"
	employeeKeyAuditReasonServiceUnavailable = "service_unavailable"
	employeeKeyAuditReasonNoAvailableResult  = "no_available_result"
	employeeKeyAuditReasonPermissionDenied   = "permission_denied"
	employeeKeyAuditReasonRateLimited        = "rate_limited"
	adminKeyMutationHandlerReachedContextKey = "enterprise_admin_key_mutation_handler_reached"
)

type Handler struct {
	service                    *Service
	keyRepository              employeeKeyStore
	guideGroupStore            enterpriseGuideGroupStore
	guideModels                enterpriseGuideModelList
	apiKeyService              employeeKeyGenerator
	rateLimiter                *middleware.RateLimiter
	resolveRateLimitEnterprise func(context.Context, string) (int64, error)
	workbench                  *WorkbenchHandler
}

type employeeKeyStore interface {
	GetEmployeeCurrentKey(context.Context, int64, int64) (*enterprise.EmployeeKey, error)
	CreateEmployeeKey(context.Context, enterprise.EmployeeKeyMutationParams) (*enterprise.EmployeeKeyMutationResult, error)
	DisableEmployeeKey(context.Context, enterprise.EmployeeKeyMutationParams) (*enterprise.EmployeeKeyMutationResult, error)
	RotateEmployeeKey(context.Context, enterprise.EmployeeKeyMutationParams) (*enterprise.EmployeeKeyMutationResult, error)
}

type employeeOwnerKeyStore interface {
	GetEmployeeCurrentKeyForOwner(context.Context, int64, int64) (*enterprise.EmployeeKey, error)
}

type enterpriseGuideGroupStore interface {
	GetEmployeeGuideGroupID(context.Context, int64, int64) (*int64, error)
}

type enterpriseGuideModelList interface {
	ListEnterpriseGuideModels(context.Context, int64) ([]service.EnterpriseGuideModel, error)
}

type enterpriseAdminKeyStore interface {
	ListEnterpriseKeys(context.Context, int64) ([]enterprise.EnterpriseKeySummary, error)
	RevokeEnterpriseKey(context.Context, int64, int64, string, string) (*enterprise.EmployeeKeyMutationResult, error)
}

type employeeKeyGenerator interface {
	GenerateKey() (string, error)
}

func NewHandler(service *Service, keyRepository employeeKeyStore, apiKeyService employeeKeyGenerator, redisClient *redis.Client) *Handler {
	h := &Handler{service: service, keyRepository: keyRepository, apiKeyService: apiKeyService, rateLimiter: middleware.NewRateLimiter(redisClient)}
	if store, ok := keyRepository.(enterpriseGuideGroupStore); ok {
		h.guideGroupStore = store
	}
	h.workbench = NewWorkbenchHandler(h)
	if service != nil {
		h.resolveRateLimitEnterprise = func(ctx context.Context, host string) (int64, error) {
			enterprise, err := service.enterpriseByHost(ctx, host)
			if err != nil {
				return 0, err
			}
			return enterprise.ID, nil
		}
	}
	return h
}

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	root := v1.Group("/enterprise")
	h.registerPublicAuthRoute(root, "/auth/login", "enterprise-auth-login", 20, h.login)
	h.registerPublicAuthRoute(root, "/auth/refresh", "enterprise-auth-refresh", 30, h.refresh)
	root.POST("/auth/logout", h.logout)
	h.registerPublicAuthRoute(root, "/auth/forgot-password", "enterprise-auth-forgot-password", 5, h.forgotPassword)
	h.registerPublicAuthRoute(root, "/auth/reset-password", "enterprise-auth-reset-password", 10, h.resetPassword)
	root.GET("/brand", h.getPublicBrand)
	root.GET("/brand/background", h.getPublicBrandBackground)
	root.GET("/brand/assets/:slot", h.getPublicBrandAsset)

	authenticated := root.Group("")
	authenticated.Use(h.authenticate())
	authenticated.POST("/password/first-change", h.changeInitialPassword)
	authenticated.POST("/password/change", h.changePassword)
	authenticated.GET("/sessions", h.listSessions)
	authenticated.GET("/sessions/:id", h.getSession)
	authenticated.DELETE("/sessions/:id", h.revokeSession)
	authenticated.DELETE("/sessions", h.revokeAllSessions)
	authenticated.GET("/keys/current", h.getCurrentKey)
	authenticated.GET("/guide/models", h.getGuideModels)
	authenticated.GET("/guide/api-endpoint", h.getGuideAPIEndpoint)
	authenticated.POST("/keys", h.employeeKeyMutationRateLimit(), h.createKey)
	authenticated.POST("/keys/disable", h.employeeKeyMutationRateLimit(), h.disableKey)
	authenticated.POST("/keys/rotate", h.employeeKeyMutationRateLimit(), h.rotateKey)
	authenticated.GET("/home", h.employeeHome)
	authenticated.GET("/usage/me", h.employeeUsage)
	authenticated.GET("/usage/me/details", h.employeeUsageDetails)
	authenticated.GET("/usage/me/trend", h.employeeUsageTrend)
	authenticated.GET("/profile", h.employeeProfile)

	admin := authenticated.Group("/admin")
	admin.Use(requireEnterpriseAdmin)
	admin.GET("/departments", h.listDepartments)
	admin.POST("/departments", h.createDepartment)
	admin.GET("/departments/:id/deletion-impact", h.previewDepartmentDeletion)
	admin.DELETE("/departments/:id", h.deleteDepartment)
	admin.GET("/employees", h.listEmployees)
	admin.GET("/employees/:id", h.getEmployee)
	admin.POST("/employees", h.createEmployee)
	admin.POST("/employees/:id/reset-password", h.resetEmployeePassword)
	admin.PATCH("/employees/:id", h.updateEmployee)
	admin.DELETE("/employees/:id", h.terminateEmployee)
	admin.GET("/brand", h.getBrand)
	admin.PUT("/brand", h.putBrand)
	admin.POST("/brand/background", h.uploadBrandBackground)
	admin.POST("/brand/assets/:slot", h.uploadBrandAsset)
	admin.POST("/brand/restore-defaults", h.restoreBrandDefaults)
	admin.GET("/keys", h.listAdminKeys)
	if h.workbench != nil {
		h.workbench.registerRoutes(admin)
	}

	adminKeyMutations := authenticated.Group("/admin")
	adminKeyMutations.POST(
		"/employees/:id/keys",
		h.auditAdminKeyMutationPreHandlerRejection("key.employee_create", "employee"),
		requireEnterpriseAdmin,
		h.employeeKeyMutationRateLimit(),
		markAdminKeyMutationHandlerReached,
		h.createAdminEmployeeKey,
	)
	adminKeyMutations.POST(
		"/employees/:id/keys/rotate",
		h.auditAdminKeyMutationPreHandlerRejection("key.employee_rotate", "employee"),
		requireEnterpriseAdmin,
		h.employeeKeyMutationRateLimit(),
		markAdminKeyMutationHandlerReached,
		h.rotateAdminEmployeeKey,
	)
	adminKeyMutations.POST(
		"/keys/:id/revoke",
		h.auditAdminKeyMutationPreHandlerRejection("key.revoke", "api_key"),
		requireEnterpriseAdmin,
		h.employeeKeyMutationRateLimit(),
		markAdminKeyMutationHandlerReached,
		h.revokeAdminKey,
	)
}

func (h *Handler) registerPublicAuthRoute(root *gin.RouterGroup, path, key string, limit int, handler gin.HandlerFunc) {
	handlers := append(h.publicAuthRateLimits(key, limit), handler)
	root.POST(path, handlers...)
}

func (h *Handler) publicAuthRateLimits(key string, limit int) []gin.HandlerFunc {
	resolveEnterprise := func(c *gin.Context) {
		if h.resolveRateLimitEnterprise == nil {
			response.Error(c, http.StatusServiceUnavailable, "enterprise authentication is unavailable")
			c.Abort()
			return
		}
		enterpriseID, err := h.resolveRateLimitEnterprise(c.Request.Context(), requestHost(c.Request))
		if response.ErrorFrom(c, err) {
			c.Abort()
			return
		}
		c.Set(enterpriseAuthRateLimitScopeContextKey, enterpriseID)
		c.Next()
	}
	enterpriseClientLimit := h.rateLimiter.LimitWithOptions(key, limit, time.Minute, middleware.RateLimitOptions{
		FailureMode: middleware.RateLimitFailClose,
		KeyFunc: func(c *gin.Context, _ string) string {
			enterpriseID := c.GetInt64(enterpriseAuthRateLimitScopeContextKey)
			clientIP := ippkg.GetTrustedClientIP(c)
			return hashRateLimitScope(strconv.FormatInt(enterpriseID, 10) + "\x00" + clientIP)
		},
	})
	return []gin.HandlerFunc{resolveEnterprise, enterpriseClientLimit}
}

func (h *Handler) employeeKeyMutationRateLimit() gin.HandlerFunc {
	return h.rateLimiter.LimitWithOptions(
		employeeKeyMutationRateLimitKey,
		employeeKeyMutationRateLimit,
		employeeKeyMutationRateLimitWindow,
		middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
			KeyFunc: func(c *gin.Context, _ string) string {
				claims := mustClaims(c)
				if claims == nil {
					return hashRateLimitScope("0\x000")
				}
				return hashRateLimitScope(
					strconv.FormatInt(claims.EnterpriseID, 10) + "\x00" + claims.PrincipalType + "\x00" + strconv.FormatInt(claims.PrincipalID, 10),
				)
			},
		},
	)
}

func hashRateLimitScope(scope string) string {
	digest := sha256.Sum256([]byte(scope))
	return fmt.Sprintf("%x", digest)
}

func (h *Handler) authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := strings.Fields(c.GetHeader("Authorization"))
		if len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") {
			response.Unauthorized(c, "Authorization header format must be 'Bearer {token}'")
			c.Abort()
			return
		}
		claims, principal, err := h.service.Authenticate(c.Request.Context(), requestHost(c.Request), auth[1])
		if err != nil {
			response.ErrorFrom(c, err)
			c.Abort()
			return
		}
		// 以数据库现值判定强制改密：JWT 内的 claim 在首改完成后即过期，继续采信会迫使用户重新登录。
		if principal.ForceChange && !strings.HasSuffix(c.Request.URL.Path, "/password/first-change") {
			response.ErrorFrom(c, errForceChange)
			c.Abort()
			return
		}
		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

func (h *Handler) EnterpriseAdminOrJWT(jwtAuth gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := strings.Fields(c.GetHeader("Authorization"))
		if len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") || !looksLikeEnterpriseToken(auth[1]) {
			jwtAuth(c)
			return
		}

		claims, principal, err := h.service.Authenticate(c.Request.Context(), requestHost(c.Request), auth[1])
		if err != nil {
			response.ErrorFrom(c, err)
			c.Abort()
			return
		}
		if principal.ForceChange {
			response.ErrorFrom(c, errForceChange)
			c.Abort()
			return
		}

		c.Set(claimsContextKey, claims)
		c.Set(string(servermiddleware.ContextKeyUser), servermiddleware.AuthSubject{UserID: principal.PrincipalID})
		c.Set(string(servermiddleware.ContextKeyUserRole), principal.Role)
		c.Set(servermiddleware.ContextKeyAuthEmail, principal.Email)
		c.Set(servermiddleware.ContextKeySessionID, claims.SessionID)
		if principal.Role != "enterprise_admin" {
			response.Forbidden(c, "enterprise administrator permission is required")
			c.Abort()
			return
		}
		c.Next()
	}
}

func looksLikeEnterpriseToken(raw string) bool {
	if len(raw) > service.MaxTokenLength {
		return false
	}
	claims := new(Claims)
	if _, _, err := new(jwt.Parser).ParseUnverified(raw, claims); err != nil {
		return false
	}
	return claims.EnterpriseID > 0 && claims.PrincipalID > 0 && claims.SessionID != "" &&
		(claims.PrincipalType == "admin" || claims.PrincipalType == "employee")
}

func requireEnterpriseAdmin(c *gin.Context) {
	claims := mustClaims(c)
	if claims == nil || claims.Role != "enterprise_admin" {
		response.Forbidden(c, "enterprise administrator permission is required")
		c.Abort()
		return
	}
	c.Next()
}

func (h *Handler) auditAdminKeyMutationPreHandlerRejection(eventType, entityType string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		reason := adminKeyMutationPreHandlerRejectionReason(
			c.Writer.Status(),
			c.GetBool(adminKeyMutationHandlerReachedContextKey),
		)
		if reason == "" {
			return
		}
		claims := mustClaims(c)
		if claims == nil {
			return
		}
		ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
		h.recordRejectedAudit(ctx, claims.EnterpriseID, eventType, entityType, safelyParsedPathID(c), reason)
	}
}

func adminKeyMutationPreHandlerRejectionReason(status int, handlerReached bool) string {
	if handlerReached {
		return ""
	}
	switch status {
	case http.StatusForbidden:
		return employeeKeyAuditReasonPermissionDenied
	case http.StatusTooManyRequests:
		return employeeKeyAuditReasonRateLimited
	default:
		return ""
	}
}

func markAdminKeyMutationHandlerReached(c *gin.Context) {
	c.Set(adminKeyMutationHandlerReachedContextKey, true)
	c.Next()
}

func safelyParsedPathID(c *gin.Context) *int64 {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return nil
	}
	return &id
}

func mustClaims(c *gin.Context) *Claims {
	value, ok := c.Get(claimsContextKey)
	if !ok {
		return nil
	}
	claims, _ := value.(*Claims)
	return claims
}

func ClaimsFromContext(c *gin.Context) (Claims, bool) {
	claims := mustClaims(c)
	if claims == nil {
		return Claims{}, false
	}
	return *claims, true
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
type resetRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required"`
}
type forgotRequest struct {
	Email string `json:"email" binding:"required,email"`
}
type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}
type firstChangePasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required"`
}
type departmentRequest struct {
	Name string `json:"name" binding:"required"`
}
type employeeCreateRequest struct {
	Email           string `json:"email" binding:"required,email"`
	InitialPassword string `json:"initial_password" binding:"required"`
	DepartmentID    *int64 `json:"department_id"`
}
type employeeUpdateRequest struct {
	Status       string `json:"status" binding:"required"`
	DepartmentID *int64 `json:"department_id"`
	Version      int64  `json:"version" binding:"required"`
}
type employeeKeyMutationRequest struct {
	ExpectedAPIKeyID int64 `json:"expected_api_key_id"`
}

type platformEnterpriseRequest struct {
	Name                  string                   `json:"name" binding:"required"`
	Host                  string                   `json:"portal_host" binding:"required"`
	DedicatedUpstreamUser int64                    `json:"dedicated_upstream_user_id" binding:"required"`
	SeatCount             int                      `json:"seat_count" binding:"required,min=1,max=10000"`
	Reason                string                   `json:"reason" binding:"required"`
	BrandPresetID         string                   `json:"brand_preset_id"`
	BrandOverride         *EnterpriseBrandOverride `json:"brand_override"`
}

func (h *Handler) login(c *gin.Context) {
	var req loginRequest
	if !bind(c, &req) {
		return
	}
	pair, err := h.service.Login(c.Request.Context(), requestHost(c.Request), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, pair)
}

func (h *Handler) CreatePlatformEnterprise(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req platformEnterpriseRequest
	if !bind(c, &req) {
		return
	}
	item, err := h.service.CreateEnterprise(c.Request.Context(), CreateEnterpriseInput(req), subject.UserID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Created(c, item)
}

func (h *Handler) ListPlatformEnterprises(c *gin.Context) {
	items, err := h.service.ListPlatformEnterprises(c.Request.Context(), c.Query("search"), c.Query("status"))
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, items)
}

func (h *Handler) GetPlatformEnterprise(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.GetPlatformEnterprise(c.Request.Context(), id)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func (h *Handler) RefreshPlatformEnterpriseSubscriptions(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	result, err := h.service.RefreshPlatformEnterpriseSubscriptions(c.Request.Context(), id, subject.UserID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, result)
}

func (h *Handler) DisablePlatformEnterprise(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if !bind(c, &req) {
		return
	}
	if response.ErrorFrom(c, h.service.DisableEnterprise(c.Request.Context(), id, subject.UserID, req.Reason)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) EnablePlatformEnterprise(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if !bind(c, &req) {
		return
	}
	if response.ErrorFrom(c, h.service.EnableEnterprise(c.Request.Context(), id, subject.UserID, req.Reason)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) UpdatePlatformEnterpriseHost(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		Host   string `json:"portal_host" binding:"required"`
		Reason string `json:"reason" binding:"required"`
	}
	if !bind(c, &req) {
		return
	}
	if response.ErrorFrom(c, h.service.UpdateEnterpriseHost(c.Request.Context(), id, subject.UserID, req.Host, req.Reason)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) UpdatePlatformEnterpriseSeats(c *gin.Context) {
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		SeatCount int    `json:"seat_count" binding:"required,min=1,max=10000"`
		Reason    string `json:"reason" binding:"required"`
	}
	if !bind(c, &req) {
		return
	}
	if response.ErrorFrom(c, h.service.UpdateEnterpriseSeats(c.Request.Context(), id, subject.UserID, req.SeatCount, req.Reason)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) refresh(c *gin.Context) {
	var req refreshRequest
	if !bind(c, &req) {
		return
	}
	pair, err := h.service.Refresh(c.Request.Context(), requestHost(c.Request), req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, pair)
}

func (h *Handler) logout(c *gin.Context) {
	var req refreshRequest
	if !bind(c, &req) {
		return
	}
	if response.ErrorFrom(c, h.service.Logout(c.Request.Context(), requestHost(c.Request), req.RefreshToken)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) forgotPassword(c *gin.Context) {
	var req forgotRequest
	if !bind(c, &req) {
		return
	}
	resetBaseURL := "https://" + requestHost(c.Request) + "/enterprise/reset-password"
	ctx := WithAuditActor(c.Request.Context(), "enterprise_public")
	if response.ErrorFrom(c, h.service.RequestReset(ctx, requestHost(c.Request), req.Email, resetBaseURL, c.GetHeader("Accept-Language"))) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) resetPassword(c *gin.Context) {
	var req resetRequest
	if !bind(c, &req) {
		return
	}
	ctx := WithAuditActor(c.Request.Context(), "enterprise_public")
	if response.ErrorFrom(c, h.service.ResetPassword(ctx, requestHost(c.Request), req.Token, req.Password)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) changeInitialPassword(c *gin.Context) {
	var req firstChangePasswordRequest
	if !bind(c, &req) {
		return
	}
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	if response.ErrorFrom(c, h.service.ChangeInitialPassword(ctx, claims, req.NewPassword)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) resetEmployeePassword(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	password, err := h.service.ResetEmployeePassword(ctx, claims, id)
	if response.ErrorFrom(c, err) {
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, gin.H{"initial_password": password, "must_change_password": true})
}

func (h *Handler) changePassword(c *gin.Context) {
	var req changePasswordRequest
	if !bind(c, &req) {
		return
	}
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	if response.ErrorFrom(c, h.service.ChangePassword(ctx, claims, req.CurrentPassword, req.NewPassword)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) listSessions(c *gin.Context) {
	items, err := h.service.ListSessions(c.Request.Context(), mustClaims(c))
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, items)
}

func (h *Handler) getSession(c *gin.Context) {
	items, err := h.service.ListSessions(c.Request.Context(), mustClaims(c))
	if response.ErrorFrom(c, err) {
		return
	}
	for _, item := range items {
		if item.ID == c.Param("id") {
			response.Success(c, item)
			return
		}
	}
	response.ErrorFrom(c, errNotFound)
}

func (h *Handler) revokeSession(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	if response.ErrorFrom(c, h.service.RevokeSession(ctx, claims, c.Param("id"))) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) revokeAllSessions(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	if response.ErrorFrom(c, h.service.RevokeAllSessions(ctx, claims)) {
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) getCurrentKey(c *gin.Context) {
	claims, ok := employeeClaims(c)
	if !ok {
		return
	}
	ownerStore, ok := h.keyRepository.(employeeOwnerKeyStore)
	if !ok {
		response.ErrorFrom(c, enterprise.ErrEmployeeKeyUnavailable)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	key, err := ownerStore.GetEmployeeCurrentKeyForOwner(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, key)
}

func (h *Handler) getGuideAPIEndpoint(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	endpoint, err := h.service.guideAPIEndpoint(c.Request.Context(), mustClaims(c).EnterpriseID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, gin.H{"base_url": endpoint})
}

func (h *Handler) getGuideModels(c *gin.Context) {
	claims, ok := employeeClaims(c)
	if !ok {
		return
	}
	if h.guideGroupStore == nil || h.guideModels == nil {
		response.ErrorFrom(c, enterprise.ErrEmployeeKeyUnavailable)
		return
	}
	c.Header("Cache-Control", "no-store")
	groupID, err := h.guideGroupStore.GetEmployeeGuideGroupID(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID)
	if response.ErrorFrom(c, err) {
		return
	}
	models := make([]service.EnterpriseGuideModel, 0)
	if groupID != nil {
		listed, err := h.guideModels.ListEnterpriseGuideModels(c.Request.Context(), *groupID)
		if response.ErrorFrom(c, err) {
			return
		}
		models = append(models, listed...)
	}
	response.Success(c, gin.H{"object": "list", "data": models})
}

func (h *Handler) employeeHome(c *gin.Context) {
	claims, ok := employeeClaims(c)
	if !ok {
		return
	}
	usage, pool, err := h.employeeQuotaSnapshot(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID)
	if response.ErrorFrom(c, err) {
		return
	}
	recentSince := time.Now().AddDate(0, 0, -7)
	trend, err := h.service.ListEmployeeUsageTrend(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID, EmployeeUsageQuery{StartAt: &recentSince})
	if response.ErrorFrom(c, err) {
		return
	}
	var key *enterprise.EmployeeKey
	if h.keyRepository != nil {
		key, err = h.keyRepository.GetEmployeeCurrentKey(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID)
		if response.ErrorFrom(c, err) {
			return
		}
	}
	response.Success(c, gin.H{"usage": usage, "enterprise_pool": pool, "recent_trend": trend, "key": key})
}

func (h *Handler) employeeUsage(c *gin.Context) {
	claims, ok := employeeClaims(c)
	if !ok {
		return
	}
	usage, pool, err := h.employeeQuotaSnapshot(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, gin.H{"usage": usage, "enterprise_pool": pool})
}

// employeeQuotaSnapshot keeps employee and enterprise figures tied to one
// authoritative weekly anchor. The endpoint deliberately derives both tenant
// and employee scope from authentication claims; callers cannot choose either.
func (h *Handler) employeeQuotaSnapshot(ctx context.Context, enterpriseID, employeeID int64) (*EmployeeUsageSummary, *EnterprisePoolStatus, error) {
	usage, err := h.service.GetEmployeeUsage(ctx, enterpriseID, employeeID)
	if err != nil {
		return nil, nil, err
	}
	pool, err := h.service.GetEnterprisePoolStatus(ctx, enterpriseID)
	if err != nil {
		return nil, nil, err
	}
	if usage.SourceStatus == "unavailable" && usage.UnavailableReason == "" {
		usage.UnavailableReason = pool.UnavailableReason
	}
	if usage.SourceStatus == "available" && pool.SourceStatus == "available" &&
		(usage.WindowAnchor == nil || pool.WindowAnchor == nil || !usage.WindowAnchor.Equal(*pool.WindowAnchor)) {
		// A reset between the two reads must not be presented as one coherent
		// balance. Hide both figures until the next refresh returns one window.
		usage.SourceStatus, usage.UnavailableReason = "unavailable", "window_mismatch"
		pool.SourceStatus, pool.UnavailableReason = "unavailable", "window_mismatch"
	}
	return usage, pool, nil
}

func (h *Handler) employeeUsageDetails(c *gin.Context) {
	claims, ok := employeeClaims(c)
	if !ok {
		return
	}
	startAt, ok := parseOptionalTime(c, "start_at")
	if !ok {
		return
	}
	endAt, ok := parseOptionalTime(c, "end_at")
	if !ok {
		return
	}
	if startAt != nil && endAt != nil && !startAt.Before(*endAt) {
		response.BadRequest(c, "end_at must be after start_at")
		return
	}
	page, ok := parsePositiveQuery(c, "page", workbenchDefaultPage)
	if !ok {
		return
	}
	pageSize, ok := parsePositiveQuery(c, "page_size", workbenchDefaultPageSize)
	if !ok {
		return
	}
	if pageSize > workbenchMaxPageSize {
		pageSize = workbenchMaxPageSize
	}
	items, total, err := h.service.ListEmployeeUsage(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID,
		EmployeeUsageQuery{StartAt: startAt, EndAt: endAt, Page: page, PageSize: pageSize})
	if response.ErrorFrom(c, err) {
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

func (h *Handler) employeeUsageTrend(c *gin.Context) {
	claims, ok := employeeClaims(c)
	if !ok {
		return
	}
	startAt, ok := parseOptionalTime(c, "start_at")
	if !ok {
		return
	}
	endAt, ok := parseOptionalTime(c, "end_at")
	if !ok {
		return
	}
	if startAt != nil && endAt != nil && !startAt.Before(*endAt) {
		response.BadRequest(c, "end_at must be after start_at")
		return
	}
	items, err := h.service.ListEmployeeUsageTrend(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID,
		EmployeeUsageQuery{StartAt: startAt, EndAt: endAt})
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, items)
}

func (h *Handler) employeeProfile(c *gin.Context) {
	claims, ok := employeeClaims(c)
	if !ok {
		return
	}
	item, err := h.service.GetEmployee(c.Request.Context(), claims.EnterpriseID, claims.PrincipalID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func (h *Handler) createKey(c *gin.Context) {
	h.mutateKey(c, "create")
}

func (h *Handler) disableKey(c *gin.Context) {
	h.mutateKey(c, "disable")
}

func (h *Handler) rotateKey(c *gin.Context) {
	h.mutateKey(c, "rotate")
}

func (h *Handler) mutateKey(c *gin.Context, operation string) {
	claims, ok := employeeClaims(c)
	if !ok {
		return
	}
	h.mutateKeyForEmployee(
		c,
		operation,
		claims.EnterpriseID,
		claims.PrincipalID,
		fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID),
		nil,
	)
}

func (h *Handler) createAdminEmployeeKey(c *gin.Context) {
	h.mutateAdminEmployeeKey(c, "create")
}

func (h *Handler) rotateAdminEmployeeKey(c *gin.Context) {
	h.mutateAdminEmployeeKey(c, "rotate")
}

func (h *Handler) mutateAdminEmployeeKey(c *gin.Context, operation string) {
	claims := mustClaims(c)
	if claims == nil {
		response.Forbidden(c, "enterprise administrator permission is required")
		return
	}
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	employeeID, ok := pathID(c)
	if !ok {
		h.recordRejectedEmployeeKeyAudit(ctx, claims.EnterpriseID, operation, nil, 0, "invalid_request")
		return
	}
	h.mutateKeyForEmployee(c, operation, claims.EnterpriseID, employeeID, auditActor(ctx), func(expectedAPIKeyID int64, reason string) {
		h.recordRejectedEmployeeKeyAudit(ctx, claims.EnterpriseID, operation, &employeeID, expectedAPIKeyID, reason)
	})
}

func (h *Handler) mutateKeyForEmployee(
	c *gin.Context,
	operation string,
	enterpriseID, employeeID int64,
	actorRef string,
	recordRejected func(expectedAPIKeyID int64, reason string),
) {
	if h.keyRepository == nil || h.apiKeyService == nil {
		response.ErrorFrom(c, enterprise.ErrEmployeeKeyUnavailable)
		if recordRejected != nil {
			recordRejected(0, employeeKeyAuditReasonServiceUnavailable)
		}
		return
	}
	var req employeeKeyMutationRequest
	if operation != "create" && !bind(c, &req) {
		if recordRejected != nil {
			recordRejected(0, "invalid_request")
		}
		return
	}
	idempotencyKey := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if idempotencyKey == "" || len(idempotencyKey) > 128 {
		response.BadRequest(c, "Idempotency-Key header is required and must not exceed 128 characters")
		if recordRejected != nil {
			recordRejected(req.ExpectedAPIKeyID, "invalid_request")
		}
		return
	}
	plaintext := ""
	if operation == "create" || operation == "rotate" {
		var err error
		plaintext, err = h.apiKeyService.GenerateKey()
		if response.ErrorFrom(c, err) {
			if recordRejected != nil {
				recordRejected(req.ExpectedAPIKeyID, employeeKeyAuditReasonServiceUnavailable)
			}
			return
		}
	}
	params := enterprise.EmployeeKeyMutationParams{
		EnterpriseID: enterpriseID, EmployeeID: employeeID,
		ExpectedAPIKeyID: req.ExpectedAPIKeyID, IdempotencyKey: idempotencyKey,
		Plaintext: plaintext, ActorRef: actorRef,
	}
	var result *enterprise.EmployeeKeyMutationResult
	var err error
	switch operation {
	case "create":
		result, err = h.keyRepository.CreateEmployeeKey(c.Request.Context(), params)
	case "disable":
		result, err = h.keyRepository.DisableEmployeeKey(c.Request.Context(), params)
	case "rotate":
		result, err = h.keyRepository.RotateEmployeeKey(c.Request.Context(), params)
	}
	if response.ErrorFrom(c, err) {
		if recordRejected != nil {
			recordRejected(req.ExpectedAPIKeyID, employeeKeyRejectedAuditReason(err))
		}
		return
	}
	if result == nil || result.Key == nil {
		response.ErrorFrom(c, enterprise.ErrEmployeeKeyUnavailable)
		if recordRejected != nil {
			recordRejected(req.ExpectedAPIKeyID, employeeKeyAuditReasonNoAvailableResult)
		}
		return
	}
	if result.Replayed {
		result.Plaintext = ""
	}
	if result.Plaintext != "" {
		c.Header("Cache-Control", "no-store")
		c.Header("Pragma", "no-cache")
	}
	if operation == "create" && !result.Replayed {
		response.Created(c, result)
		return
	}
	response.Success(c, result)
}

func employeeKeyRejectedAuditReason(err error) string {
	switch {
	case errors.Is(err, enterprise.ErrEmployeeKeyNotFound):
		return employeeKeyAuditReasonTargetUnavailable
	case errors.Is(err, enterprise.ErrEmployeeKeyAlreadyActive), errors.Is(err, enterprise.ErrEmployeeKeyVersionConflict):
		return employeeKeyAuditReasonKeyConflict
	case errors.Is(err, enterprise.ErrEmployeeKeyIdempotency):
		return employeeKeyAuditReasonIdempotency
	case errors.Is(err, enterprise.ErrEmployeeKeyProvisionLimit):
		return employeeKeyAuditReasonProvisionLimit
	case errors.Is(err, enterprise.ErrEnterpriseSeatLimit):
		return employeeKeyAuditReasonSeatLimit
	case errors.Is(err, enterprise.ErrEmployeeKeyUnavailable):
		return employeeKeyAuditReasonServiceUnavailable
	default:
		return employeeKeyAuditReasonServiceUnavailable
	}
}

func (h *Handler) recordRejectedEmployeeKeyAudit(
	ctx context.Context,
	enterpriseID int64,
	operation string,
	employeeID *int64,
	expectedAPIKeyID int64,
	reason string,
) {
	if h.service == nil {
		return
	}
	payload := map[string]any{"result": "rejected", "reason": strings.TrimSpace(reason)}
	if employeeID != nil {
		payload["employee_id"] = *employeeID
	}
	if expectedAPIKeyID > 0 {
		payload["api_key_id"] = expectedAPIKeyID
	}
	_ = h.service.recordAuditEvent(ctx, enterpriseID, "key.employee_"+operation, "employee", employeeID, payload)
}

func employeeClaims(c *gin.Context) (*Claims, bool) {
	claims := mustClaims(c)
	if claims == nil || claims.PrincipalType != "employee" || claims.Role != "enterprise_employee" {
		response.Forbidden(c, "enterprise employee permission is required")
		return nil, false
	}
	return claims, true
}

func (h *Handler) getPublicBrand(c *gin.Context) {
	c.Header("Vary", "Host")
	c.Header("Cache-Control", "no-store")
	e, err := h.service.enterpriseByHost(c.Request.Context(), requestHost(c.Request))
	if response.ErrorFrom(c, err) {
		return
	}
	brand, err := h.service.GetBrand(c.Request.Context(), e.ID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, brand)
}

func (h *Handler) getPublicBrandBackground(c *gin.Context) {
	c.Header("Vary", "Host")
	e, err := h.service.enterpriseByHost(c.Request.Context(), requestHost(c.Request))
	if response.ErrorFrom(c, err) {
		return
	}
	data, contentType, err := h.service.ReadBrandBackground(c.Request.Context(), e.ID)
	if response.ErrorFrom(c, err) {
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, contentType, data)
}

func (h *Handler) listDepartments(c *gin.Context) {
	items, err := h.service.ListDepartments(c.Request.Context(), mustClaims(c).EnterpriseID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, items)
}
func (h *Handler) createDepartment(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	var req departmentRequest
	if !bind(c, &req) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "department.create", "department", nil, "invalid_request")
		return
	}
	item, err := h.service.CreateDepartment(ctx, claims.EnterpriseID, req.Name)
	if response.ErrorFrom(c, err) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "department.create", "department", nil, "rejected")
		return
	}
	response.Created(c, item)
}
func (h *Handler) previewDepartmentDeletion(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	impact, err := h.service.PreviewDepartmentDeletion(c.Request.Context(), mustClaims(c).EnterpriseID, id)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, impact)
}
func (h *Handler) deleteDepartment(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	id, ok := pathID(c)
	if !ok {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "department.disable", "department", nil, "invalid_request")
		return
	}
	if response.ErrorFrom(c, h.service.DeleteDepartment(ctx, claims.EnterpriseID, id)) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "department.disable", "department", &id, "rejected")
		return
	}
	response.Success(c, gin.H{"success": true})
}
func (h *Handler) listEmployees(c *gin.Context) {
	items, err := h.service.ListEmployees(c.Request.Context(), mustClaims(c).EnterpriseID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, items)
}
func (h *Handler) getEmployee(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	claims := mustClaims(c)
	item, err := h.service.GetEmployee(c.Request.Context(), claims.EnterpriseID, id)
	if response.ErrorFrom(c, err) {
		return
	}
	if h.keyRepository != nil {
		key, err := h.keyRepository.GetEmployeeCurrentKey(c.Request.Context(), claims.EnterpriseID, id)
		if response.ErrorFrom(c, err) {
			return
		}
		item.CurrentKey = key
	}
	response.Success(c, item)
}
func (h *Handler) createEmployee(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	var req employeeCreateRequest
	if !bind(c, &req) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "employee.create", "employee", nil, "invalid_request")
		return
	}
	item, err := h.service.CreateEmployee(ctx, claims.EnterpriseID, req.Email, req.InitialPassword, req.DepartmentID)
	if response.ErrorFrom(c, err) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "employee.create", "employee", nil, "rejected")
		return
	}
	response.Created(c, item)
}
func (h *Handler) updateEmployee(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	id, ok := pathID(c)
	if !ok {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "employee.update", "employee", nil, "invalid_request")
		return
	}
	var req employeeUpdateRequest
	if !bind(c, &req) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "employee.update", "employee", &id, "invalid_request")
		return
	}
	if response.ErrorFrom(c, h.service.UpdateEmployee(ctx, claims.EnterpriseID, id, req.Status, req.DepartmentID, req.Version)) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "employee.update", "employee", &id, "rejected")
		return
	}
	response.Success(c, gin.H{"success": true})
}
func (h *Handler) terminateEmployee(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	id, ok := pathID(c)
	if !ok {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "employee.terminate", "employee", nil, "invalid_request")
		return
	}
	if response.ErrorFrom(c, h.service.TerminateEmployee(ctx, claims.EnterpriseID, id)) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "employee.terminate", "employee", &id, "rejected")
		return
	}
	response.Success(c, gin.H{"success": true})
}

func (h *Handler) getBrand(c *gin.Context) {
	brand, err := h.service.GetBrand(c.Request.Context(), mustClaims(c).EnterpriseID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, brand)
}
func (h *Handler) putBrand(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	var req BrandUpdateInput
	if !bind(c, &req) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "brand.update", "enterprise_branding", &claims.EnterpriseID, "invalid_request")
		return
	}
	brand, err := h.service.PutBrandFields(ctx, claims.EnterpriseID, req)
	if response.ErrorFrom(c, err) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "brand.update", "enterprise_branding", &claims.EnterpriseID, "rejected")
		return
	}
	response.Success(c, brand)
}

func (h *Handler) uploadBrandBackground(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBrandBackgroundBytes+(1<<20))
	fileHeader, err := c.FormFile("file")
	if err != nil || fileHeader.Size <= 0 || fileHeader.Size > maxBrandBackgroundBytes {
		response.ErrorFrom(c, errInvalidBrand)
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "brand.background.upload", "enterprise_branding", &claims.EnterpriseID, "invalid_request")
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		response.ErrorFrom(c, errInvalidBrand)
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "brand.background.upload", "enterprise_branding", &claims.EnterpriseID, "rejected")
		return
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, maxBrandBackgroundBytes+1))
	if err != nil || int64(len(data)) > maxBrandBackgroundBytes {
		response.ErrorFrom(c, errInvalidBrand)
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "brand.background.upload", "enterprise_branding", &claims.EnterpriseID, "invalid_request")
		return
	}
	asset, err := h.service.UploadBrandBackground(ctx, claims.EnterpriseID, c.PostForm("sha256"), data)
	if response.ErrorFrom(c, err) {
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "brand.background.upload", "enterprise_branding", &claims.EnterpriseID, "rejected")
		return
	}
	response.Success(c, asset)
}

func (h *Handler) listAdminKeys(c *gin.Context) {
	store, ok := h.keyRepository.(enterpriseAdminKeyStore)
	if !ok {
		response.ErrorFrom(c, enterprise.ErrEmployeeKeyUnavailable)
		return
	}
	items, err := store.ListEnterpriseKeys(c.Request.Context(), mustClaims(c).EnterpriseID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, items)
}

func (h *Handler) revokeAdminKey(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	store, ok := h.keyRepository.(enterpriseAdminKeyStore)
	if !ok {
		response.ErrorFrom(c, enterprise.ErrEmployeeKeyUnavailable)
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "key.revoke", "api_key", nil, employeeKeyAuditReasonServiceUnavailable)
		return
	}
	id, ok := pathID(c)
	if !ok {
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "key.revoke", "api_key", nil, "invalid_request")
		return
	}
	idempotencyKey := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if idempotencyKey == "" || len(idempotencyKey) > 128 {
		response.BadRequest(c, "Idempotency-Key header is required and must not exceed 128 characters")
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "key.revoke", "api_key", &id, "invalid_request")
		return
	}
	result, err := store.RevokeEnterpriseKey(ctx, claims.EnterpriseID, id, idempotencyKey, auditActor(ctx))
	if response.ErrorFrom(c, err) {
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "key.revoke", "api_key", &id, employeeKeyRejectedAuditReason(err))
		return
	}
	if result == nil || result.Key == nil {
		response.ErrorFrom(c, enterprise.ErrEmployeeKeyUnavailable)
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "key.revoke", "api_key", &id, employeeKeyAuditReasonNoAvailableResult)
		return
	}
	result.Plaintext = ""
	response.Success(c, result)
}

func (h *Handler) recordRejectedAudit(ctx context.Context, enterpriseID int64, eventType, entityType string, entityID *int64, reason string) {
	if h.service != nil {
		_ = h.service.RecordRejectedAuditEvent(ctx, enterpriseID, eventType, entityType, entityID, reason)
	}
}

func bind(c *gin.Context, value any) bool {
	if err := c.ShouldBindJSON(value); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return false
	}
	return true
}
func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}
