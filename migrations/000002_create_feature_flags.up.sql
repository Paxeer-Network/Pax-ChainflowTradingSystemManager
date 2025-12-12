-- =============================================================================
-- SystemManager: Feature Flags
-- =============================================================================

-- Flag type enum
CREATE TYPE flag_type_enum AS ENUM ('BOOLEAN', 'PERCENTAGE', 'WHITELIST', 'MULTIVARIATE');

-- Flag status enum
CREATE TYPE flag_status_enum AS ENUM ('ACTIVE', 'PAUSED', 'ARCHIVED');

-- Feature flags table
CREATE TABLE feature_flags (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    flag_key VARCHAR(100) NOT NULL UNIQUE,
    display_name VARCHAR(200) NOT NULL,
    description TEXT,
    flag_type flag_type_enum NOT NULL DEFAULT 'BOOLEAN',
    status flag_status_enum NOT NULL DEFAULT 'ACTIVE',
    default_value JSONB NOT NULL DEFAULT 'false',
    rollout_percentage INTEGER CHECK (rollout_percentage BETWEEN 0 AND 100),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by VARCHAR(100),
    updated_by VARCHAR(100)
);

-- Feature flag overrides table
CREATE TABLE feature_flag_overrides (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    feature_flag_id UUID NOT NULL,
    target_type VARCHAR(50) NOT NULL,
    target_id VARCHAR(100) NOT NULL,
    override_value JSONB NOT NULL,
    reason TEXT,
    effective_from TIMESTAMPTZ DEFAULT NOW(),
    effective_to TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (feature_flag_id, target_type, target_id),
    FOREIGN KEY (feature_flag_id) REFERENCES feature_flags(id) ON DELETE CASCADE
);

-- Indexes
CREATE INDEX idx_feature_flags_key ON feature_flags(flag_key);
CREATE INDEX idx_feature_flags_status ON feature_flags(status);
CREATE INDEX idx_feature_flags_created_at ON feature_flags(created_at DESC);

CREATE INDEX idx_flag_overrides_flag ON feature_flag_overrides(feature_flag_id);
CREATE INDEX idx_flag_overrides_target ON feature_flag_overrides(target_type, target_id);
CREATE INDEX idx_flag_overrides_effective ON feature_flag_overrides(effective_from, effective_to);

-- Updated at trigger for feature_flags
CREATE TRIGGER update_feature_flags_updated_at
    BEFORE UPDATE ON feature_flags
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE feature_flags IS 'Feature flags for gradual rollouts and A/B testing';
COMMENT ON COLUMN feature_flags.flag_type IS 'Type of flag: BOOLEAN (on/off), PERCENTAGE (rollout %), WHITELIST (specific targets), MULTIVARIATE (multiple variants)';
COMMENT ON COLUMN feature_flags.rollout_percentage IS 'For PERCENTAGE type: 0-100 percentage of users to enable';
COMMENT ON TABLE feature_flag_overrides IS 'Target-specific overrides for feature flags (per user, account, IP, etc.)';
COMMENT ON COLUMN feature_flag_overrides.effective_to IS 'Optional expiration time for temporary overrides';
