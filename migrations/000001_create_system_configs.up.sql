-- =============================================================================
-- SystemManager: System Configurations
-- =============================================================================

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Config scope enum
CREATE TYPE config_scope_enum AS ENUM ('GLOBAL', 'SERVICE', 'ENVIRONMENT', 'TENANT');

-- Config type enum
CREATE TYPE config_type_enum AS ENUM ('STRING', 'INTEGER', 'BOOLEAN', 'JSON', 'SECRET');

-- System configurations table
CREATE TABLE system_configs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    config_key VARCHAR(100) NOT NULL,
    config_value TEXT NOT NULL,
    config_type config_type_enum NOT NULL DEFAULT 'STRING',
    scope config_scope_enum NOT NULL DEFAULT 'GLOBAL',
    scope_identifier VARCHAR(100),
    description TEXT,
    is_encrypted BOOLEAN DEFAULT FALSE,
    is_sensitive BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    updated_by VARCHAR(100),
    UNIQUE (config_key, scope, scope_identifier)
);

-- Indexes
CREATE INDEX idx_system_configs_key ON system_configs(config_key);
CREATE INDEX idx_system_configs_scope ON system_configs(scope, scope_identifier);
CREATE INDEX idx_system_configs_created_at ON system_configs(created_at DESC);

-- Updated at trigger
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_system_configs_updated_at
    BEFORE UPDATE ON system_configs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comments
COMMENT ON TABLE system_configs IS 'System-wide configuration settings with hierarchical scoping';
COMMENT ON COLUMN system_configs.scope IS 'Configuration scope: GLOBAL, SERVICE, ENVIRONMENT, or TENANT';
COMMENT ON COLUMN system_configs.scope_identifier IS 'Identifier for SERVICE/ENVIRONMENT/TENANT scope (NULL for GLOBAL)';
COMMENT ON COLUMN system_configs.is_encrypted IS 'Whether the config_value is encrypted at rest';
COMMENT ON COLUMN system_configs.is_sensitive IS 'Whether this config contains sensitive data (affects logging/audit)';
