-- SHAN-599 enterprise brand presets and immutable image assets.
-- Assets are immutable: brand/preset rows only point at them, never mutate blobs in-place.
CREATE TABLE IF NOT EXISTS enterprise_brand_assets (
    id UUID PRIMARY KEY,
    asset_key TEXT NOT NULL UNIQUE,
    storage_backend VARCHAR(16) NOT NULL CHECK (storage_backend IN ('postgres', 's3')),
    storage_key TEXT NOT NULL DEFAULT '',
    content_type VARCHAR(32) NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'image/webp')),
    sha256 CHAR(64) NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    size_bytes BIGINT NOT NULL CHECK (size_bytes BETWEEN 1 AND 5242880),
    data BYTEA,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK ((storage_backend = 'postgres' AND data IS NOT NULL AND storage_key = '')
        OR (storage_backend = 's3' AND data IS NULL AND storage_key <> ''))
);
CREATE INDEX IF NOT EXISTS idx_enterprise_brand_assets_sha256 ON enterprise_brand_assets (sha256);

CREATE TABLE IF NOT EXISTS enterprise_brand_presets (
    id UUID PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    is_builtin BOOLEAN NOT NULL DEFAULT FALSE,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(16) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    brand_name VARCHAR(255) NOT NULL DEFAULT '',
    title VARCHAR(40) NOT NULL DEFAULT '',
    body VARCHAR(120) NOT NULL DEFAULT '',
    slogan VARCHAR(60) NOT NULL DEFAULT '',
    show_copyright BOOLEAN NOT NULL DEFAULT TRUE,
    copyright_name VARCHAR(255) NOT NULL DEFAULT '',
    background_style VARCHAR(64) NOT NULL DEFAULT 'neutral',
    logo_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    logo_dark_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    compact_icon_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    empty_illustration_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    background_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    logo_static_path TEXT NOT NULL DEFAULT '',
    logo_dark_static_path TEXT NOT NULL DEFAULT '',
    compact_icon_static_path TEXT NOT NULL DEFAULT '',
    empty_illustration_static_path TEXT NOT NULL DEFAULT '',
    background_static_path TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_enterprise_brand_presets_default
    ON enterprise_brand_presets ((is_default)) WHERE is_default;

ALTER TABLE enterprise_branding
    ADD COLUMN IF NOT EXISTS source_preset_id UUID REFERENCES enterprise_brand_presets(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS initial_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS show_copyright BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS copyright_name VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS background_style VARCHAR(64) NOT NULL DEFAULT 'painuoyun_gradient',
    ADD COLUMN IF NOT EXISTS logo_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    ADD COLUMN IF NOT EXISTS logo_dark_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    ADD COLUMN IF NOT EXISTS compact_icon_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    ADD COLUMN IF NOT EXISTS empty_illustration_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    ADD COLUMN IF NOT EXISTS background_asset_id UUID REFERENCES enterprise_brand_assets(id) ON DELETE RESTRICT,
    ADD COLUMN IF NOT EXISTS logo_static_path TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS logo_dark_static_path TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS compact_icon_static_path TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS empty_illustration_static_path TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS background_static_path TEXT NOT NULL DEFAULT '';

INSERT INTO enterprise_brand_presets (
    id, code, name, is_builtin, is_default, status, brand_name, title, body, slogan,
    show_copyright, copyright_name, background_style, logo_static_path, logo_dark_static_path,
    compact_icon_static_path, empty_illustration_static_path
) VALUES
    ('00000000-0000-0000-0000-000000000599', 'painuoyun_default', '派诺云（默认）', TRUE, TRUE, 'active', '派诺云', '企业工作台', '使用企业管理员或员工账号安全访问组织资源。', '安全、统一的企业访问入口', TRUE, '派诺云', 'painuoyun_gradient', '/brand/painuoyun-logo-light.svg', '/brand/painuoyun-logo-dark.svg', '/brand/painuoyun-icon.svg', '/brand/painuoyun-empty-state.svg'),
    ('00000000-0000-0000-0000-000000000598', 'reseller_default', '代理商预置', TRUE, FALSE, 'active', '', '企业工作台', '使用企业管理员或员工账号安全访问组织资源。', '安全、统一的企业访问入口', FALSE, '', 'neutral', '', '', '', '')
ON CONFLICT (code) DO NOTHING;

-- Existing tenants retain custom values. Missing rows and default-only visual
-- fields are filled once so removing path-based branding cannot erase the old
-- 派诺云 appearance. No existing non-empty business copy is overwritten.
INSERT INTO enterprise_branding (
    enterprise_id, enterprise_name, title, body, slogan, show_copyright,
    copyright_name, background_style, logo_static_path, logo_dark_static_path,
    compact_icon_static_path, empty_illustration_static_path, background_static_path
)
SELECT id, name, '企业工作台', '使用企业管理员或员工账号安全访问组织资源。', '安全、统一的企业访问入口',
       TRUE, '派诺云', 'painuoyun_gradient', '/brand/painuoyun-logo-light.svg',
       '/brand/painuoyun-logo-dark.svg', '/brand/painuoyun-icon.svg',
       '/brand/painuoyun-empty-state.svg', ''
FROM enterprises
ON CONFLICT (enterprise_id) DO NOTHING;

UPDATE enterprise_branding
SET enterprise_name = COALESCE(NULLIF(BTRIM(enterprise_name), ''), (SELECT name FROM enterprises WHERE id = enterprise_branding.enterprise_id)),
    copyright_name = CASE WHEN BTRIM(copyright_name) = '' THEN '派诺云' ELSE copyright_name END,
    background_style = CASE WHEN BTRIM(background_style) = '' THEN 'painuoyun_gradient' ELSE background_style END,
    logo_static_path = CASE WHEN BTRIM(logo_static_path) = '' THEN '/brand/painuoyun-logo-light.svg' ELSE logo_static_path END,
    logo_dark_static_path = CASE WHEN BTRIM(logo_dark_static_path) = '' THEN '/brand/painuoyun-logo-dark.svg' ELSE logo_dark_static_path END,
    compact_icon_static_path = CASE WHEN BTRIM(compact_icon_static_path) = '' THEN '/brand/painuoyun-icon.svg' ELSE compact_icon_static_path END,
    empty_illustration_static_path = CASE WHEN BTRIM(empty_illustration_static_path) = '' THEN '/brand/painuoyun-empty-state.svg' ELSE empty_illustration_static_path END;

-- The snapshot is the sole restore-default source after migration; it records
-- all visual static paths as well as any legacy background pointer.
UPDATE enterprise_branding
SET initial_snapshot = jsonb_build_object(
    'enterprise_name', enterprise_name, 'title', title, 'body', body, 'slogan', slogan,
    'show_copyright', show_copyright, 'copyright_name', copyright_name,
    'background_style', background_style, 'background_object_key', background_object_key,
    'background_static_path', background_static_path, 'logo_static_path', logo_static_path,
    'logo_dark_static_path', logo_dark_static_path, 'compact_icon_static_path', compact_icon_static_path,
    'empty_illustration_static_path', empty_illustration_static_path
)
WHERE initial_snapshot = '{}'::jsonb;
