-- Enterprise billing mode: fixed at creation time.
-- Existing enterprises remain subscription tenants for backward compatibility.
ALTER TABLE enterprises
    ADD COLUMN IF NOT EXISTS billing_mode VARCHAR(20) NOT NULL DEFAULT 'subscription';

ALTER TABLE enterprises
    DROP CONSTRAINT IF EXISTS ck_enterprises_billing_mode;
ALTER TABLE enterprises
    ADD CONSTRAINT ck_enterprises_billing_mode
    CHECK (billing_mode IN ('subscription', 'balance'));
