-- =============================================================================
-- SystemManager: Rollback Service Registry
-- =============================================================================

DROP TRIGGER IF EXISTS update_services_updated_at ON services;
DROP TABLE IF EXISTS service_health_checks;
DROP TABLE IF EXISTS services;
DROP TYPE IF EXISTS service_status_enum;
