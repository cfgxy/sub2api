-- A balance request has a single attribution, never a subscription window.
ALTER TABLE enterprise_usage_attributions
    ALTER COLUMN subscription_id DROP NOT NULL,
    ALTER COLUMN window_anchor DROP NOT NULL,
    DROP CONSTRAINT ck_enterprise_attributions_window_type,
    ADD CONSTRAINT ck_enterprise_attributions_window_type CHECK (
        (window_type = 'balance' AND subscription_id IS NULL AND window_anchor IS NULL)
        OR (window_type IN ('day','week','month') AND subscription_id IS NOT NULL AND window_anchor IS NOT NULL)
    );
CREATE INDEX idx_enterprise_usage_attributions_balance ON enterprise_usage_attributions
    (enterprise_id, employee_id, request_at) WHERE window_type = 'balance';

CREATE FUNCTION enterprise_guard_billing_mode() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.billing_mode IS DISTINCT FROM OLD.billing_mode THEN
        RAISE EXCEPTION 'enterprise billing mode is immutable';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER enterprise_guard_billing_mode BEFORE UPDATE OF billing_mode ON enterprises
FOR EACH ROW EXECUTE FUNCTION enterprise_guard_billing_mode();
