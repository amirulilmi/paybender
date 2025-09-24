#!/bin/bash

# Seeding Script for Golang DevLab Boilerplate
# This script provides a convenient wrapper around the seeder command

set -euo pipefail

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
SEEDER_CMD="$PROJECT_ROOT/bin/seeder"
CONFIG_PATH="$PROJECT_ROOT/configs"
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

Database seeding script for Golang DevLab Boilerplate

COMMANDS:
    seed [SEEDERS...]       Run all seeders or specific seeders
    reset                   Reset database and run all seeders
    status                  Show seeding status
    list                    List available seeders
    build                   Build the seeder binary
    help                    Show this help message

OPTIONS:
    -e, --env ENV           Environment (development, testing, staging, production)
                            Default: $DEFAULT_ENV
    -c, --config PATH       Path to configuration files
                            Default: $CONFIG_PATH
    -u, --database-url URL  Database URL (overrides config)
    -v, --verbose           Enable verbose logging
    -f, --force             Force operation (skip confirmations)
    -h, --help              Show this help message

AVAILABLE SEEDERS:
    users                   Seed user accounts
    roles                   Seed user roles
    permissions             Seed permissions
    audit_logs              Seed audit log entries
    sessions                Seed user sessions
    all                     Run all available seeders

EXAMPLES:
    $0 seed                         # Run all seeders
    $0 seed users roles             # Run specific seeders
    $0 reset                        # Reset and seed all data
    $0 status                       # Show seeding status
    $0 list                         # List available seeders
    $0 -e testing seed users        # Seed users in testing environment
    $0 --verbose seed all           # Run all seeders with verbose output
    $0 --force reset                # Force reset without confirmation

ENVIRONMENT VARIABLES:
    SEED_ENV                Environment (overrides -e flag)
    SEED_CONFIG             Config path (overrides -c flag)
    DATABASE_URL            Database URL (overrides -u flag)
    SEED_VERBOSE            Enable verbose mode (1 or true)

EOF
}

# Parse command line arguments
parse_args() {
    ENV="${SEED_ENV:-$DEFAULT_ENV}"
    CONFIG="${SEED_CONFIG:-$CONFIG_PATH}"
    DATABASE_URL="${DATABASE_URL:-}"
    VERBOSE="${SEED_VERBOSE:-false}"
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
            seed|reset|status|list|build|help)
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

    # Warn about production seeding
    if [[ "$ENV" == "production" ]] && [[ "$FORCE" != "true" ]]; then
        log_warning "You are about to seed data in PRODUCTION environment!"
        log_warning "This operation may overwrite existing data."
        read -p "Are you sure you want to continue? (yes/no): " -r
        if [[ ! $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
            log_info "Operation cancelled by user"
            exit 0
        fi
    fi
}

# Build seeder binary if needed
build_seeder_binary() {
    if [[ ! -f "$SEEDER_CMD" ]] || [[ "$PROJECT_ROOT/cmd/seeder/main.go" -nt "$SEEDER_CMD" ]]; then
        log_info "Building seeder binary..."
        
        # Create bin directory if it doesn't exist
        mkdir -p "$PROJECT_ROOT/bin"
        
        # Build the seeder command
        cd "$PROJECT_ROOT"
        if ! go build -o "$SEEDER_CMD" "./cmd/seeder"; then
            log_error "Failed to build seeder binary"
            exit 1
        fi
        
        log_success "Seeder binary built successfully"
    fi
}

# Execute seeder command
execute_seeder() {
    local cmd_args=()
    
    # Add common flags
    cmd_args+=("--config-path" "$CONFIG")
    cmd_args+=("--env" "$ENV")
    
    if [[ "$VERBOSE" == "true" ]]; then
        cmd_args+=("--verbose")
    fi
    
    if [[ -n "$DATABASE_URL" ]]; then
        cmd_args+=("--database-url" "$DATABASE_URL")
    fi
    
    # Add command-specific arguments
    case "$COMMAND" in
        seed)
            cmd_args+=("--command" "seed")
            if [[ ${#ARGS[@]} -gt 0 ]]; then
                # Join seeders with comma
                local seeders
                seeders=$(IFS=','; echo "${ARGS[*]}")
                cmd_args+=("--seeders" "$seeders")
            fi
            ;;
        reset)
            if [[ "$FORCE" != "true" ]]; then
                log_warning "Reset will delete all existing data and re-seed the database!"
                read -p "Are you sure you want to continue? (yes/no): " -r
                if [[ ! $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
                    log_info "Operation cancelled by user"
                    exit 0
                fi
            fi
            cmd_args+=("--command" "reset")
            ;;
        status)
            cmd_args+=("--command" "status")
            ;;
        list)
            cmd_args+=("--command" "list")
            ;;
        *)
            log_error "Unknown command: $COMMAND"
            exit 1
            ;;
    esac
    
    # Execute the seeder command
    log_info "Executing seeder command: $COMMAND"
    if [[ "$VERBOSE" == "true" ]]; then
        log_info "Command: $SEEDER_CMD ${cmd_args[*]}"
    fi
    
    if ! "$SEEDER_CMD" "${cmd_args[@]}"; then
        log_error "Seeder command failed"
        exit 1
    fi
    
    log_success "Seeder command completed successfully"
}

# Handle build command separately
handle_build_command() {
    log_info "Building seeder binary..."
    
    # Create bin directory if it doesn't exist
    mkdir -p "$PROJECT_ROOT/bin"
    
    # Build the seeder command
    cd "$PROJECT_ROOT"
    if ! go build -o "$SEEDER_CMD" "./cmd/seeder"; then
        log_error "Failed to build seeder binary"
        exit 1
    fi
    
    log_success "Seeder binary built successfully at: $SEEDER_CMD"
}

# Handle help command
handle_help_command() {
    show_usage
}

# Quick seed function for common development workflow
quick_seed() {
    log_info "Running quick development seed..."
    
    # Build binary if needed
    build_seeder_binary
    
    # Run essential seeders for development
    local essential_seeders=("roles" "permissions" "users")
    
    for seeder in "${essential_seeders[@]}"; do
        log_info "Seeding $seeder..."
        if ! "$SEEDER_CMD" --config-path "$CONFIG" --env "$ENV" --command "seed" --seeders "$seeder"; then
            log_error "Failed to seed $seeder"
            exit 1
        fi
    done
    
    log_success "Quick development seed completed"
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
    build_seeder_binary
    
    # Execute the seeder command
    execute_seeder
}

# Check if script is being sourced or executed
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    # Script is being executed directly
    main "$@"
else
    # Script is being sourced, make functions available
    log_info "Seeder script functions loaded. Available commands: seed, reset, status, list, build, quick_seed"
fi