#!/bin/bash

# Migration Script for Golang DevLab Boilerplate
# This script provides a convenient wrapper around the migration command

set -euo pipefail

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
MIGRATION_CMD="$PROJECT_ROOT/bin/migration"
CONFIG_PATH="$PROJECT_ROOT/configs"
MIGRATIONS_PATH="$PROJECT_ROOT/migrations"
DEFAULT_ENV="development"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
}

# Show usage information
show_usage() {
    cat << EOF
Usage: $0 [OPTIONS] COMMAND [ARGS]

Migration management script for Golang DevLab Boilerplate

COMMANDS:
    up [N]              Apply all pending migrations or N migrations
    down [N]            Rollback N migrations (default: 1)
    status              Show migration status
    create NAME         Create a new migration file
    force VERSION       Force set migration version (use with caution)
    drop                Drop all tables and reset migration state
    goto VERSION        Migrate to specific version
    build               Build the migration binary
    help                Show this help message

OPTIONS:
    -e, --env ENV       Environment (development, testing, staging, production)
                        Default: $DEFAULT_ENV
    -c, --config PATH   Path to configuration files
                        Default: $CONFIG_PATH
    -m, --migrations PATH Path to migrations directory
                        Default: $MIGRATIONS_PATH
    -u, --database-url URL Database URL (overrides config)
    -v, --verbose       Enable verbose logging
    -f, --force         Force operation (skip confirmations)
    -h, --help          Show this help message

EXAMPLES:
    $0 up                           # Apply all pending migrations
    $0 up 3                         # Apply next 3 migrations
    $0 down                         # Rollback 1 migration
    $0 down 2                       # Rollback 2 migrations
    $0 status                       # Show current migration status
    $0 create add_users_table       # Create new migration
    $0 -e production up             # Apply migrations in production
    $0 --verbose status             # Show detailed migration status
    $0 force 20240101000000         # Force set to specific version
    $0 goto 20240101000000          # Migrate to specific version

ENVIRONMENT VARIABLES:
    MIGRATE_ENV         Environment (overrides -e flag)
    MIGRATE_CONFIG      Config path (overrides -c flag)
    MIGRATE_MIGRATIONS  Migrations path (overrides -m flag)
    DATABASE_URL        Database URL (overrides -u flag)
    MIGRATE_VERBOSE     Enable verbose mode (1 or true)

EOF
}

# Parse command line arguments
parse_args() {
    ENV="${MIGRATE_ENV:-$DEFAULT_ENV}"
    CONFIG="${MIGRATE_CONFIG:-$CONFIG_PATH}"
    MIGRATIONS="${MIGRATE_MIGRATIONS:-$MIGRATIONS_PATH}"
    DATABASE_URL="${DATABASE_URL:-}"
    VERBOSE="${MIGRATE_VERBOSE:-false}"
    FORCE="false"
    COMMAND=""
    ARGS=()

    while [[ $# -gt 0 ]]; do
        case $1 in
            -e|--env)
                ENV="$2"
                shift 2
                ;;
            -c|--config)
                CONFIG="$2"
                shift 2
                ;;
            -m|--migrations)
                MIGRATIONS="$2"
                shift 2
                ;;
            -u|--database-url)
                DATABASE_URL="$2"
                shift 2
                ;;
            -v|--verbose)
                VERBOSE="true"
                shift
                ;;
            -f|--force)
                FORCE="true"
                shift
                ;;
            -h|--help)
                show_usage
                exit 0
                ;;
            up|down|status|create|force|drop|goto|build|help)
                COMMAND="$1"
                shift
                ARGS=("$@")
                break
                ;;
            -*)
                log_error "Unknown option: $1"
                show_usage
                exit 1
                ;;
            *)
                log_error "Unknown command: $1"
                show_usage
                exit 1
                ;;
        esac
    done

    if [[ -z "$COMMAND" ]]; then
        log_error "No command specified"
        show_usage
        exit 1
    fi
}

# Validate environment
validate_environment() {
    # Check if environment is valid
    case "$ENV" in
        development|testing|staging|production)
            ;;
        *)
            log_error "Invalid environment: $ENV"
            log_error "Valid environments: development, testing, staging, production"
            exit 1
            ;;
    esac

    # Check if config file exists
    if [[ ! -f "$CONFIG/$ENV.yaml" ]]; then
        log_error "Configuration file not found: $CONFIG/$ENV.yaml"
        exit 1
    fi

    # Check if migrations directory exists
    if [[ ! -d "$MIGRATIONS" ]]; then
        log_warning "Migrations directory not found: $MIGRATIONS"
        log_info "Creating migrations directory..."
        mkdir -p "$MIGRATIONS"
    fi
}

# Build migration binary if needed
build_migration_binary() {
    if [[ ! -f "$MIGRATION_CMD" ]] || [[ "$PROJECT_ROOT/cmd/migration/main.go" -nt "$MIGRATION_CMD" ]]; then
        log_info "Building migration binary..."
        
        # Create bin directory if it doesn't exist
        mkdir -p "$PROJECT_ROOT/bin"
        
        # Build the migration command
        cd "$PROJECT_ROOT"
        if ! go build -o "$MIGRATION_CMD" "./cmd/migration"; then
            log_error "Failed to build migration binary"
            exit 1
        fi
        
        log_success "Migration binary built successfully"
    fi
}

# Execute migration command
execute_migration() {
    local cmd_args=()
    
    # Add common flags
    cmd_args+=("--config-path" "$CONFIG")
    cmd_args+=("--migrations-path" "$MIGRATIONS")
    cmd_args+=("--env" "$ENV")
    
    if [[ "$VERBOSE" == "true" ]]; then
        cmd_args+=("--verbose")
    fi
    
    if [[ -n "$DATABASE_URL" ]]; then
        cmd_args+=("--database-url" "$DATABASE_URL")
    fi
    
    # Add command-specific arguments
    case "$COMMAND" in
        up)
            cmd_args+=("--command" "up")
            if [[ ${#ARGS[@]} -gt 0 ]]; then
                cmd_args+=("--steps" "${ARGS[0]}")
            fi
            ;;
        down)
            cmd_args+=("--command" "down")
            if [[ ${#ARGS[@]} -gt 0 ]]; then
                cmd_args+=("--steps" "${ARGS[0]}")
            else
                cmd_args+=("--steps" "1")
            fi
            ;;
        status)
            cmd_args+=("--command" "status")
            ;;
        create)
            if [[ ${#ARGS[@]} -eq 0 ]]; then
                log_error "Migration name is required for create command"
                exit 1
            fi
            cmd_args+=("--command" "create")
            cmd_args+=("--name" "${ARGS[0]}")
            ;;
        force)
            if [[ ${#ARGS[@]} -eq 0 ]]; then
                log_error "Version is required for force command"
                exit 1
            fi
            if [[ "$FORCE" != "true" ]]; then
                log_error "Force command requires --force flag for safety"
                exit 1
            fi
            cmd_args+=("--command" "force")
            cmd_args+=("--version" "${ARGS[0]}")
            ;;
        drop)
            if [[ "$FORCE" != "true" ]]; then
                log_error "Drop command requires --force flag for safety"
                exit 1
            fi
            cmd_args+=("--command" "drop")
            ;;
        goto)
            if [[ ${#ARGS[@]} -eq 0 ]]; then
                log_error "Version is required for goto command"
                exit 1
            fi
            cmd_args+=("--command" "goto")
            cmd_args+=("--version" "${ARGS[0]}")
            ;;
        *)
            log_error "Unknown command: $COMMAND"
            exit 1
            ;;
    esac
    
    # Execute the migration command
    log_info "Executing migration command: $COMMAND"
    if [[ "$VERBOSE" == "true" ]]; then
        log_info "Command: $MIGRATION_CMD ${cmd_args[*]}"
    fi
    
    if ! "$MIGRATION_CMD" "${cmd_args[@]}"; then
        log_error "Migration command failed"
        exit 1
    fi
    
    log_success "Migration command completed successfully"
}

# Handle build command separately
handle_build_command() {
    log_info "Building migration binary..."
    
    # Create bin directory if it doesn't exist
    mkdir -p "$PROJECT_ROOT/bin"
    
    # Build the migration command
    cd "$PROJECT_ROOT"
    if ! go build -o "$MIGRATION_CMD" "./cmd/migration"; then
        log_error "Failed to build migration binary"
        exit 1
    fi
    
    log_success "Migration binary built successfully at: $MIGRATION_CMD"
}

# Handle help command
handle_help_command() {
    show_usage
}

# Cleanup function
cleanup() {
    # Add any cleanup logic here if needed
    :
}

# Set up signal handlers
trap cleanup EXIT INT TERM

# Main execution
main() {
    parse_args "$@"
    
    # Handle special commands that don't need validation
    case "$COMMAND" in
        build)
            handle_build_command
            exit 0
            ;;
        help)
            handle_help_command
            exit 0
            ;;
    esac
    
    # Validate environment and build binary for other commands
    validate_environment
    build_migration_binary
    
    # Execute the migration command
    execute_migration
}

# Run main function with all arguments
main "$@"