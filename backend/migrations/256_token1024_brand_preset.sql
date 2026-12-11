-- Seed a dedicated preset without changing existing tenant snapshots or the generic reseller preset.
INSERT INTO enterprise_brand_presets (
    id, code, name, is_builtin, brand_name, title, body, slogan,
    show_copyright, copyright_name, logo_static_path, guide_api_base_url
) VALUES (
    '00000000-0000-0000-0000-000000000600', 'token1024_default', 'Token1024', TRUE,
    'Token1024', 'Token1024企业工作台',
    '专注于企业 AI 服务，从企业真实需求出发，连接 AI 能力与业务场景，推动智能技术融入企业日常工作与经营。',
    '连接智能 · 赋能未来', TRUE, 'Token1024',
    '/brand/token1024-logo.png', 'https://api.token1024.top'
)
ON CONFLICT (code) DO NOTHING;
