-- API guide endpoints are controlled by the platform's brand presets, not by tenants.
ALTER TABLE enterprise_brand_presets
    ADD COLUMN guide_api_base_url TEXT NOT NULL DEFAULT 'https://api.ainoriahub.com'
    CHECK (guide_api_base_url IN ('https://api.ainoriahub.com', 'https://api.token1024.top'));

UPDATE enterprise_brand_presets
SET guide_api_base_url = 'https://api.token1024.top'
WHERE code = 'reseller_default';
