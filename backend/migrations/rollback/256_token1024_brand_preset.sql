-- Retain the preset if a tenant already uses it (including its API guide address).
-- Reverting application code does not rewrite tenant branding or its snapshot.
DELETE FROM enterprise_brand_presets AS preset
WHERE preset.id = '00000000-0000-0000-0000-000000000600'
  AND preset.code = 'token1024_default'
  AND NOT EXISTS (
      SELECT 1 FROM enterprise_branding WHERE source_preset_id = preset.id
  );
