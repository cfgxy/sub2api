-- Preserve the login layout of enterprises that already exist. The service
-- explicitly selects 'split' when creating a new enterprise and brand row.
ALTER TABLE enterprise_branding
    ADD COLUMN login_layout TEXT NOT NULL DEFAULT 'stacked'
    CHECK (login_layout IN ('stacked', 'split'));
