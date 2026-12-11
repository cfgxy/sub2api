package enterpriseidentity

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

const (
	BrandSlotLogo              = "logo"
	BrandSlotLogoDark          = "logo_dark"
	BrandSlotCompactIcon       = "compact_icon"
	BrandSlotEmptyIllustration = "empty_illustration"
	BrandSlotBackground        = "background"

	BrandBackgroundStylePainuoyunGradient = "painuoyun_gradient"
	BrandBackgroundStyleNeutral           = "neutral"

	BrandPresetStatusActive   = "active"
	BrandPresetStatusDisabled = "disabled"

	publicBrandAssetBaseURL     = "/api/v1/enterprise/brand/assets/"
	platformBrandAssetBaseURL   = "/api/v1/admin/enterprise-brand-presets/assets/"
	defaultPainuoyunPresetCode  = "painuoyun_default"
	token1024PresetCode         = "token1024_default"
	defaultPainuoyunLogoStatic  = "/brand/painuoyun-logo-light.svg"
	defaultPainuoyunDarkStatic  = "/brand/painuoyun-logo-dark.svg"
	defaultPainuoyunIconStatic  = "/brand/painuoyun-icon.svg"
	defaultPainuoyunEmptyStatic = "/brand/painuoyun-empty-state.svg"
	defaultBrandCopyrightName   = "派诺云"
)

var (
	presetCodePattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	token1024HostPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.token1024\.top$`)
	errInvalidPreset     = infraerrors.BadRequest("INVALID_BRAND_PRESET", "enterprise brand preset is invalid")
)

type BrandAssetSummary struct {
	AssetID     string `json:"asset_id"`
	Slot        string `json:"slot"`
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	SHA256      string `json:"sha256"`
	Size        int64  `json:"size_bytes"`
}

type BrandSnapshot struct {
	EnterpriseName              string `json:"enterprise_name"`
	Title                       string `json:"title"`
	Body                        string `json:"body"`
	Slogan                      string `json:"slogan"`
	ShowCopyright               bool   `json:"show_copyright"`
	CopyrightName               string `json:"copyright_name"`
	BackgroundStyle             string `json:"background_style"`
	BackgroundObjectKey         string `json:"background_object_key,omitempty"`
	LogoAssetID                 string `json:"logo_asset_id,omitempty"`
	LogoDarkAssetID             string `json:"logo_dark_asset_id,omitempty"`
	CompactIconAssetID          string `json:"compact_icon_asset_id,omitempty"`
	EmptyIllustrationAssetID    string `json:"empty_illustration_asset_id,omitempty"`
	BackgroundAssetID           string `json:"background_asset_id,omitempty"`
	LogoStaticPath              string `json:"logo_static_path,omitempty"`
	LogoDarkStaticPath          string `json:"logo_dark_static_path,omitempty"`
	CompactIconStaticPath       string `json:"compact_icon_static_path,omitempty"`
	EmptyIllustrationStaticPath string `json:"empty_illustration_static_path,omitempty"`
	BackgroundStaticPath        string `json:"background_static_path,omitempty"`
}

type BrandPreset struct {
	ID                          string    `json:"id"`
	Code                        string    `json:"code"`
	Name                        string    `json:"name"`
	IsBuiltin                   bool      `json:"is_builtin"`
	IsDefault                   bool      `json:"is_default"`
	Status                      string    `json:"status"`
	BrandName                   string    `json:"brand_name"`
	Title                       string    `json:"title"`
	Body                        string    `json:"body"`
	Slogan                      string    `json:"slogan"`
	ShowCopyright               bool      `json:"show_copyright"`
	CopyrightName               string    `json:"copyright_name"`
	BackgroundStyle             string    `json:"background_style"`
	LogoAssetID                 string    `json:"logo_asset_id,omitempty"`
	LogoDarkAssetID             string    `json:"logo_dark_asset_id,omitempty"`
	CompactIconAssetID          string    `json:"compact_icon_asset_id,omitempty"`
	EmptyIllustrationAssetID    string    `json:"empty_illustration_asset_id,omitempty"`
	BackgroundAssetID           string    `json:"background_asset_id,omitempty"`
	LogoStaticPath              string    `json:"logo_static_path,omitempty"`
	LogoDarkStaticPath          string    `json:"logo_dark_static_path,omitempty"`
	CompactIconStaticPath       string    `json:"compact_icon_static_path,omitempty"`
	EmptyIllustrationStaticPath string    `json:"empty_illustration_static_path,omitempty"`
	BackgroundStaticPath        string    `json:"background_static_path,omitempty"`
	LogoURL                     string    `json:"logo_url"`
	LogoDarkURL                 string    `json:"logo_dark_url"`
	CompactIconURL              string    `json:"compact_icon_url"`
	EmptyIllustrationURL        string    `json:"empty_illustration_url"`
	BackgroundURL               string    `json:"background_url"`
	CreatedAt                   time.Time `json:"created_at"`
	UpdatedAt                   time.Time `json:"updated_at"`
}

type BrandPresetInput struct {
	Code                        string `json:"code"`
	Name                        string `json:"name"`
	IsDefault                   *bool  `json:"is_default"`
	BrandName                   string `json:"brand_name"`
	Title                       string `json:"title"`
	Body                        string `json:"body"`
	Slogan                      string `json:"slogan"`
	ShowCopyright               *bool  `json:"show_copyright"`
	CopyrightName               string `json:"copyright_name"`
	BackgroundStyle             string `json:"background_style"`
	LogoAssetID                 string `json:"logo_asset_id"`
	LogoDarkAssetID             string `json:"logo_dark_asset_id"`
	CompactIconAssetID          string `json:"compact_icon_asset_id"`
	EmptyIllustrationAssetID    string `json:"empty_illustration_asset_id"`
	BackgroundAssetID           string `json:"background_asset_id"`
	LogoStaticPath              string `json:"logo_static_path"`
	LogoDarkStaticPath          string `json:"logo_dark_static_path"`
	CompactIconStaticPath       string `json:"compact_icon_static_path"`
	EmptyIllustrationStaticPath string `json:"empty_illustration_static_path"`
	BackgroundStaticPath        string `json:"background_static_path"`
}

type EnterpriseBrandOverride struct {
	BrandName                   *string `json:"brand_name"`
	Title                       *string `json:"title"`
	Body                        *string `json:"body"`
	Slogan                      *string `json:"slogan"`
	ShowCopyright               *bool   `json:"show_copyright"`
	CopyrightName               *string `json:"copyright_name"`
	BackgroundStyle             *string `json:"background_style"`
	LogoAssetID                 *string `json:"logo_asset_id"`
	LogoDarkAssetID             *string `json:"logo_dark_asset_id"`
	CompactIconAssetID          *string `json:"compact_icon_asset_id"`
	EmptyIllustrationAssetID    *string `json:"empty_illustration_asset_id"`
	BackgroundAssetID           *string `json:"background_asset_id"`
	LogoStaticPath              *string `json:"logo_static_path"`
	LogoDarkStaticPath          *string `json:"logo_dark_static_path"`
	CompactIconStaticPath       *string `json:"compact_icon_static_path"`
	EmptyIllustrationStaticPath *string `json:"empty_illustration_static_path"`
	BackgroundStaticPath        *string `json:"background_static_path"`
}

type BrandUpdateInput struct {
	EnterpriseName  string  `json:"enterprise_name"`
	Title           string  `json:"title"`
	Body            string  `json:"body"`
	Slogan          string  `json:"slogan"`
	ShowCopyright   *bool   `json:"show_copyright"`
	CopyrightName   *string `json:"copyright_name"`
	BackgroundStyle *string `json:"background_style"`
	LoginLayout     *string `json:"login_layout"`
	BackgroundURL   string  `json:"background_url"`
	LogoURL         *string `json:"logo_url"`
	LogoDarkURL     *string `json:"logo_dark_url"`
	CompactIconURL  *string `json:"compact_icon_url"`
	EmptyIllusURL   *string `json:"empty_illustration_url"`
}

func isValidBrandSlot(slot string) bool {
	switch slot {
	case BrandSlotLogo, BrandSlotLogoDark, BrandSlotCompactIcon, BrandSlotEmptyIllustration, BrandSlotBackground:
		return true
	default:
		return false
	}
}

func brandSlotColumns(slot string) (assetCol, staticCol string, ok bool) {
	switch slot {
	case BrandSlotLogo:
		return "logo_asset_id", "logo_static_path", true
	case BrandSlotLogoDark:
		return "logo_dark_asset_id", "logo_dark_static_path", true
	case BrandSlotCompactIcon:
		return "compact_icon_asset_id", "compact_icon_static_path", true
	case BrandSlotEmptyIllustration:
		return "empty_illustration_asset_id", "empty_illustration_static_path", true
	case BrandSlotBackground:
		return "background_asset_id", "background_static_path", true
	default:
		return "", "", false
	}
}

func validateBrandCopyField(value string, maxRunes int) error {
	if utf8.RuneCountInString(value) > maxRunes {
		return errInvalidBrand
	}
	lower := strings.ToLower(value)
	if strings.ContainsAny(value, "<>") || strings.Contains(lower, "script") || strings.Contains(lower, "svg") {
		return errInvalidBrand
	}
	return nil
}

func validateBrandBackgroundStyle(style string) (string, error) {
	style = strings.TrimSpace(style)
	switch style {
	case "", BrandBackgroundStyleNeutral, BrandBackgroundStylePainuoyunGradient:
		return style, nil
	default:
		return "", errInvalidBrand
	}
}

func validateBrandStaticPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" || path == defaultBrandBackgroundURL {
		return path, nil
	}
	if strings.HasPrefix(path, "/brand/") && !strings.Contains(path, "..") && !strings.ContainsAny(path, " \t\r\n<>\"'") {
		return path, nil
	}
	return "", errInvalidBrand
}

func normalizeOptionalUUID(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return "", errInvalidBrand
	}
	return parsed.String(), nil
}

func nullableUUIDParam(id string) any {
	if strings.TrimSpace(id) == "" {
		return nil
	}
	return id
}

func resolvePresetSlotURL(assetID, staticPath, fallback string) string {
	if strings.TrimSpace(assetID) != "" {
		return platformBrandAssetBaseURL + strings.TrimSpace(assetID)
	}
	if strings.TrimSpace(staticPath) != "" {
		return strings.TrimSpace(staticPath)
	}
	return fallback
}

func resolveEnterpriseSlotURL(slot, assetID, sha256Hex, staticPath string) string {
	if strings.TrimSpace(assetID) != "" {
		if slot == BrandSlotBackground {
			return publicBrandBackgroundURL
		}
		if len(sha256Hex) >= 12 {
			return publicBrandAssetBaseURL + slot + "?v=" + sha256Hex[:12]
		}
		return publicBrandAssetBaseURL + slot
	}
	return strings.TrimSpace(staticPath)
}

func populatePresetURLs(preset *BrandPreset) {
	if preset == nil {
		return
	}
	preset.LogoURL = resolvePresetSlotURL(preset.LogoAssetID, preset.LogoStaticPath, "")
	preset.LogoDarkURL = resolvePresetSlotURL(preset.LogoDarkAssetID, preset.LogoDarkStaticPath, "")
	preset.CompactIconURL = resolvePresetSlotURL(preset.CompactIconAssetID, preset.CompactIconStaticPath, "")
	preset.EmptyIllustrationURL = resolvePresetSlotURL(preset.EmptyIllustrationAssetID, preset.EmptyIllustrationStaticPath, "")
	preset.BackgroundURL = resolvePresetSlotURL(preset.BackgroundAssetID, preset.BackgroundStaticPath, defaultBrandBackgroundURL)
}

func (s *Service) verifyBrandAssetsExist(ctx context.Context, q queryRower, assetIDs ...string) error {
	for _, raw := range assetIDs {
		if raw == "" {
			continue
		}
		var exists bool
		if err := q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM enterprise_brand_assets WHERE id = $1)`, raw).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return errInvalidBrand
		}
	}
	return nil
}

func (s *Service) storeImmutableBrandAsset(ctx context.Context, keyPrefix, expectedSHA256 string, data []byte) (uuid.UUID, string, string, string, int64, error) {
	contentType, actualSHA256, extension, err := inspectBrandImage(data)
	if err != nil {
		return uuid.Nil, "", "", "", 0, errInvalidBrand
	}
	if trimmed := strings.TrimSpace(expectedSHA256); trimmed != "" && !strings.EqualFold(trimmed, actualSHA256) {
		return uuid.Nil, "", "", "", 0, errInvalidBrand
	}
	assetID := uuid.New()
	assetKey := fmt.Sprintf("%s-%s-%s%s", keyPrefix, actualSHA256, assetID, extension)
	storage, enabled := s.resolveBrandStorage()
	if enabled {
		if _, err := storage.Save(ctx, assetKey, contentType, data); err != nil {
			return uuid.Nil, "", "", "", 0, errBrandStorageFailed
		}
		return assetID, assetKey, "s3", contentType, int64(len(data)), nil
	}
	return assetID, assetKey, "postgres", contentType, int64(len(data)), nil
}

func insertImmutableBrandAssetRow(ctx context.Context, exec interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, assetID uuid.UUID, assetKey, backend, contentType, sha256Hex string, sizeBytes int64, data []byte) error {
	if backend == "s3" {
		_, err := exec.ExecContext(ctx, `
			INSERT INTO enterprise_brand_assets (id, asset_key, storage_backend, storage_key, content_type, sha256, size_bytes)
			VALUES ($1, $2, 's3', $3, $4, $5, $6)
		`, assetID, assetKey, assetKey, contentType, sha256Hex, sizeBytes)
		return err
	}
	_, err := exec.ExecContext(ctx, `
		INSERT INTO enterprise_brand_assets (id, asset_key, storage_backend, storage_key, content_type, sha256, size_bytes, data)
		VALUES ($1, $2, 'postgres', '', $3, $4, $5, $6)
	`, assetID, assetKey, contentType, sha256Hex, sizeBytes, data)
	return err
}

func (s *Service) UploadPlatformBrandAsset(ctx context.Context, slot, expectedSHA256 string, data []byte) (*BrandAssetSummary, error) {
	if !isValidBrandSlot(slot) {
		return nil, errInvalidBrand
	}
	contentType, actualSHA256, extension, err := inspectBrandImage(data)
	if err != nil {
		return nil, errInvalidBrand
	}
	if trimmed := strings.TrimSpace(expectedSHA256); trimmed != "" && !strings.EqualFold(trimmed, actualSHA256) {
		return nil, errInvalidBrand
	}
	assetID := uuid.New()
	assetKey := fmt.Sprintf("brand-presets/%s-%s-%s%s", slot, actualSHA256, assetID, extension)
	backend := "postgres"
	storage, enabled := s.resolveBrandStorage()
	if enabled {
		if _, err := storage.Save(ctx, assetKey, contentType, data); err != nil {
			return nil, errBrandStorageFailed
		}
		backend = "s3"
	}
	if err := insertImmutableBrandAssetRow(ctx, s.db, assetID, assetKey, backend, contentType, actualSHA256, int64(len(data)), data); err != nil {
		return nil, err
	}
	return &BrandAssetSummary{
		AssetID:     assetID.String(),
		Slot:        slot,
		URL:         platformBrandAssetBaseURL + assetID.String(),
		ContentType: contentType,
		SHA256:      actualSHA256,
		Size:        int64(len(data)),
	}, nil
}

func (s *Service) ReadBrandAssetByID(ctx context.Context, assetID string) ([]byte, string, error) {
	if _, err := uuid.Parse(strings.TrimSpace(assetID)); err != nil {
		return nil, "", errNotFound
	}
	var backend, storageKey, expectedContentType, expectedSHA256 string
	var expectedSize int64
	var data []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT storage_backend, storage_key, data, content_type, sha256, size_bytes
		FROM enterprise_brand_assets
		WHERE id = $1
	`, strings.TrimSpace(assetID)).Scan(&backend, &storageKey, &data, &expectedContentType, &expectedSHA256, &expectedSize)
	if err != nil {
		return nil, "", errNotFound
	}
	return s.verifyAndLoadBrandAssetBytes(ctx, backend, storageKey, data, expectedContentType, expectedSHA256, expectedSize)
}

func (s *Service) verifyAndLoadBrandAssetBytes(ctx context.Context, backend, storageKey string, dbData []byte, expectedContentType, expectedSHA256 string, expectedSize int64) ([]byte, string, error) {
	if backend == "postgres" {
		contentType, actualSHA256, _, err := inspectBrandImage(dbData)
		if err != nil || contentType != expectedContentType || actualSHA256 != expectedSHA256 || int64(len(dbData)) != expectedSize {
			return nil, "", errNotFound
		}
		return dbData, contentType, nil
	}
	if backend != "s3" || storageKey == "" {
		return nil, "", errNotFound
	}
	storage, ok := s.resolveBrandStorage()
	if !ok {
		return nil, "", errNotFound
	}
	data, storedContentType, err := storage.Load(ctx, storageKey)
	if err != nil {
		return nil, "", errNotFound
	}
	contentType, actualSHA256, _, err := inspectBrandImage(data)
	if err != nil || storedContentType != expectedContentType || contentType != expectedContentType || actualSHA256 != expectedSHA256 || int64(len(data)) != expectedSize {
		return nil, "", errNotFound
	}
	return data, contentType, nil
}

func (s *Service) ListBrandPresets(ctx context.Context, includeDisabled bool) ([]BrandPreset, error) {
	query := `
		SELECT id::text, code, name, is_builtin, is_default, status,
		       brand_name, title, body, slogan, show_copyright, copyright_name, background_style,
		       COALESCE(logo_asset_id::text, ''), COALESCE(logo_dark_asset_id::text, ''),
		       COALESCE(compact_icon_asset_id::text, ''), COALESCE(empty_illustration_asset_id::text, ''),
		       COALESCE(background_asset_id::text, ''),
		       logo_static_path, logo_dark_static_path, compact_icon_static_path,
		       empty_illustration_static_path, background_static_path,
		       created_at, updated_at
		FROM enterprise_brand_presets
	`
	if !includeDisabled {
		query += ` WHERE status = 'active'`
	}
	query += ` ORDER BY is_default DESC, is_builtin DESC, created_at ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]BrandPreset, 0)
	for rows.Next() {
		item, err := scanBrandPreset(rows)
		if err != nil {
			return nil, err
		}
		populatePresetURLs(&item)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) GetBrandPreset(ctx context.Context, presetID string) (*BrandPreset, error) {
	if _, err := uuid.Parse(strings.TrimSpace(presetID)); err != nil {
		return nil, errNotFound
	}
	row := s.db.QueryRowContext(ctx, `
		SELECT id::text, code, name, is_builtin, is_default, status,
		       brand_name, title, body, slogan, show_copyright, copyright_name, background_style,
		       COALESCE(logo_asset_id::text, ''), COALESCE(logo_dark_asset_id::text, ''),
		       COALESCE(compact_icon_asset_id::text, ''), COALESCE(empty_illustration_asset_id::text, ''),
		       COALESCE(background_asset_id::text, ''),
		       logo_static_path, logo_dark_static_path, compact_icon_static_path,
		       empty_illustration_static_path, background_static_path,
		       created_at, updated_at
		FROM enterprise_brand_presets
		WHERE id = $1
	`, strings.TrimSpace(presetID))
	item, err := scanBrandPreset(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errNotFound
		}
		return nil, err
	}
	populatePresetURLs(&item)
	return &item, nil
}

type brandPresetScanner interface {
	Scan(dest ...any) error
}

func scanBrandPreset(scanner brandPresetScanner) (BrandPreset, error) {
	var item BrandPreset
	err := scanner.Scan(
		&item.ID, &item.Code, &item.Name, &item.IsBuiltin, &item.IsDefault, &item.Status,
		&item.BrandName, &item.Title, &item.Body, &item.Slogan, &item.ShowCopyright, &item.CopyrightName, &item.BackgroundStyle,
		&item.LogoAssetID, &item.LogoDarkAssetID, &item.CompactIconAssetID, &item.EmptyIllustrationAssetID, &item.BackgroundAssetID,
		&item.LogoStaticPath, &item.LogoDarkStaticPath, &item.CompactIconStaticPath, &item.EmptyIllustrationStaticPath, &item.BackgroundStaticPath,
		&item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

func normalizePresetInput(input BrandPresetInput, requireCode bool) (BrandPresetInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		return input, errInvalidPreset
	}
	input.Code = strings.ToLower(strings.TrimSpace(input.Code))
	if input.Code == "" && !requireCode {
		input.Code = "preset_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	}
	if input.Code == "" || !presetCodePattern.MatchString(input.Code) {
		return input, errInvalidPreset
	}
	input.BrandName = strings.TrimSpace(input.BrandName)
	input.Title = strings.TrimSpace(input.Title)
	input.Body = strings.TrimSpace(input.Body)
	input.Slogan = strings.TrimSpace(input.Slogan)
	input.CopyrightName = strings.TrimSpace(input.CopyrightName)
	for _, check := range []struct {
		v string
		n int
	}{
		{input.Name, 100},
		{input.BrandName, 255},
		{input.Title, 40},
		{input.Body, 120},
		{input.Slogan, 60},
		{input.CopyrightName, 255},
	} {
		if err := validateBrandCopyField(check.v, check.n); err != nil {
			return input, errInvalidPreset
		}
	}
	var err error
	if input.BackgroundStyle, err = validateBrandBackgroundStyle(input.BackgroundStyle); err != nil {
		return input, errInvalidPreset
	}
	if input.BackgroundStyle == "" {
		input.BackgroundStyle = BrandBackgroundStyleNeutral
	}
	if input.LogoAssetID, err = normalizeOptionalUUID(input.LogoAssetID); err != nil {
		return input, errInvalidPreset
	}
	if input.LogoDarkAssetID, err = normalizeOptionalUUID(input.LogoDarkAssetID); err != nil {
		return input, errInvalidPreset
	}
	if input.CompactIconAssetID, err = normalizeOptionalUUID(input.CompactIconAssetID); err != nil {
		return input, errInvalidPreset
	}
	if input.EmptyIllustrationAssetID, err = normalizeOptionalUUID(input.EmptyIllustrationAssetID); err != nil {
		return input, errInvalidPreset
	}
	if input.BackgroundAssetID, err = normalizeOptionalUUID(input.BackgroundAssetID); err != nil {
		return input, errInvalidPreset
	}
	if input.LogoStaticPath, err = validateBrandStaticPath(input.LogoStaticPath); err != nil {
		return input, errInvalidPreset
	}
	if input.LogoDarkStaticPath, err = validateBrandStaticPath(input.LogoDarkStaticPath); err != nil {
		return input, errInvalidPreset
	}
	if input.CompactIconStaticPath, err = validateBrandStaticPath(input.CompactIconStaticPath); err != nil {
		return input, errInvalidPreset
	}
	if input.EmptyIllustrationStaticPath, err = validateBrandStaticPath(input.EmptyIllustrationStaticPath); err != nil {
		return input, errInvalidPreset
	}
	if input.BackgroundStaticPath, err = validateBrandStaticPath(input.BackgroundStaticPath); err != nil {
		return input, errInvalidPreset
	}
	return input, nil
}

func (s *Service) CreateBrandPreset(ctx context.Context, raw BrandPresetInput) (*BrandPreset, error) {
	input, err := normalizePresetInput(raw, false)
	if err != nil {
		return nil, err
	}
	showCopyright := true
	if input.ShowCopyright != nil {
		showCopyright = *input.ShowCopyright
	}
	isDefault := false
	if input.IsDefault != nil {
		isDefault = *input.IsDefault
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.verifyBrandAssetsExist(ctx, tx, input.LogoAssetID, input.LogoDarkAssetID, input.CompactIconAssetID, input.EmptyIllustrationAssetID, input.BackgroundAssetID); err != nil {
		return nil, err
	}
	if isDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE enterprise_brand_presets SET is_default = FALSE WHERE is_default = TRUE`); err != nil {
			return nil, err
		}
	}
	id := uuid.New()
	row := tx.QueryRowContext(ctx, `
		INSERT INTO enterprise_brand_presets (
			id, code, name, is_builtin, is_default, status,
			brand_name, title, body, slogan, show_copyright, copyright_name, background_style,
			logo_asset_id, logo_dark_asset_id, compact_icon_asset_id, empty_illustration_asset_id, background_asset_id,
			logo_static_path, logo_dark_static_path, compact_icon_static_path, empty_illustration_static_path, background_static_path
		) VALUES ($1, $2, $3, FALSE, $4, 'active', $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		RETURNING id::text, code, name, is_builtin, is_default, status,
		          brand_name, title, body, slogan, show_copyright, copyright_name, background_style,
		          COALESCE(logo_asset_id::text, ''), COALESCE(logo_dark_asset_id::text, ''),
		          COALESCE(compact_icon_asset_id::text, ''), COALESCE(empty_illustration_asset_id::text, ''),
		          COALESCE(background_asset_id::text, ''),
		          logo_static_path, logo_dark_static_path, compact_icon_static_path,
		          empty_illustration_static_path, background_static_path,
		          created_at, updated_at
	`, id, input.Code, input.Name, isDefault,
		input.BrandName, input.Title, input.Body, input.Slogan, showCopyright, input.CopyrightName, input.BackgroundStyle,
		nullableUUIDParam(input.LogoAssetID), nullableUUIDParam(input.LogoDarkAssetID), nullableUUIDParam(input.CompactIconAssetID), nullableUUIDParam(input.EmptyIllustrationAssetID), nullableUUIDParam(input.BackgroundAssetID),
		input.LogoStaticPath, input.LogoDarkStaticPath, input.CompactIconStaticPath, input.EmptyIllustrationStaticPath, input.BackgroundStaticPath)
	item, err := scanBrandPreset(row)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, errConflict
		}
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	populatePresetURLs(&item)
	return &item, nil
}

func (s *Service) UpdateBrandPreset(ctx context.Context, presetID string, raw BrandPresetInput) (*BrandPreset, error) {
	if _, err := uuid.Parse(strings.TrimSpace(presetID)); err != nil {
		return nil, errNotFound
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	existingRow := tx.QueryRowContext(ctx, `
		SELECT id::text, code, name, is_builtin, is_default, status,
		       brand_name, title, body, slogan, show_copyright, copyright_name, background_style,
		       COALESCE(logo_asset_id::text, ''), COALESCE(logo_dark_asset_id::text, ''),
		       COALESCE(compact_icon_asset_id::text, ''), COALESCE(empty_illustration_asset_id::text, ''),
		       COALESCE(background_asset_id::text, ''),
		       logo_static_path, logo_dark_static_path, compact_icon_static_path,
		       empty_illustration_static_path, background_static_path,
		       created_at, updated_at
		FROM enterprise_brand_presets
		WHERE id = $1
		FOR UPDATE
	`, strings.TrimSpace(presetID))
	existing, err := scanBrandPreset(existingRow)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errNotFound
		}
		return nil, err
	}
	if raw.Code == "" {
		raw.Code = existing.Code
	}
	input, err := normalizePresetInput(raw, true)
	if err != nil {
		return nil, err
	}
	if err := s.verifyBrandAssetsExist(ctx, tx, input.LogoAssetID, input.LogoDarkAssetID, input.CompactIconAssetID, input.EmptyIllustrationAssetID, input.BackgroundAssetID); err != nil {
		return nil, err
	}
	showCopyright := existing.ShowCopyright
	if input.ShowCopyright != nil {
		showCopyright = *input.ShowCopyright
	}
	isDefault := existing.IsDefault
	if input.IsDefault != nil {
		if existing.IsDefault && !*input.IsDefault {
			return nil, errInvalidPreset
		}
		if *input.IsDefault && (existing.Status != BrandPresetStatusActive || existing.Code == token1024PresetCode) {
			return nil, errInvalidPreset
		}
		isDefault = *input.IsDefault
	}
	if isDefault && !existing.IsDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE enterprise_brand_presets SET is_default = FALSE WHERE is_default = TRUE AND id <> $1`, existing.ID); err != nil {
			return nil, err
		}
	}
	// Editing a preset updates only the preset catalog row. Existing enterprises keep their own snapshot.
	updatedRow := tx.QueryRowContext(ctx, `
		UPDATE enterprise_brand_presets
		SET name = $2, is_default = $3,
		    brand_name = $4, title = $5, body = $6, slogan = $7,
		    show_copyright = $8, copyright_name = $9, background_style = $10,
		    logo_asset_id = $11, logo_dark_asset_id = $12, compact_icon_asset_id = $13,
		    empty_illustration_asset_id = $14, background_asset_id = $15,
		    logo_static_path = $16, logo_dark_static_path = $17, compact_icon_static_path = $18,
		    empty_illustration_static_path = $19, background_static_path = $20,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id::text, code, name, is_builtin, is_default, status,
		          brand_name, title, body, slogan, show_copyright, copyright_name, background_style,
		          COALESCE(logo_asset_id::text, ''), COALESCE(logo_dark_asset_id::text, ''),
		          COALESCE(compact_icon_asset_id::text, ''), COALESCE(empty_illustration_asset_id::text, ''),
		          COALESCE(background_asset_id::text, ''),
		          logo_static_path, logo_dark_static_path, compact_icon_static_path,
		          empty_illustration_static_path, background_static_path,
		          created_at, updated_at
	`, existing.ID, input.Name, isDefault,
		input.BrandName, input.Title, input.Body, input.Slogan,
		showCopyright, input.CopyrightName, input.BackgroundStyle,
		nullableUUIDParam(input.LogoAssetID), nullableUUIDParam(input.LogoDarkAssetID), nullableUUIDParam(input.CompactIconAssetID),
		nullableUUIDParam(input.EmptyIllustrationAssetID), nullableUUIDParam(input.BackgroundAssetID),
		input.LogoStaticPath, input.LogoDarkStaticPath, input.CompactIconStaticPath,
		input.EmptyIllustrationStaticPath, input.BackgroundStaticPath)
	item, err := scanBrandPreset(updatedRow)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	populatePresetURLs(&item)
	return &item, nil
}

func (s *Service) SetBrandPresetStatus(ctx context.Context, presetID, status string) (*BrandPreset, error) {
	if _, err := uuid.Parse(strings.TrimSpace(presetID)); err != nil {
		return nil, errNotFound
	}
	if status != BrandPresetStatusActive && status != BrandPresetStatusDisabled {
		return nil, errInvalidPreset
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var isDefault bool
	if err := tx.QueryRowContext(ctx, `SELECT is_default FROM enterprise_brand_presets WHERE id = $1 FOR UPDATE`, strings.TrimSpace(presetID)).Scan(&isDefault); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errNotFound
		}
		return nil, err
	}
	if isDefault && status == BrandPresetStatusDisabled {
		return nil, infraerrors.BadRequest("DEFAULT_BRAND_PRESET_REQUIRED", "default brand preset cannot be disabled")
	}
	row := tx.QueryRowContext(ctx, `
		UPDATE enterprise_brand_presets
		SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id::text, code, name, is_builtin, is_default, status,
		          brand_name, title, body, slogan, show_copyright, copyright_name, background_style,
		          COALESCE(logo_asset_id::text, ''), COALESCE(logo_dark_asset_id::text, ''),
		          COALESCE(compact_icon_asset_id::text, ''), COALESCE(empty_illustration_asset_id::text, ''),
		          COALESCE(background_asset_id::text, ''),
		          logo_static_path, logo_dark_static_path, compact_icon_static_path,
		          empty_illustration_static_path, background_static_path,
		          created_at, updated_at
	`, strings.TrimSpace(presetID), status)
	item, err := scanBrandPreset(row)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	populatePresetURLs(&item)
	return &item, nil
}

func automaticBrandPresetCode(host string) string {
	if host != "www.token1024.top" && host != "api.token1024.top" && token1024HostPattern.MatchString(host) {
		return token1024PresetCode
	}
	return ""
}

func (s *Service) resolvePresetForCreateEnterprise(ctx context.Context, tx *sql.Tx, host, presetID string) (*BrandPreset, error) {
	presetID = strings.TrimSpace(presetID)
	presetCode := automaticBrandPresetCode(host)
	const query = `
		SELECT id::text, code, name, is_builtin, is_default, status,
		       brand_name, title, body, slogan, show_copyright, copyright_name, background_style,
		       COALESCE(logo_asset_id::text, ''), COALESCE(logo_dark_asset_id::text, ''),
		       COALESCE(compact_icon_asset_id::text, ''), COALESCE(empty_illustration_asset_id::text, ''),
		       COALESCE(background_asset_id::text, ''),
		       logo_static_path, logo_dark_static_path, compact_icon_static_path,
		       empty_illustration_static_path, background_static_path,
		       created_at, updated_at
		FROM enterprise_brand_presets`
	var row *sql.Row
	switch {
	case presetID != "":
		if _, err := uuid.Parse(presetID); err != nil {
			return nil, errInvalidPreset
		}
		row = tx.QueryRowContext(ctx, query+` WHERE id = $1`, presetID)
	case presetCode != "":
		row = tx.QueryRowContext(ctx, query+` WHERE code = $1`, presetCode)
	default:
		row = tx.QueryRowContext(ctx, query+` WHERE is_default = TRUE AND status = 'active' LIMIT 1`)
	}
	preset, err := scanBrandPreset(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if presetID != "" || presetCode != "" {
				return nil, errInvalidPreset
			}
			// Fallback default if preset table was not seeded in a synthetic test.
			return &BrandPreset{
				BrandName:                   defaultBrandCopyrightName,
				Title:                       defaultBrandTitle,
				Body:                        defaultBrandBody,
				Slogan:                      defaultBrandSlogan,
				ShowCopyright:               true,
				CopyrightName:               defaultBrandCopyrightName,
				BackgroundStyle:             BrandBackgroundStylePainuoyunGradient,
				LogoStaticPath:              defaultPainuoyunLogoStatic,
				LogoDarkStaticPath:          defaultPainuoyunDarkStatic,
				CompactIconStaticPath:       defaultPainuoyunIconStatic,
				EmptyIllustrationStaticPath: defaultPainuoyunEmptyStatic,
			}, nil
		}
		return nil, err
	}
	if preset.Status != BrandPresetStatusActive || (preset.Code == token1024PresetCode && presetCode != token1024PresetCode) {
		return nil, errInvalidPreset
	}
	return &preset, nil
}

func buildInitialEnterpriseSnapshot(enterpriseName string, preset *BrandPreset, override *EnterpriseBrandOverride) (BrandSnapshot, string, error) {
	snap := BrandSnapshot{
		EnterpriseName:              strings.TrimSpace(preset.BrandName),
		Title:                       preset.Title,
		Body:                        preset.Body,
		Slogan:                      preset.Slogan,
		ShowCopyright:               preset.ShowCopyright,
		CopyrightName:               preset.CopyrightName,
		BackgroundStyle:             preset.BackgroundStyle,
		LogoAssetID:                 preset.LogoAssetID,
		LogoDarkAssetID:             preset.LogoDarkAssetID,
		CompactIconAssetID:          preset.CompactIconAssetID,
		EmptyIllustrationAssetID:    preset.EmptyIllustrationAssetID,
		BackgroundAssetID:           preset.BackgroundAssetID,
		LogoStaticPath:              preset.LogoStaticPath,
		LogoDarkStaticPath:          preset.LogoDarkStaticPath,
		CompactIconStaticPath:       preset.CompactIconStaticPath,
		EmptyIllustrationStaticPath: preset.EmptyIllustrationStaticPath,
		BackgroundStaticPath:        preset.BackgroundStaticPath,
	}
	if snap.EnterpriseName == "" {
		snap.EnterpriseName = enterpriseName
	}
	if override != nil {
		if override.BrandName != nil {
			snap.EnterpriseName = strings.TrimSpace(*override.BrandName)
		}
		if override.Title != nil {
			snap.Title = strings.TrimSpace(*override.Title)
		}
		if override.Body != nil {
			snap.Body = strings.TrimSpace(*override.Body)
		}
		if override.Slogan != nil {
			snap.Slogan = strings.TrimSpace(*override.Slogan)
		}
		if override.ShowCopyright != nil {
			snap.ShowCopyright = *override.ShowCopyright
		}
		if override.CopyrightName != nil {
			snap.CopyrightName = strings.TrimSpace(*override.CopyrightName)
		}
		if override.BackgroundStyle != nil {
			style, err := validateBrandBackgroundStyle(*override.BackgroundStyle)
			if err != nil {
				return snap, "", err
			}
			if style != "" {
				snap.BackgroundStyle = style
			}
		}
		if err := applySlotOverride(override.LogoAssetID, override.LogoStaticPath, &snap.LogoAssetID, &snap.LogoStaticPath); err != nil {
			return snap, "", err
		}
		if err := applySlotOverride(override.LogoDarkAssetID, override.LogoDarkStaticPath, &snap.LogoDarkAssetID, &snap.LogoDarkStaticPath); err != nil {
			return snap, "", err
		}
		if err := applySlotOverride(override.CompactIconAssetID, override.CompactIconStaticPath, &snap.CompactIconAssetID, &snap.CompactIconStaticPath); err != nil {
			return snap, "", err
		}
		if err := applySlotOverride(override.EmptyIllustrationAssetID, override.EmptyIllustrationStaticPath, &snap.EmptyIllustrationAssetID, &snap.EmptyIllustrationStaticPath); err != nil {
			return snap, "", err
		}
		if err := applySlotOverride(override.BackgroundAssetID, override.BackgroundStaticPath, &snap.BackgroundAssetID, &snap.BackgroundStaticPath); err != nil {
			return snap, "", err
		}
	}
	if snap.EnterpriseName == "" {
		snap.EnterpriseName = enterpriseName
	}
	if snap.BackgroundStyle == "" {
		snap.BackgroundStyle = BrandBackgroundStyleNeutral
	}
	if err := validateBrandCopyField(snap.EnterpriseName, 255); err != nil {
		return snap, "", err
	}
	if err := validateBrandCopyField(snap.Title, 40); err != nil {
		return snap, "", err
	}
	if err := validateBrandCopyField(snap.Body, 120); err != nil {
		return snap, "", err
	}
	if err := validateBrandCopyField(snap.Slogan, 60); err != nil {
		return snap, "", err
	}
	if err := validateBrandCopyField(snap.CopyrightName, 255); err != nil {
		return snap, "", err
	}
	return snap, preset.ID, nil
}

func applySlotOverride(assetOverride, staticOverride *string, targetAsset, targetStatic *string) error {
	if assetOverride != nil {
		normalized, err := normalizeOptionalUUID(*assetOverride)
		if err != nil {
			return err
		}
		*targetAsset = normalized
		if normalized != "" {
			*targetStatic = ""
		}
	}
	if staticOverride != nil {
		normalized, err := validateBrandStaticPath(*staticOverride)
		if err != nil {
			return err
		}
		*targetStatic = normalized
		if normalized != "" {
			*targetAsset = ""
		}
	}
	return nil
}

func (s *Service) initializeEnterpriseBrandingTx(ctx context.Context, tx *sql.Tx, enterpriseID int64, enterpriseName string, preset *BrandPreset, override *EnterpriseBrandOverride) error {
	snap, sourcePresetID, err := buildInitialEnterpriseSnapshot(enterpriseName, preset, override)
	if err != nil {
		return err
	}
	if err := s.verifyBrandAssetsExist(ctx, tx, snap.LogoAssetID, snap.LogoDarkAssetID, snap.CompactIconAssetID, snap.EmptyIllustrationAssetID, snap.BackgroundAssetID); err != nil {
		return err
	}
	var bgContentType, bgSHA256 string
	var bgSize int64
	if snap.BackgroundAssetID != "" {
		_ = tx.QueryRowContext(ctx, `SELECT content_type, sha256, size_bytes FROM enterprise_brand_assets WHERE id = $1`, snap.BackgroundAssetID).
			Scan(&bgContentType, &bgSHA256, &bgSize)
	}
	snapJSON, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO enterprise_branding (
			enterprise_id, source_preset_id, initial_snapshot,
			enterprise_name, title, body, slogan,
			show_copyright, copyright_name, background_style,
			logo_asset_id, logo_dark_asset_id, compact_icon_asset_id, empty_illustration_asset_id, background_asset_id,
			logo_static_path, logo_dark_static_path, compact_icon_static_path, empty_illustration_static_path, background_static_path,
			background_content_type, background_sha256, background_size_bytes, login_layout
		) VALUES (
			$1, $2, $3::jsonb,
			$4, $5, $6, $7,
			$8, $9, $10,
			$11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20,
			$21, $22, $23, 'split'
		)
	`, enterpriseID, nullableUUIDParam(sourcePresetID), string(snapJSON),
		snap.EnterpriseName, snap.Title, snap.Body, snap.Slogan,
		snap.ShowCopyright, snap.CopyrightName, snap.BackgroundStyle,
		nullableUUIDParam(snap.LogoAssetID), nullableUUIDParam(snap.LogoDarkAssetID), nullableUUIDParam(snap.CompactIconAssetID), nullableUUIDParam(snap.EmptyIllustrationAssetID), nullableUUIDParam(snap.BackgroundAssetID),
		snap.LogoStaticPath, snap.LogoDarkStaticPath, snap.CompactIconStaticPath, snap.EmptyIllustrationStaticPath, snap.BackgroundStaticPath,
		bgContentType, bgSHA256, bgSize)
	return err
}

func (s *Service) UploadBrandAsset(ctx context.Context, enterpriseID int64, slot, expectedSHA256 string, data []byte) (*BrandAssetSummary, error) {
	assetCol, staticCol, ok := brandSlotColumns(slot)
	if !ok {
		return nil, errInvalidBrand
	}
	contentType, actualSHA256, extension, err := inspectBrandImage(data)
	if err != nil {
		return nil, errInvalidBrand
	}
	if trimmed := strings.TrimSpace(expectedSHA256); trimmed != "" && !strings.EqualFold(trimmed, actualSHA256) {
		return nil, errInvalidBrand
	}
	assetID := uuid.New()
	assetKey := fmt.Sprintf("enterprises/%d/branding/%s-%s-%s%s", enterpriseID, slot, actualSHA256, assetID, extension)
	backend := "postgres"
	storageKey := ""
	storage, enabled := s.resolveBrandStorage()
	if enabled {
		if _, err := storage.Save(ctx, assetKey, contentType, data); err != nil {
			// A configured object store is authoritative. Return 503 and leave existing pointers untouched.
			return nil, errBrandStorageFailed
		}
		backend = "s3"
		storageKey = assetKey
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := insertImmutableBrandAssetRow(ctx, tx, assetID, assetKey, backend, contentType, actualSHA256, int64(len(data)), data); err != nil {
		return nil, err
	}

	if slot == BrandSlotBackground {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO enterprise_branding (enterprise_id, background_url, background_object_key, background_asset_id, background_static_path, background_content_type, background_sha256, background_size_bytes)
			VALUES ($1, '', $2, $3, '', $4, $5, $6)
			ON CONFLICT (enterprise_id) DO UPDATE SET
				background_url = '',
				background_object_key = EXCLUDED.background_object_key,
				background_asset_id = EXCLUDED.background_asset_id,
				background_static_path = '',
				background_content_type = EXCLUDED.background_content_type,
				background_sha256 = EXCLUDED.background_sha256,
				background_size_bytes = EXCLUDED.background_size_bytes,
				updated_at = NOW()
		`, enterpriseID, storageKey, assetID, contentType, actualSHA256, int64(len(data))); err != nil {
			return nil, err
		}
	} else {
		query := fmt.Sprintf(`
			INSERT INTO enterprise_branding (enterprise_id, %s, %s)
			VALUES ($1, $2, '')
			ON CONFLICT (enterprise_id) DO UPDATE SET
				%s = EXCLUDED.%s,
				%s = '',
				updated_at = NOW()
		`, assetCol, staticCol, assetCol, assetCol, staticCol)
		if _, err := tx.ExecContext(ctx, query, enterpriseID, assetID); err != nil {
			return nil, err
		}
	}

	eventType := "brand.asset_updated"
	if slot == BrandSlotBackground {
		eventType = "brand.background_updated"
	}
	if err := writeAuditEvent(ctx, tx, enterpriseID, eventType, "enterprise_branding", &enterpriseID, map[string]any{
		"result":          "success",
		"slot":            slot,
		"storage_backend": backend,
		"content_type":    contentType,
		"size_bytes":      len(data),
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	publicURL := publicBrandBackgroundURL
	if slot != BrandSlotBackground {
		publicURL = publicBrandAssetBaseURL + slot + "?v=" + actualSHA256[:12]
	}
	return &BrandAssetSummary{
		AssetID:     assetID.String(),
		Slot:        slot,
		URL:         publicURL,
		ContentType: contentType,
		SHA256:      actualSHA256,
		Size:        int64(len(data)),
	}, nil
}

func (s *Service) ReadBrandAsset(ctx context.Context, enterpriseID int64, slot string) ([]byte, string, error) {
	assetCol, _, ok := brandSlotColumns(slot)
	if !ok {
		return nil, "", errNotFound
	}
	if slot == BrandSlotBackground {
		return s.ReadBrandBackground(ctx, enterpriseID)
	}
	var backend, storageKey, expectedContentType, expectedSHA256 string
	var expectedSize int64
	var data []byte
	query := fmt.Sprintf(`
		SELECT asset.storage_backend, asset.storage_key, asset.data, asset.content_type, asset.sha256, asset.size_bytes
		FROM enterprise_branding AS branding
		JOIN enterprise_brand_assets AS asset ON asset.id = branding.%s
		WHERE branding.enterprise_id = $1
	`, assetCol)
	if err := s.db.QueryRowContext(ctx, query, enterpriseID).Scan(&backend, &storageKey, &data, &expectedContentType, &expectedSHA256, &expectedSize); err != nil {
		return nil, "", errNotFound
	}
	return s.verifyAndLoadBrandAssetBytes(ctx, backend, storageKey, data, expectedContentType, expectedSHA256, expectedSize)
}

func (s *Service) PutBrandFields(ctx context.Context, enterpriseID int64, input BrandUpdateInput) (*BrandInput, error) {
	if input.LoginLayout != nil && *input.LoginLayout != "stacked" && *input.LoginLayout != "split" {
		return nil, errInvalidBrand
	}
	current, err := s.GetBrand(ctx, enterpriseID)
	if err != nil {
		return nil, err
	}
	enterpriseName := strings.TrimSpace(input.EnterpriseName)
	title := strings.TrimSpace(input.Title)
	body := strings.TrimSpace(input.Body)
	slogan := strings.TrimSpace(input.Slogan)
	showCopyright := current.ShowCopyright
	if input.ShowCopyright != nil {
		showCopyright = *input.ShowCopyright
	}
	copyrightName := current.CopyrightName
	if input.CopyrightName != nil {
		copyrightName = strings.TrimSpace(*input.CopyrightName)
	}
	backgroundStyle := current.BackgroundStyle
	if input.BackgroundStyle != nil {
		style, styleErr := validateBrandBackgroundStyle(*input.BackgroundStyle)
		if styleErr != nil {
			return nil, styleErr
		}
		if style != "" {
			backgroundStyle = style
		}
	}
	for _, check := range []struct {
		v string
		n int
	}{
		{enterpriseName, 255},
		{title, 40},
		{body, 120},
		{slogan, 60},
		{copyrightName, 255},
	} {
		if err := validateBrandCopyField(check.v, check.n); err != nil {
			return nil, err
		}
	}
	if input.BackgroundURL != "" && input.BackgroundURL != publicBrandBackgroundURL && input.BackgroundURL != defaultBrandBackgroundURL && !strings.HasPrefix(input.BackgroundURL, "/brand/") {
		return nil, errInvalidBrand
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO enterprise_branding (enterprise_id, enterprise_name, title, body, slogan, show_copyright, copyright_name, background_style, login_layout)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, COALESCE($9::text, 'stacked'))
		ON CONFLICT (enterprise_id) DO UPDATE SET
			enterprise_name = EXCLUDED.enterprise_name,
			title = EXCLUDED.title,
			body = EXCLUDED.body,
			slogan = EXCLUDED.slogan,
			show_copyright = EXCLUDED.show_copyright,
			copyright_name = EXCLUDED.copyright_name,
			background_style = EXCLUDED.background_style,
			login_layout = COALESCE($9::text, enterprise_branding.login_layout),
			updated_at = NOW()
	`, enterpriseID, enterpriseName, title, body, slogan, showCopyright, copyrightName, backgroundStyle, input.LoginLayout); err != nil {
		return nil, err
	}

	clearSlot := func(assetCol, staticCol string) error {
		q := fmt.Sprintf(`UPDATE enterprise_branding SET %s = NULL, %s = '', updated_at = NOW() WHERE enterprise_id = $1`, assetCol, staticCol)
		_, execErr := tx.ExecContext(ctx, q, enterpriseID)
		return execErr
	}
	if input.BackgroundURL == "" || input.BackgroundURL == defaultBrandBackgroundURL {
		if _, err := tx.ExecContext(ctx, `
			UPDATE enterprise_branding
			SET background_url = '', background_object_key = '', background_asset_id = NULL, background_static_path = '',
			    background_content_type = '', background_sha256 = '', background_size_bytes = 0, updated_at = NOW()
			WHERE enterprise_id = $1
		`, enterpriseID); err != nil {
			return nil, err
		}
	}
	if input.LogoURL != nil && strings.TrimSpace(*input.LogoURL) == "" {
		if err := clearSlot("logo_asset_id", "logo_static_path"); err != nil {
			return nil, err
		}
	}
	if input.LogoDarkURL != nil && strings.TrimSpace(*input.LogoDarkURL) == "" {
		if err := clearSlot("logo_dark_asset_id", "logo_dark_static_path"); err != nil {
			return nil, err
		}
	}
	if input.CompactIconURL != nil && strings.TrimSpace(*input.CompactIconURL) == "" {
		if err := clearSlot("compact_icon_asset_id", "compact_icon_static_path"); err != nil {
			return nil, err
		}
	}
	if input.EmptyIllusURL != nil && strings.TrimSpace(*input.EmptyIllusURL) == "" {
		if err := clearSlot("empty_illustration_asset_id", "empty_illustration_static_path"); err != nil {
			return nil, err
		}
	}

	if err := writeAuditEvent(ctx, tx, enterpriseID, "brand.updated", "enterprise_branding", &enterpriseID, map[string]any{
		"result": "success",
		"fields": []string{"enterprise_name", "title", "body", "slogan", "show_copyright", "copyright_name", "background_style", "login_layout", "assets"},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetBrand(ctx, enterpriseID)
}

func (s *Service) RestoreBrandDefaults(ctx context.Context, enterpriseID int64, slot string) (*BrandInput, error) {
	slot = strings.TrimSpace(slot)
	if slot != "" && slot != "all" && !isValidBrandSlot(slot) {
		return nil, errInvalidBrand
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var rawSnapshot []byte
	var enterpriseName string
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(branding.initial_snapshot, '{}'::jsonb), enterprise.name
		FROM enterprises AS enterprise
		LEFT JOIN enterprise_branding AS branding ON branding.enterprise_id = enterprise.id
		WHERE enterprise.id = $1
	`, enterpriseID).Scan(&rawSnapshot, &enterpriseName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errNotFound
		}
		return nil, err
	}

	snap := BrandSnapshot{
		EnterpriseName:  enterpriseName,
		Title:           defaultBrandTitle,
		Body:            defaultBrandBody,
		Slogan:          defaultBrandSlogan,
		ShowCopyright:   true,
		BackgroundStyle: BrandBackgroundStyleNeutral,
	}
	if len(rawSnapshot) > 0 && string(rawSnapshot) != "{}" {
		if err := json.Unmarshal(rawSnapshot, &snap); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(snap.EnterpriseName) == "" {
		snap.EnterpriseName = enterpriseName
	}

	if slot == "" || slot == "all" {
		var bgCT, bgSHA string
		var bgSize int64
		if snap.BackgroundAssetID != "" {
			_ = tx.QueryRowContext(ctx, `SELECT content_type, sha256, size_bytes FROM enterprise_brand_assets WHERE id = $1`, snap.BackgroundAssetID).
				Scan(&bgCT, &bgSHA, &bgSize)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO enterprise_branding (
				enterprise_id, enterprise_name, title, body, slogan,
				show_copyright, copyright_name, background_style,
				logo_asset_id, logo_dark_asset_id, compact_icon_asset_id, empty_illustration_asset_id, background_asset_id,
				logo_static_path, logo_dark_static_path, compact_icon_static_path, empty_illustration_static_path, background_static_path,
				background_url, background_object_key, background_content_type, background_sha256, background_size_bytes
			) VALUES (
				$1, $2, $3, $4, $5,
				$6, $7, $8,
				$9, $10, $11, $12, $13,
				$14, $15, $16, $17, $18,
				'', $19, $20, $21, $22
			)
			ON CONFLICT (enterprise_id) DO UPDATE SET
				enterprise_name = EXCLUDED.enterprise_name,
				title = EXCLUDED.title,
				body = EXCLUDED.body,
				slogan = EXCLUDED.slogan,
				show_copyright = EXCLUDED.show_copyright,
				copyright_name = EXCLUDED.copyright_name,
				background_style = EXCLUDED.background_style,
				logo_asset_id = EXCLUDED.logo_asset_id,
				logo_dark_asset_id = EXCLUDED.logo_dark_asset_id,
				compact_icon_asset_id = EXCLUDED.compact_icon_asset_id,
				empty_illustration_asset_id = EXCLUDED.empty_illustration_asset_id,
				background_asset_id = EXCLUDED.background_asset_id,
				logo_static_path = EXCLUDED.logo_static_path,
				logo_dark_static_path = EXCLUDED.logo_dark_static_path,
				compact_icon_static_path = EXCLUDED.compact_icon_static_path,
				empty_illustration_static_path = EXCLUDED.empty_illustration_static_path,
				background_static_path = EXCLUDED.background_static_path,
				background_url = '',
				background_object_key = EXCLUDED.background_object_key,
				background_content_type = EXCLUDED.background_content_type,
				background_sha256 = EXCLUDED.background_sha256,
				background_size_bytes = EXCLUDED.background_size_bytes,
				updated_at = NOW()
		`, enterpriseID, snap.EnterpriseName, snap.Title, snap.Body, snap.Slogan,
			snap.ShowCopyright, snap.CopyrightName, snap.BackgroundStyle,
			nullableUUIDParam(snap.LogoAssetID), nullableUUIDParam(snap.LogoDarkAssetID), nullableUUIDParam(snap.CompactIconAssetID), nullableUUIDParam(snap.EmptyIllustrationAssetID), nullableUUIDParam(snap.BackgroundAssetID),
			snap.LogoStaticPath, snap.LogoDarkStaticPath, snap.CompactIconStaticPath, snap.EmptyIllustrationStaticPath, snap.BackgroundStaticPath,
			snap.BackgroundObjectKey, bgCT, bgSHA, bgSize); err != nil {
			return nil, err
		}
	} else {
		switch slot {
		case BrandSlotLogo:
			_, err = tx.ExecContext(ctx, `UPDATE enterprise_branding SET logo_asset_id = $2, logo_static_path = $3, updated_at = NOW() WHERE enterprise_id = $1`, enterpriseID, nullableUUIDParam(snap.LogoAssetID), snap.LogoStaticPath)
		case BrandSlotLogoDark:
			_, err = tx.ExecContext(ctx, `UPDATE enterprise_branding SET logo_dark_asset_id = $2, logo_dark_static_path = $3, updated_at = NOW() WHERE enterprise_id = $1`, enterpriseID, nullableUUIDParam(snap.LogoDarkAssetID), snap.LogoDarkStaticPath)
		case BrandSlotCompactIcon:
			_, err = tx.ExecContext(ctx, `UPDATE enterprise_branding SET compact_icon_asset_id = $2, compact_icon_static_path = $3, updated_at = NOW() WHERE enterprise_id = $1`, enterpriseID, nullableUUIDParam(snap.CompactIconAssetID), snap.CompactIconStaticPath)
		case BrandSlotEmptyIllustration:
			_, err = tx.ExecContext(ctx, `UPDATE enterprise_branding SET empty_illustration_asset_id = $2, empty_illustration_static_path = $3, updated_at = NOW() WHERE enterprise_id = $1`, enterpriseID, nullableUUIDParam(snap.EmptyIllustrationAssetID), snap.EmptyIllustrationStaticPath)
		case BrandSlotBackground:
			var bgCT, bgSHA string
			var bgSize int64
			if snap.BackgroundAssetID != "" {
				_ = tx.QueryRowContext(ctx, `SELECT content_type, sha256, size_bytes FROM enterprise_brand_assets WHERE id = $1`, snap.BackgroundAssetID).
					Scan(&bgCT, &bgSHA, &bgSize)
			}
			_, err = tx.ExecContext(ctx, `
				UPDATE enterprise_branding
				SET background_asset_id = $2, background_static_path = $3, background_url = '', background_object_key = $4,
				    background_content_type = $5, background_sha256 = $6, background_size_bytes = $7, updated_at = NOW()
				WHERE enterprise_id = $1
			`, enterpriseID, nullableUUIDParam(snap.BackgroundAssetID), snap.BackgroundStaticPath, snap.BackgroundObjectKey, bgCT, bgSHA, bgSize)
		}
		if err != nil {
			return nil, err
		}
	}

	scope := "all"
	if slot != "" {
		scope = slot
	}
	if err := writeAuditEvent(ctx, tx, enterpriseID, "brand.restored", "enterprise_branding", &enterpriseID, map[string]any{
		"result": "success",
		"scope":  scope,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetBrand(ctx, enterpriseID)
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint")
}

func isValidSHA256Hex(raw string) bool {
	if len(raw) != 64 {
		return false
	}
	_, err := hex.DecodeString(raw)
	return err == nil
}

func sha256HexBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
