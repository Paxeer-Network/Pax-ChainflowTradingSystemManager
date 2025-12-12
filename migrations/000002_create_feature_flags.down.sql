-- =============================================================================
-- SystemManager: Rollback Feature Flags
-- =============================================================================

DROP TRIGGER IF EXISTS update_feature_flags_updated_at ON feature_flags;
DROP TABLE IF EXISTS feature_flag_overrides;
DROP TABLE IF EXISTS feature_flags;
DROP TYPE IF EXISTS flag_status_enum;
DROP TYPE IF EXISTS flag_type_enum;
