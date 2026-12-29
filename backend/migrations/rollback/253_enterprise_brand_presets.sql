-- SHAN-599 rollback is intentionally guarded: immutable assets may be referenced.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM enterprise_branding WHERE background_asset_id IS NOT NULL OR logo_asset_id IS NOT NULL OR logo_dark_asset_id IS NOT NULL OR compact_icon_asset_id IS NOT NULL OR empty_illustration_asset_id IS NOT NULL) THEN
        RAISE EXCEPTION 'SHAN-599 rollback requires enterprise_branding asset pointers to be cleared';
    END IF;
    IF EXISTS (SELECT 1 FROM enterprise_brand_presets WHERE logo_asset_id IS NOT NULL OR logo_dark_asset_id IS NOT NULL OR compact_icon_asset_id IS NOT NULL OR empty_illustration_asset_id IS NOT NULL OR background_asset_id IS NOT NULL) THEN
        RAISE EXCEPTION 'SHAN-599 rollback requires enterprise_brand_presets asset pointers to be cleared';
    END IF;
END $$;

ALTER TABLE enterprise_branding
    DROP COLUMN IF EXISTS source_preset_id,
    DROP COLUMN IF EXISTS initial_snapshot,
    DROP COLUMN IF EXISTS show_copyright,
    DROP COLUMN IF EXISTS copyright_name,
    DROP COLUMN IF EXISTS background_style,
    DROP COLUMN IF EXISTS logo_asset_id,
    DROP COLUMN IF EXISTS logo_dark_asset_id,
    DROP COLUMN IF EXISTS compact_icon_asset_id,
    DROP COLUMN IF EXISTS empty_illustration_asset_id,
    DROP COLUMN IF EXISTS background_asset_id,
    DROP COLUMN IF EXISTS logo_static_path,
    DROP COLUMN IF EXISTS logo_dark_static_path,
    DROP COLUMN IF EXISTS compact_icon_static_path,
    DROP COLUMN IF EXISTS empty_illustration_static_path,
    DROP COLUMN IF EXISTS background_static_path;
DROP TABLE IF EXISTS enterprise_brand_presets;
DROP TABLE IF EXISTS enterprise_brand_assets;
