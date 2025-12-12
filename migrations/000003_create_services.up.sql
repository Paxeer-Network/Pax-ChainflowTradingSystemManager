-- =============================================================================
-- SystemManager: Service Registry & Health Monitoring
-- =============================================================================

-- Service status enum
CREATE TYPE service_status_enum AS ENUM ('HEALTHY', 'DEGRADED', 'UNHEALTHY', 'UNKNOWN');

-- Services table
CREATE TABLE services (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    service_name VARCHAR(100) NOT NULL UNIQUE,
    display_name VARCHAR(200) NOT NULL,
    description TEXT,
    version VARCHAR(50),
    environment VARCHAR(50) NOT NULL,
    base_url TEXT,
    health_check_url TEXT,
    is_critical BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Service health checks table
CREATE TABLE service_health_checks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    service_id UUID NOT NULL,
    status service_status_enum NOT NULL,
    response_time INTEGER,
    status_code INTEGER,
    error_message TEXT,
    checked_at TIMESTAMPTZ DEFAULT NOW(),
    additional_info TEXT,
    FOREIGN KEY (service_id) REFERENCES services(id) ON DELETE CASCADE
);

-- Indexes
CREATE INDEX idx_services_name ON services(service_name);
CREATE INDEX idx_services_environment ON services(environment);
CREATE INDEX idx_services_critical ON services(is_critical);
CREATE INDEX idx_services_created_at ON services(created_at DESC);

CREATE INDEX idx_health_checks_service ON service_health_checks(service_id);
CREATE INDEX idx_health_checks_status ON service_health_checks(status);
CREATE INDEX idx_health_checks_checked_at ON service_health_checks(checked_at DESC);
CREATE INDEX idx_health_checks_service_checked ON service_health_checks(service_id, checked_at DESC);

-- Updated at trigger for services
CREATE TRIGGER update_services_updated_at
    BEFORE UPDATE ON services
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Partitioning for health checks (optional, for high-volume scenarios)
-- Note: This creates a parent table, you can add partitions later based on time ranges
-- For now, we'll use a regular table

-- Comments
COMMENT ON TABLE services IS 'Registry of all microservices in the ChainFlow-v2 ecosystem';
COMMENT ON COLUMN services.environment IS 'Deployment environment: development, staging, production';
COMMENT ON COLUMN services.is_critical IS 'Whether this service is critical to core functionality';
COMMENT ON TABLE service_health_checks IS 'Health check results for registered services';
COMMENT ON COLUMN service_health_checks.response_time IS 'Health check response time in milliseconds';
COMMENT ON COLUMN service_health_checks.additional_info IS 'JSON string with additional health check details';
