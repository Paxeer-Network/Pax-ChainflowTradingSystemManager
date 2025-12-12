#!/bin/bash

# =============================================================================
# SystemManager Migration Script
# =============================================================================
# Simple migration runner using psql
# =============================================================================

set -e

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Check DATABASE_URL
if [ -z "$DATABASE_URL" ]; then
    echo "❌ ERROR: DATABASE_URL not set"
    exit 1
fi

# Get command
COMMAND=${1:-help}

case $COMMAND in
    up)
        echo "🚀 Running migrations up..."
        for file in migrations/*.up.sql; do
            echo "  📄 Applying $(basename $file)..."
            psql "$DATABASE_URL" < "$file"
        done
        echo "✅ All migrations completed successfully"
        ;;
        
    down)
        echo "⏪ Rolling back last migration..."
        # Find the highest numbered migration
        LAST_MIGRATION=$(ls migrations/*.down.sql | sort -r | head -n 1)
        if [ -z "$LAST_MIGRATION" ]; then
            echo "❌ No migrations to rollback"
            exit 1
        fi
        echo "  📄 Rolling back $(basename $LAST_MIGRATION)..."
        psql "$DATABASE_URL" < "$LAST_MIGRATION"
        echo "✅ Rollback completed"
        ;;
        
    reset)
        echo "⚠️  WARNING: This will drop all tables and re-run migrations"
        read -p "Are you sure? (yes/no): " -r
        if [[ ! $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
            echo "Aborted"
            exit 0
        fi
        
        echo "🗑️  Dropping tables..."
        for file in $(ls migrations/*.down.sql | sort -r); do
            echo "  📄 Applying $(basename $file)..."
            psql "$DATABASE_URL" < "$file" 2>/dev/null || true
        done
        
        echo "🚀 Re-running migrations..."
        for file in migrations/*.up.sql; do
            echo "  📄 Applying $(basename $file)..."
            psql "$DATABASE_URL" < "$file"
        done
        echo "✅ Reset completed"
        ;;
        
    status)
        echo "📊 Database Tables:"
        psql "$DATABASE_URL" -c "\dt"
        echo ""
        echo "📊 Custom Types:"
        psql "$DATABASE_URL" -c "\dT"
        ;;
        
    help|*)
        echo "ChainFlow-v2 SystemManager Migration Tool"
        echo ""
        echo "Usage:"
        echo "  ./scripts/migrate.sh up        Run all pending migrations"
        echo "  ./scripts/migrate.sh down      Rollback the last migration"
        echo "  ./scripts/migrate.sh reset     Drop all and re-run migrations"
        echo "  ./scripts/migrate.sh status    Show database status"
        echo ""
        echo "Environment Variables:"
        echo "  DATABASE_URL                   PostgreSQL connection string (required)"
        echo ""
        ;;
esac
