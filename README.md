# SystemManager

[![CI](https://github.com/paxeer-network/system-manager/actions/workflows/ci.yml/badge.svg)](https://github.com/paxeer-network/system-manager/actions/workflows/ci.yml)
[![Security](https://github.com/paxeer-network/system-manager/actions/workflows/security.yml/badge.svg)](https://github.com/paxeer-network/system-manager/actions/workflows/security.yml)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE.md)
[![codecov](https://codecov.io/gh/paxeer-network/system-manager/branch/main/graph/badge.svg)](https://codecov.io/gh/paxeer-network/system-manager)

System-wide configuration management, feature flags, service registry, and health monitoring for the ChainFlow microservices ecosystem.

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Getting Started](#getting-started)
- [API Documentation](#api-documentation)
- [Database Schema](#database-schema)
- [Configuration](#configuration)
- [Testing](#testing)
- [Deployment](#deployment)
- [Security](#security)
- [Monitoring](#monitoring)
- [Contributing](#contributing)
- [License](#license)

## Overview

SystemManager is a foundational infrastructure service that provides centralized management capabilities for distributed systems:

| Feature | Description |
|---------|-------------|
| **System Configuration** | Hierarchical configuration management with GLOBAL, SERVICE, ENVIRONMENT, and TENANT scopes |
| **Feature Flags** | Boolean, percentage rollouts, whitelists, and multivariate flags with Redis caching |
| **Service Registry** | Microservice discovery, health checks, and availability monitoring |
| **gRPC API** | High-performance internal service-to-service communication |
| **REST API** | Administrative interface and external integrations |

## Architecture

```
SystemManager/
├── cmd/
│   ├── grpc/           # gRPC server entrypoint
│   ├── rest/           # REST API server entrypoint
│   └── migrate/        # Database migration runner
├── internal/
│   ├── api/            # REST API handlers, middleware, routes
│   ├── grpc/           # gRPC handlers & interceptors
│   ├── domain/         # Business logic (models, services, repositories)
│   ├── infrastructure/ # Postgres, Redis implementations
│   └── config/         # Configuration management
├── api/proto/          # Protocol buffer definitions
├── migrations/         # SQL schema migrations
├── pkg/errors/         # RFC 7807 error handling
└── scripts/            # Migration & utility scripts
```

## Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 16+
- Redis 7+
- Protocol Buffers compiler (`protoc`)

### 1. Setup Environment
```bash
cp .env.example .env
# Edit .env with your database URLs
```

### 2. Run Migrations
```bash
make migrate-up
```

### 3. Build & Run

**gRPC Server** (port 9000):
```bash
make build-grpc
./build/grpc-server
```

**REST API** (port 8000):
```bash
make build-rest
./build/rest-server
```

## API Documentation

### gRPC API

Protocol buffer definitions in `api/proto/systemmanager.proto`.

**Services:**
- `SystemManagerService` - All SystemManager operations

**Example (Go client):**
```go
import pb "github.com/chainflow/systemmanager/api/proto"

conn, _ := grpc.Dial("localhost:9000", grpc.WithInsecure())
client := pb.NewSystemManagerServiceClient(conn)

resp, _ := client.CreateConfig(ctx, &pb.CreateConfigRequest{
    ConfigKey:   "api_rate_limit",
    ConfigValue: "100",
    ConfigType:  pb.ConfigType_CONFIG_TYPE_INTEGER,
    Scope:       pb.ConfigScope_CONFIG_SCOPE_GLOBAL,
})
```

### REST API

Base URL: `http://localhost:8000/api/v1`

**Health Check:**
```bash
GET /health
```

**System Configs:**
```bash
POST   /api/v1/configs                  # Create config
GET    /api/v1/configs                  # List configs
GET    /api/v1/configs/by-key           # Get by key & scope
GET    /api/v1/configs/{id}             # Get by ID
PUT    /api/v1/configs/{id}             # Update config
DELETE /api/v1/configs/{id}             # Delete config
```

**Feature Flags:**  
(TODO: Implement handlers)

**Service Registry:**  
(TODO: Implement handlers)

## Database Schema

### System Configs
```sql
CREATE TABLE system_configs (
    id UUID PRIMARY KEY,
    config_key VARCHAR(100),
    config_value TEXT,
    config_type config_type_enum,      -- STRING, INTEGER, BOOLEAN, JSON, SECRET
    scope config_scope_enum,            -- GLOBAL, SERVICE, ENVIRONMENT, TENANT
    scope_identifier VARCHAR(100),
    is_encrypted BOOLEAN,
    is_sensitive BOOLEAN,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
```

### Feature Flags
```sql
CREATE TABLE feature_flags (
    id UUID PRIMARY KEY,
    flag_key VARCHAR(100) UNIQUE,
    display_name VARCHAR(200),
    flag_type flag_type_enum,          -- BOOLEAN, PERCENTAGE, WHITELIST, MULTIVARIATE
    status flag_status_enum,            -- ACTIVE, PAUSED, ARCHIVED
    default_value JSONB,
    rollout_percentage INTEGER,
    created_at TIMESTAMPTZ
);

CREATE TABLE feature_flag_overrides (
    id UUID PRIMARY KEY,
    feature_flag_id UUID REFERENCES feature_flags(id),
    target_type VARCHAR(50),            -- USER, TRADER_ACCOUNT, IP, etc.
    target_id VARCHAR(100),
    override_value JSONB,
    effective_from TIMESTAMPTZ,
    effective_to TIMESTAMPTZ
);
```

### Service Registry
```sql
CREATE TABLE services (
    id UUID PRIMARY KEY,
    service_name VARCHAR(100) UNIQUE,
    environment VARCHAR(50),             -- development, staging, production
    health_check_url TEXT,
    is_critical BOOLEAN
);

CREATE TABLE service_health_checks (
    id UUID PRIMARY KEY,
    service_id UUID REFERENCES services(id),
    status service_status_enum,          -- HEALTHY, DEGRADED, UNHEALTHY, UNKNOWN
    response_time INTEGER,               -- milliseconds
    status_code INTEGER,
    checked_at TIMESTAMPTZ
);
```

## Configuration

Environment variables (`.env`):

```bash
# Database
DATABASE_URL=postgresql://user:pass@host:port/chainflow_system_manager
DATABASE_MAX_OPEN_CONNS=50
DATABASE_MAX_IDLE_CONNS=25

# Redis
REDIS_URL=redis://localhost:6379/0
REDIS_POOL_SIZE=10

# Server
GRPC_PORT=9000
REST_PORT=8000
ENVIRONMENT=production

# Logging
LOG_LEVEL=info
LOG_FORMAT=json

# Feature Flags
FEATURE_FLAG_CACHE_TTL=60s
```

## Testing

```bash
# Run all tests
make test

# Integration tests
make test-integration

# With coverage
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Development

### Generate Protocol Buffers
```bash
make proto
```

### Create Migration
```bash
make migrate-create name=add_new_feature
```

### Code Formatting
```bash
make fmt
make lint
```

## Deployment

### Build for Production
```bash
CGO_ENABLED=0 GOOS=linux go build -o build/grpc-server ./cmd/grpc
CGO_ENABLED=0 GOOS=linux go build -o build/rest-server ./cmd/rest
```

### Docker
```bash
docker build -t chainflow/systemmanager-grpc:latest -f deployments/grpc.Dockerfile .
docker build -t chainflow/systemmanager-rest:latest -f deployments/rest.Dockerfile .
```

## Security

- All sensitive configs use `is_sensitive` flag for audit logging
- SECRET type configs support encryption at rest (implement via `is_encrypted`)
- Feature flag overrides support temporal effectiveness (effective_from/to)
- gRPC server uses interceptors for auth, logging, and recovery
- REST API uses middleware for CORS, rate limiting, and error handling

## Monitoring

### Health Checks
- gRPC: `grpc_health_v1.Health/Check`
- REST: `GET /health`

### Metrics
(TODO: Implement Prometheus metrics)

### Logging
Structured JSON logging via `zerolog`:
```json
{
  "level": "info",
  "method": "GetConfig",
  "status": "OK",
  "duration_ms": 12,
  "timestamp": "2025-11-16T06:00:00Z"
}
```

## Service Integration

### AccountManager
- Uses feature flags for gradual rollouts (KYC providers, auth methods)
- Reads configs for rate limits, session timeouts

### TradingEngine
- Feature flags for order types, risk controls
- Service registry for health monitoring

### RiskEngine
- Config for risk thresholds, liquidation parameters
- Service registry for dependency tracking

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE.md](LICENSE.md) file for details.

## Related Documentation

| Document | Description |
|----------|-------------|
| [CONTRIBUTING.md](CONTRIBUTING.md) | Contribution guidelines |
| [SECURITY.md](SECURITY.md) | Security policy and vulnerability reporting |
| [CHANGELOG.md](CHANGELOG.md) | Version history and release notes |
| [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | Community guidelines |
