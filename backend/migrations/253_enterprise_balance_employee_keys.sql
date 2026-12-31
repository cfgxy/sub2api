-- Recharge-mode enterprise employee keys do not have a native subscription.
ALTER TABLE enterprise_key_assignments
    ALTER COLUMN upstream_user_subscription_id DROP NOT NULL;
