DROP INDEX IF EXISTS idx_enterprise_employee_balance_usage;
DROP TRIGGER IF EXISTS trg_enterprise_balance_actual_cost ON enterprise_usage_attributions;
DROP FUNCTION IF EXISTS snapshot_enterprise_balance_actual_cost();
ALTER TABLE enterprise_usage_attributions DROP COLUMN IF EXISTS balance_actual_cost;
DROP TABLE IF EXISTS enterprise_balance_allocation_revisions;
DROP TABLE IF EXISTS enterprise_balance_allocations;
DROP FUNCTION IF EXISTS reject_enterprise_balance_allocation_mutation();
DELETE FROM schema_migrations WHERE filename = '255_enterprise_balance_allocations.sql';
