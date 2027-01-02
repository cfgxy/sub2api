CREATE TABLE enterprise_balance_allocations (
    id BIGSERIAL PRIMARY KEY,
    enterprise_id BIGINT NOT NULL REFERENCES enterprises(id) ON DELETE RESTRICT,
    employee_id BIGINT NOT NULL,
    amount NUMERIC(20,8) NOT NULL CHECK (amount >= 0 AND amount <> 'NaN'::numeric),
    version BIGINT NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (enterprise_id, employee_id) REFERENCES enterprise_employees (enterprise_id, id) ON DELETE RESTRICT,
    UNIQUE (enterprise_id, employee_id),
    UNIQUE (enterprise_id, employee_id, id)
);

CREATE TABLE enterprise_balance_allocation_revisions (
    id BIGSERIAL PRIMARY KEY,
    enterprise_id BIGINT NOT NULL,
    allocation_id BIGINT NOT NULL,
    employee_id BIGINT NOT NULL,
    version BIGINT NOT NULL CHECK (version >= 1),
    previous_amount NUMERIC(20,8) CHECK (previous_amount >= 0 AND previous_amount <> 'NaN'::numeric),
    new_amount NUMERIC(20,8) NOT NULL CHECK (new_amount >= 0 AND new_amount <> 'NaN'::numeric),
    reason TEXT NOT NULL CHECK (BTRIM(reason) <> ''),
    actor_ref TEXT NOT NULL CHECK (BTRIM(actor_ref) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (enterprise_id, employee_id, allocation_id)
        REFERENCES enterprise_balance_allocations (enterprise_id, employee_id, id) ON DELETE RESTRICT,
    UNIQUE (allocation_id, version)
);

CREATE FUNCTION reject_enterprise_balance_allocation_mutation() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'enterprise balance allocation history is append-only';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_enterprise_balance_allocations_no_delete
BEFORE DELETE ON enterprise_balance_allocations
FOR EACH ROW EXECUTE FUNCTION reject_enterprise_balance_allocation_mutation();

CREATE TRIGGER trg_enterprise_balance_allocation_revisions_immutable
BEFORE UPDATE OR DELETE ON enterprise_balance_allocation_revisions
FOR EACH ROW EXECUTE FUNCTION reject_enterprise_balance_allocation_mutation();

-- Usage logs are pruned independently of enterprise attribution history.
-- Keep a monetary snapshot on balance rows so cumulative allocations do not reset.
ALTER TABLE enterprise_usage_attributions ADD COLUMN balance_actual_cost NUMERIC;

UPDATE enterprise_usage_attributions a SET balance_actual_cost = l.actual_cost
FROM usage_logs l
WHERE a.window_type = 'balance' AND a.usage_log_id = l.id;

CREATE FUNCTION snapshot_enterprise_balance_actual_cost() RETURNS trigger AS $$
BEGIN
    IF NEW.window_type = 'balance' THEN
        SELECT actual_cost INTO NEW.balance_actual_cost FROM usage_logs WHERE id = NEW.usage_log_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_enterprise_balance_actual_cost
BEFORE INSERT ON enterprise_usage_attributions
FOR EACH ROW EXECUTE FUNCTION snapshot_enterprise_balance_actual_cost();

CREATE INDEX idx_enterprise_employee_balance_usage ON enterprise_usage_attributions (enterprise_id, employee_id)
    WHERE window_type = 'balance' AND classification = 'employee';
