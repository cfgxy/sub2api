package enterpriseidentity

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func presetMockRows(presetID, code, name string, isBuiltin, isDefault bool, status, brandName string, showCopyright bool, copyrightName, bgStyle string) *sqlmock.Rows {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows([]string{
		"id", "code", "name", "is_builtin", "is_default", "status",
		"brand_name", "title", "body", "slogan", "show_copyright", "copyright_name", "background_style",
		"logo_asset_id", "logo_dark_asset_id", "compact_icon_asset_id", "empty_illustration_asset_id", "background_asset_id",
		"logo_static_path", "logo_dark_static_path", "compact_icon_static_path", "empty_illustration_static_path", "background_static_path",
		"created_at", "updated_at",
	}).AddRow(
		presetID, code, name, isBuiltin, isDefault, status,
		brandName, "企业工作台", "使用企业管理员或员工账号安全访问组织资源。", "安全、统一的企业访问入口",
		showCopyright, copyrightName, bgStyle,
		"", "", "", "", "",
		"", "", "", "", "",
		now, now,
	)
}

func sizedPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8((x + y) % 255), G: 120, B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestBrandPresetStatusCannotDisableDefault(t *testing.T) {
	svc, mock := newMockService(t)
	presetID := "00000000-0000-0000-0000-000000000599"
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT is_default FROM enterprise_brand_presets WHERE id = \$1 FOR UPDATE`).
		WithArgs(presetID).
		WillReturnRows(sqlmock.NewRows([]string{"is_default"}).AddRow(true))
	mock.ExpectRollback()

	_, err := svc.SetBrandPresetStatus(context.Background(), presetID, BrandPresetStatusDisabled)
	require.Error(t, err)
	require.Contains(t, err.Error(), "default brand preset cannot be disabled")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateEnterpriseWithDisabledPresetRejected(t *testing.T) {
	svc, mock := newMockService(t)
	presetID := "00000000-0000-0000-0000-000000000598"
	anchor := time.Date(2026, 9, 21, 0, 0, 0, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT email, status FROM users WHERE id = \$1 FOR SHARE`).WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"email", "status"}).AddRow("owner@example.com", "active"))
	mock.ExpectQuery(`SELECT subscription\.id, subscription\.weekly_window_start`).WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "weekly_window_start"}).AddRow(int64(5), anchor))
	mock.ExpectQuery(`SELECT id::text, code, name, is_builtin, is_default, status`).WithArgs(presetID).
		WillReturnRows(presetMockRows(presetID, "reseller_default", "代理商预置", true, false, BrandPresetStatusDisabled, "", false, "", "neutral"))
	mock.ExpectRollback()

	_, err := svc.CreateEnterprise(context.Background(), CreateEnterpriseInput{
		Name:                  "Reseller Co",
		Host:                  "reseller.example.com",
		DedicatedUpstreamUser: 99,
		Reason:                "new reseller",
		BrandPresetID:         presetID,
	}, 1)
	require.ErrorIs(t, err, errInvalidPreset)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateEnterpriseWithPresetAndOverrideWritesIndependentSnapshot(t *testing.T) {
	svc, mock := newMockService(t)
	presetID := "00000000-0000-0000-0000-000000000598"
	anchor := time.Date(2026, 9, 21, 0, 0, 0, 0, time.UTC)
	overrideTitle := "代理商门户"
	showCopy := false

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT email, status FROM users WHERE id = \$1 FOR SHARE`).WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"email", "status"}).AddRow("owner@example.com", "active"))
	mock.ExpectQuery(`SELECT subscription\.id, subscription\.weekly_window_start`).WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "weekly_window_start"}).AddRow(int64(5), anchor))
	mock.ExpectQuery(`SELECT id::text, code, name, is_builtin, is_default, status`).WithArgs(presetID).
		WillReturnRows(presetMockRows(presetID, "reseller_default", "代理商预置", true, false, BrandPresetStatusActive, "", false, "", "neutral"))
	mock.ExpectQuery(`INSERT INTO enterprises`).WithArgs("Token1024", int64(99), "token1024.example.com", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "host", "dedicated", "status", "created_at"}).
			AddRow(int64(18), "Token1024", "token1024.example.com", int64(99), "active", anchor))
	mock.ExpectExec(`INSERT INTO enterprise_branding`).WithArgs(
		int64(18), presetID, sqlmock.AnyArg(),
		"Token1024", "代理商门户", "使用企业管理员或员工账号安全访问组织资源。", "安全、统一的企业访问入口",
		false, "", "neutral",
		nil, nil, nil, nil, nil,
		"", "", "", "", "",
		"", "", int64(0),
	).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE users SET concurrency`).WithArgs(int64(99), 1).WillReturnResult(sqlmock.NewResult(99, 1))
	mock.ExpectExec(`INSERT INTO enterprise_audit_events`).WithArgs(int64(18), sqlmock.AnyArg(), "platform_user:1").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`INSERT INTO enterprise_subscriptions`).WithArgs(int64(18), int64(5), anchor, "platform_user:1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(21)))
	mock.ExpectExec(`INSERT INTO enterprise_audit_events`).WithArgs(int64(18), int64(21), sqlmock.AnyArg(), "platform_user:1").WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectCommit()

	item, err := svc.CreateEnterprise(context.Background(), CreateEnterpriseInput{
		Name:                  "Token1024",
		Host:                  "token1024.example.com",
		DedicatedUpstreamUser: 99,
		Reason:                "reseller onboarding",
		BrandPresetID:         presetID,
		BrandOverride: &EnterpriseBrandOverride{
			Title:         &overrideTitle,
			ShowCopyright: &showCopy,
		},
	}, 1)
	require.NoError(t, err)
	require.Equal(t, int64(18), item.ID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUploadBrandAssetLogoAndReuploadSameImageSucceedsWithoutConflict(t *testing.T) {
	svc, mock := newMockService(t)
	payload := sizedPNG(t, 64, 64)
	require.Less(t, len(payload), 2*1024*1024)
	sum := sha256.Sum256(payload)
	digest := hex.EncodeToString(sum[:])

	for i := 0; i < 2; i++ {
		mock.ExpectBegin()
		mock.ExpectExec(`INSERT INTO enterprise_brand_assets`).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "image/png", digest, int64(len(payload)), payload).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec(`INSERT INTO enterprise_branding \(enterprise_id, logo_asset_id, logo_static_path\)`).
			WithArgs(int64(5), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		asset, err := svc.UploadBrandAsset(context.Background(), 5, BrandSlotLogo, digest, payload)
		require.NoError(t, err)
		require.Equal(t, BrandSlotLogo, asset.Slot)
		require.Equal(t, publicBrandAssetBaseURL+"logo?v="+digest[:12], asset.URL)
	}
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUploadBrandAssetStorageFailureDoesNotMutateBranding(t *testing.T) {
	svc, mock := newMockService(t)
	svc.brandStorage = failingBrandStorage{}
	payload := validPNG(t)
	sum := sha256.Sum256(payload)
	digest := hex.EncodeToString(sum[:])

	_, err := svc.UploadBrandAsset(context.Background(), 5, BrandSlotLogo, digest, payload)
	require.ErrorIs(t, err, errBrandStorageFailed)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRestoreBrandDefaultsReadsInitialSnapshotOnly(t *testing.T) {
	svc, mock := newMockService(t)
	snapJSON, err := json.Marshal(BrandSnapshot{
		EnterpriseName:  "初始代理商",
		Title:           "初始标题",
		Body:            "初始简介",
		Slogan:          "初始标语",
		ShowCopyright:   false,
		CopyrightName:   "",
		BackgroundStyle: BrandBackgroundStyleNeutral,
	})
	require.NoError(t, err)

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT COALESCE\(branding\.initial_snapshot, '\{\}'::jsonb\), enterprise\.name`).
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"initial_snapshot", "name"}).AddRow(snapJSON, "初始代理商"))
	mock.ExpectExec(`INSERT INTO enterprise_branding`).
		WithArgs(
			int64(9), "初始代理商", "初始标题", "初始简介", "初始标语",
			false, "", "neutral",
			nil, nil, nil, nil, nil,
			"", "", "", "", "",
			"", "", "", int64(0),
		).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery(`SELECT COALESCE\(NULLIF\(BTRIM\(branding\.enterprise_name\)`).
		WithArgs(int64(9)).
		WillReturnRows(getBrandMockRow("初始代理商", "初始代理商", "初始标题", "初始简介", "初始标语", false, "", "neutral", "", "", "", "", 0))

	brand, err := svc.RestoreBrandDefaults(context.Background(), 9, "all")
	require.NoError(t, err)
	require.Equal(t, "初始代理商", brand.EnterpriseName)
	require.False(t, brand.ShowCopyright)
	require.Equal(t, BrandBackgroundStyleNeutral, brand.BackgroundStyle)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPublicBrandHandlerHostIsolationAndUnboundRejection(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, mock := newMockService(t)
	h := NewHandler(svc, nil, nil, nil)

	// Bound host A returns tenant A brand with Vary: Host.
	mock.ExpectQuery(`SELECT id, name, LOWER\(BTRIM\(portal_host\)\), admin_user_id, status, billing_mode`).
		WithArgs("a.example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "host", "admin_user_id", "status", "billing_mode"}).AddRow(1, "Tenant A", "a.example.com", 10, "active", "subscription"))
	mock.ExpectQuery(`SELECT COALESCE\(NULLIF\(BTRIM\(branding\.enterprise_name\)`).
		WithArgs(int64(1)).
		WillReturnRows(getBrandMockRow("品牌A", "Tenant A", "A工作台", "A简介", "A标语", false, "", "neutral", "", "", "", "", 0))

	recA := httptest.NewRecorder()
	cA, _ := gin.CreateTestContext(recA)
	cA.Request = httptest.NewRequest(http.MethodGet, "/api/v1/enterprise/brand", nil)
	cA.Request.Host = "a.example.com"
	h.getPublicBrand(cA)
	require.Equal(t, http.StatusOK, recA.Code)
	require.Equal(t, "Host", recA.Header().Get("Vary"))
	require.Contains(t, recA.Body.String(), `"enterprise_name":"品牌A"`)
	require.Contains(t, recA.Body.String(), `"show_copyright":false`)

	// Unbound host returns 401 and leaks zero tenant brand.
	mock.ExpectQuery(`SELECT id, name, LOWER\(BTRIM\(portal_host\)\), admin_user_id, status, billing_mode`).
		WithArgs("unbound.example.com").
		WillReturnError(sql.ErrNoRows)

	recUnbound := httptest.NewRecorder()
	cU, _ := gin.CreateTestContext(recUnbound)
	cU.Request = httptest.NewRequest(http.MethodGet, "/api/v1/enterprise/brand", nil)
	cU.Request.Host = "unbound.example.com"
	h.getPublicBrand(cU)
	require.Equal(t, http.StatusUnauthorized, recUnbound.Code)
	require.Equal(t, "Host", recUnbound.Header().Get("Vary"))
	require.NotContains(t, recUnbound.Body.String(), "派诺云")
	require.NotContains(t, recUnbound.Body.String(), "品牌A")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestEmployeeForbiddenFromEnterpriseAdminBrandEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(nil, nil, nil, nil)
	employeeClaims := &Claims{EnterpriseID: 1, PrincipalType: "employee", PrincipalID: 2, Role: "enterprise_employee", SessionID: "s1"}

	for _, tc := range []struct {
		method string
		path   string
		run    func(*gin.Context)
	}{
		{http.MethodPut, "/enterprise/admin/brand", h.putBrand},
		{http.MethodPost, "/enterprise/admin/brand/assets/logo", h.uploadBrandAsset},
		{http.MethodPost, "/enterprise/admin/brand/restore-defaults", h.restoreBrandDefaults},
	} {
		r := gin.New()
		r.Handle(tc.method, tc.path, func(c *gin.Context) {
			c.Set(claimsContextKey, employeeClaims)
			requireEnterpriseAdmin(c)
			if !c.IsAborted() {
				tc.run(c)
			}
		})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusForbidden, rec.Code, tc.path)
	}
}

func TestUploadPlatformBrandAssetRejectsSVGAndLargePayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, _ := newMockService(t)
	h := NewHandler(svc, nil, nil, nil)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("slot", "logo"))
	part, err := writer.CreateFormFile("file", "bad.svg")
	require.NoError(t, err)
	_, err = part.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/enterprise-brand-presets/assets", &body)
	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	h.UploadPlatformBrandAsset(c)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
