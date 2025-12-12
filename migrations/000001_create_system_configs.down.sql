-- =============================================================================
-- SystemManager: Rollback System Configurations
-- =============================================================================

DROP TRIGGER IF EXISTS update_system_configs_updated_at ON system_configs;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS system_configs;
DROP TYPE IF EXISTS config_type_enum;
DROP TYPE IF EXISTS config_scope_enum;
