#!/bin/bash

# =============================================================================
# PayBender Backend - Comprehensive Test Runner Script
# =============================================================================
# Description: Production-ready test runner with coverage, benchmarks, and reporting
# Author: PayBender Development Team
# Version: 1.0.0
# =============================================================================

set -euo pipefail

# =============================================================================
# CONFIGURATION AND CONSTANTS
# =============================================================================

# Script metadata
readonly SCRIPT_NAME="$(basename "$0")"
readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
readonly TIMESTAMP="$(date +%Y%m%d_%H%M%S)"

# Test configuration
readonly TEST_CONFIG_FILE="${PROJECT_ROOT}/tests/testdata/config/test.yaml"
readonly TEST_SEED_FILE="${PROJECT_ROOT}/tests/testdata/seeds/test_seed.sql"
readonly COVERAGE_DIR="${PROJECT_ROOT}/coverage"
readonly REPORTS_DIR="${PROJECT_ROOT}/test-reports"
readonly LOGS_DIR="${PROJECT_ROOT}/logs/tests"

# Coverage thresholds
readonly MIN_COVERAGE_TOTAL=80
readonly MIN_COVERAGE_PACKAGE=70
readonly MIN_COVERAGE_FUNCTION=75

# Test timeouts (in seconds)
readonly UNIT_TEST_TIMEOUT=300
readonly INTEGRATION_TEST_TIMEOUT=600
readonly E2E_TEST_TIMEOUT=900
readonly BENCHMARK_TIMEOUT=1200

# Colors for output
readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly PURPLE='\033[0;35m'
readonly CYAN='\033[0;36m'
readonly WHITE='\033[1;37m'
readonly NC='\033[0m' # No Color

# Test categories
declare -a TEST_CATEGORIES=(
    "unit"
    "integration"
    "e2e"
    "benchmark"
)

# =============================================================================
# UTILITY FUNCTIONS
# =============================================================================

# Print colored output
print_color() {
    local color="$1"
    local message="$2"
    echo -e "${color}${message}${NC}"
}

# Print section header
print_header() {
    local title="$1"
    local length=${#title}
    local padding=$((80 - length))
    local left_padding=$((padding / 2))
    local right_padding=$((padding - left_padding))
    
    echo
    print_color "$CYAN" "$(printf '=%.0s' {1..80})"
    print_color "$WHITE" "$(printf '%*s%s%*s' $left_padding '' "$title" $right_padding '')"
    print_color "$CYAN" "$(printf '=%.0s' {1..80})"
    echo
}

# Print step info
print_step() {
    local step="$1"
    local description="$2"
    print_color "$BLUE" "[STEP $step] $description"
}

# Print success message
print_success() {
    local message="$1"
    print_color "$GREEN" "✓ $message"
}

# Print warning message
print_warning() {
    local message="$1"
    print_color "$YELLOW" "⚠ $message"
}

# Print error message
print_error() {
    local message="$1"
    print_color "$RED" "✗ $message"
}

# Print info message
print_info() {
    local message="$1"
    print_color "$PURPLE" "ℹ $message"
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Create directory if it doesn't exist
ensure_directory() {
    local dir="$1"
    if [[ ! -d "$dir" ]]; then
        mkdir -p "$dir"
        print_info "Created directory: $dir"
    fi
}

# Get timestamp for logging
get_timestamp() {
    date '+%Y-%m-%d %H:%M:%S'
}

# Log message to file
log_message() {
    local level="$1"
    local message="$2"
    local log_file="${LOGS_DIR}/test_runner_${TIMESTAMP}.log"
    
    ensure_directory "$LOGS_DIR"
    echo "[$(get_timestamp)] [$level] $message" >> "$log_file"
}

# =============================================================================
# VALIDATION FUNCTIONS
# =============================================================================

# Validate environment
validate_environment() {
    print_step "1" "Validating environment"
    
    # Check required commands
    local required_commands=("go" "git" "make")
    for cmd in "${required_commands[@]}"; do
        if ! command_exists "$cmd"; then
            print_error "Required command not found: $cmd"
            exit 1
        fi
    done
    
    # Check Go version
    local go_version
    go_version=$(go version | awk '{print $3}' | sed 's/go//')
    local required_version="1.21.0"
    
    if ! printf '%s\n%s\n' "$required_version" "$go_version" | sort -V -C; then
        print_error "Go version $go_version is below required version $required_version"
        exit 1
    fi
    
    # Check project structure
    local required_dirs=("internal" "cmd" "pkg" "tests" "configs")
    for dir in "${required_dirs[@]}"; do
        if [[ ! -d "${PROJECT_ROOT}/$dir" ]]; then
            print_error "Required directory not found: $dir"
            exit 1
        fi
    done
    
    # Check test configuration
    if [[ ! -f "$TEST_CONFIG_FILE" ]]; then
        print_error "Test configuration file not found: $TEST_CONFIG_FILE"
        exit 1
    fi
    
    print_success "Environment validation completed"
    log_message "INFO" "Environment validation completed successfully"
}

# Validate test dependencies
validate_test_dependencies() {
    print_step "2" "Validating test dependencies"
    
    cd "$PROJECT_ROOT"
    
    # Check if go.mod exists
    if [[ ! -f "go.mod" ]]; then
        print_error "go.mod file not found"
        exit 1
    fi
    
    # Download dependencies
    print_info "Downloading Go dependencies..."
    if ! go mod download; then
        print_error "Failed to download Go dependencies"
        exit 1
    fi
    
    # Verify dependencies
    print_info "Verifying Go dependencies..."
    if ! go mod verify; then
        print_error "Go dependency verification failed"
        exit 1
    fi
    
    # Tidy dependencies
    print_info "Tidying Go dependencies..."
    if ! go mod tidy; then
        print_error "Failed to tidy Go dependencies"
        exit 1
    fi
    
    print_success "Test dependencies validated"
    log_message "INFO" "Test dependencies validated successfully"
}

# =============================================================================
# DATABASE FUNCTIONS
# =============================================================================

# Setup test database
setup_test_database() {
    print_step "3" "Setting up test database"
    
    # Check if database setup is needed
    if [[ -z "${SKIP_DB_SETUP:-}" ]]; then
        print_info "Setting up test database..."
        
        # Run database migrations
        if [[ -f "${PROJECT_ROOT}/Makefile" ]]; then
            if make -C "$PROJECT_ROOT" migrate-test >/dev/null 2>&1; then
                print_success "Database migrations completed"
            else
                print_warning "Database migrations failed or not available"
            fi
        fi
        
        # Seed test data
        if [[ -f "$TEST_SEED_FILE" ]]; then
            print_info "Seeding test data..."
            if make -C "$PROJECT_ROOT" seed-test >/dev/null 2>&1; then
                print_success "Test data seeded successfully"
            else
                print_warning "Test data seeding failed or not available"
            fi
        fi
    else
        print_info "Skipping database setup (SKIP_DB_SETUP is set)"
    fi
    
    log_message "INFO" "Test database setup completed"
}

# Cleanup test database
cleanup_test_database() {
    if [[ -z "${SKIP_DB_CLEANUP:-}" ]]; then
        print_info "Cleaning up test database..."
        
        if [[ -f "${PROJECT_ROOT}/Makefile" ]]; then
            if make -C "$PROJECT_ROOT" clean-test-db >/dev/null 2>&1; then
                print_success "Test database cleaned up"
            else
                print_warning "Test database cleanup failed or not available"
            fi
        fi
    fi
}

# =============================================================================
# TEST EXECUTION FUNCTIONS
# =============================================================================

# Run unit tests
run_unit_tests() {
    print_step "4" "Running unit tests"
    
    local test_pattern="./tests/unit/..."
    local coverage_file="${COVERAGE_DIR}/unit_coverage.out"
    local report_file="${REPORTS_DIR}/unit_test_report.json"
    
    ensure_directory "$COVERAGE_DIR"
    ensure_directory "$REPORTS_DIR"
    
    print_info "Executing unit tests with coverage..."
    
    local test_cmd=(
        "go" "test"
        "-v"
        "-race"
        "-timeout" "${UNIT_TEST_TIMEOUT}s"
        "-coverprofile=$coverage_file"
        "-covermode=atomic"
        "-json"
        "$test_pattern"
    )
    
    if "${test_cmd[@]}" > "$report_file" 2>&1; then
        print_success "Unit tests completed successfully"
        
        # Generate coverage report
        if [[ -f "$coverage_file" ]]; then
            local coverage_percent
            coverage_percent=$(go tool cover -func="$coverage_file" | grep total | awk '{print $3}' | sed 's/%//')
            
            if (( $(echo "$coverage_percent >= $MIN_COVERAGE_TOTAL" | bc -l) )); then
                print_success "Unit test coverage: ${coverage_percent}% (meets minimum ${MIN_COVERAGE_TOTAL}%)"
            else
                print_warning "Unit test coverage: ${coverage_percent}% (below minimum ${MIN_COVERAGE_TOTAL}%)"
            fi
        fi
    else
        print_error "Unit tests failed"
        return 1
    fi
    
    log_message "INFO" "Unit tests completed"
}

# Run integration tests
run_integration_tests() {
    print_step "5" "Running integration tests"
    
    local test_pattern="./tests/integration/..."
    local coverage_file="${COVERAGE_DIR}/integration_coverage.out"
    local report_file="${REPORTS_DIR}/integration_test_report.json"
    
    print_info "Executing integration tests..."
    
    local test_cmd=(
        "go" "test"
        "-v"
        "-race"
        "-timeout" "${INTEGRATION_TEST_TIMEOUT}s"
        "-coverprofile=$coverage_file"
        "-covermode=atomic"
        "-json"
        "-tags=integration"
        "$test_pattern"
    )
    
    if "${test_cmd[@]}" > "$report_file" 2>&1; then
        print_success "Integration tests completed successfully"
    else
        print_error "Integration tests failed"
        return 1
    fi
    
    log_message "INFO" "Integration tests completed"
}

# Run end-to-end tests
run_e2e_tests() {
    print_step "6" "Running end-to-end tests"
    
    local test_pattern="./tests/e2e/..."
    local report_file="${REPORTS_DIR}/e2e_test_report.json"
    
    print_info "Executing end-to-end tests..."
    
    local test_cmd=(
        "go" "test"
        "-v"
        "-timeout" "${E2E_TEST_TIMEOUT}s"
        "-json"
        "-tags=e2e"
        "$test_pattern"
    )
    
    if "${test_cmd[@]}" > "$report_file" 2>&1; then
        print_success "End-to-end tests completed successfully"
    else
        print_error "End-to-end tests failed"
        return 1
    fi
    
    log_message "INFO" "End-to-end tests completed"
}

# Run benchmark tests
run_benchmark_tests() {
    print_step "7" "Running benchmark tests"
    
    local test_pattern="./tests/benchmark/..."
    local report_file="${REPORTS_DIR}/benchmark_report.txt"
    
    print_info "Executing benchmark tests..."
    
    local benchmark_cmd=(
        "go" "test"
        "-v"
        "-bench=."
        "-benchmem"
        "-timeout" "${BENCHMARK_TIMEOUT}s"
        "-cpu=1,2,4"
        "-count=3"
        "$test_pattern"
    )
    
    if "${benchmark_cmd[@]}" > "$report_file" 2>&1; then
        print_success "Benchmark tests completed successfully"
        
        # Display benchmark summary
        if [[ -f "$report_file" ]]; then
            print_info "Benchmark results saved to: $report_file"
            
            # Extract key metrics
            local benchmark_count
            benchmark_count=$(grep -c "^Benchmark" "$report_file" || echo "0")
            print_info "Total benchmarks executed: $benchmark_count"
        fi
    else
        print_error "Benchmark tests failed"
        return 1
    fi
    
    log_message "INFO" "Benchmark tests completed"
}

# =============================================================================
# COVERAGE AND REPORTING FUNCTIONS
# =============================================================================

# Generate combined coverage report
generate_coverage_report() {
    print_step "8" "Generating coverage reports"
    
    local combined_coverage="${COVERAGE_DIR}/combined_coverage.out"
    local html_report="${COVERAGE_DIR}/coverage.html"
    
    # Combine coverage files
    print_info "Combining coverage reports..."
    
    # Create combined coverage file
    echo "mode: atomic" > "$combined_coverage"
    
    # Merge coverage files
    for coverage_file in "${COVERAGE_DIR}"/*_coverage.out; do
        if [[ -f "$coverage_file" ]]; then
            tail -n +2 "$coverage_file" >> "$combined_coverage"
        fi
    done
    
    # Generate HTML report
    if [[ -f "$combined_coverage" ]]; then
        print_info "Generating HTML coverage report..."
        
        if go tool cover -html="$combined_coverage" -o "$html_report"; then
            print_success "HTML coverage report generated: $html_report"
        else
            print_warning "Failed to generate HTML coverage report"
        fi
        
        # Calculate total coverage
        local total_coverage
        total_coverage=$(go tool cover -func="$combined_coverage" | grep total | awk '{print $3}' | sed 's/%//')
        
        if [[ -n "$total_coverage" ]]; then
            if (( $(echo "$total_coverage >= $MIN_COVERAGE_TOTAL" | bc -l) )); then
                print_success "Total coverage: ${total_coverage}% (meets minimum ${MIN_COVERAGE_TOTAL}%)"
            else
                print_warning "Total coverage: ${total_coverage}% (below minimum ${MIN_COVERAGE_TOTAL}%)"
                return 1
            fi
        fi
    fi
    
    log_message "INFO" "Coverage reports generated"
}

# Generate test summary report
generate_test_summary() {
    print_step "9" "Generating test summary"
    
    local summary_file="${REPORTS_DIR}/test_summary_${TIMESTAMP}.json"
    local summary_text="${REPORTS_DIR}/test_summary_${TIMESTAMP}.txt"
    
    print_info "Generating test summary report..."
    
    # Create JSON summary
    cat > "$summary_file" << EOF
{
  "timestamp": "$(date -Iseconds)",
  "project": "paybender-backend",
  "test_run_id": "${TIMESTAMP}",
  "environment": {
    "go_version": "$(go version | awk '{print $3}')",
    "os": "$(uname -s)",
    "arch": "$(uname -m)"
  },
  "test_results": {
    "unit_tests": {
      "executed": true,
      "report_file": "unit_test_report.json"
    },
    "integration_tests": {
      "executed": true,
      "report_file": "integration_test_report.json"
    },
    "e2e_tests": {
      "executed": true,
      "report_file": "e2e_test_report.json"
    },
    "benchmark_tests": {
      "executed": true,
      "report_file": "benchmark_report.txt"
    }
  },
  "coverage": {
    "combined_report": "combined_coverage.out",
    "html_report": "coverage.html"
  }
}
EOF
    
    # Create text summary
    cat > "$summary_text" << EOF
PayBender Backend - Test Execution Summary
==========================================

Test Run ID: ${TIMESTAMP}
Timestamp: $(date)
Go Version: $(go version | awk '{print $3}')
Operating System: $(uname -s) $(uname -m)

Test Categories Executed:
- Unit Tests: ✓
- Integration Tests: ✓
- End-to-End Tests: ✓
- Benchmark Tests: ✓

Reports Generated:
- Coverage Report: ${COVERAGE_DIR}/coverage.html
- Test Summary: ${summary_file}
- Benchmark Results: ${REPORTS_DIR}/benchmark_report.txt

For detailed results, check individual report files in: ${REPORTS_DIR}
EOF
    
    print_success "Test summary generated: $summary_file"
    print_info "Text summary available at: $summary_text"
    
    log_message "INFO" "Test summary generated"
}

# =============================================================================
# CLEANUP FUNCTIONS
# =============================================================================

# Cleanup function
cleanup() {
    print_info "Performing cleanup..."
    
    # Cleanup test database
    cleanup_test_database
    
    # Remove temporary files
    if [[ -d "${PROJECT_ROOT}/tmp" ]]; then
        find "${PROJECT_ROOT}/tmp" -name "test_*" -type f -mtime +7 -delete 2>/dev/null || true
    fi
    
    print_success "Cleanup completed"
    log_message "INFO" "Cleanup completed"
}

# =============================================================================
# SIGNAL HANDLERS
# =============================================================================

# Handle script interruption
handle_interrupt() {
    print_warning "Test execution interrupted"
    cleanup
    exit 130
}

# Handle script termination
handle_termination() {
    print_warning "Test execution terminated"
    cleanup
    exit 143
}

# Set up signal handlers
trap handle_interrupt SIGINT
trap handle_termination SIGTERM

# =============================================================================
# MAIN EXECUTION FUNCTIONS
# =============================================================================

# Display usage information
show_usage() {
    cat << EOF
Usage: $SCRIPT_NAME [OPTIONS] [TEST_CATEGORIES]

Description:
  Comprehensive test runner for PayBender Backend with coverage reporting,
  benchmarking, and detailed test execution.

Options:
  -h, --help              Show this help message
  -v, --verbose           Enable verbose output
  -c, --coverage-only     Generate coverage reports only
  -b, --benchmark-only    Run benchmark tests only
  -s, --skip-db-setup     Skip database setup
  -k, --skip-db-cleanup   Skip database cleanup
  -p, --parallel          Run tests in parallel (where supported)
  -t, --timeout SECONDS   Set custom timeout for tests
  --min-coverage PERCENT  Set minimum coverage threshold (default: $MIN_COVERAGE_TOTAL)

Test Categories:
  unit                    Run unit tests only
  integration            Run integration tests only
  e2e                    Run end-to-end tests only
  benchmark              Run benchmark tests only
  all                    Run all test categories (default)

Examples:
  $SCRIPT_NAME                           # Run all tests
  $SCRIPT_NAME unit integration          # Run unit and integration tests
  $SCRIPT_NAME -b                        # Run benchmark tests only
  $SCRIPT_NAME -c                        # Generate coverage reports only
  $SCRIPT_NAME --skip-db-setup unit      # Run unit tests without DB setup

Environment Variables:
  SKIP_DB_SETUP          Skip database setup if set
  SKIP_DB_CLEANUP        Skip database cleanup if set
  TEST_TIMEOUT           Override default test timeout
  MIN_COVERAGE           Override minimum coverage threshold
  VERBOSE                Enable verbose output if set

EOF
}

# Parse command line arguments
parse_arguments() {
    local categories_to_run=()
    local coverage_only=false
    local benchmark_only=false
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_usage
                exit 0
                ;;
            -v|--verbose)
                export VERBOSE=1
                shift
                ;;
            -c|--coverage-only)
                coverage_only=true
                shift
                ;;
            -b|--benchmark-only)
                benchmark_only=true
                shift
                ;;
            -s|--skip-db-setup)
                export SKIP_DB_SETUP=1
                shift
                ;;
            -k|--skip-db-cleanup)
                export SKIP_DB_CLEANUP=1
                shift
                ;;
            -p|--parallel)
                export PARALLEL_TESTS=1
                shift
                ;;
            -t|--timeout)
                if [[ -n "${2:-}" ]]; then
                    export TEST_TIMEOUT="$2"
                    shift 2
                else
                    print_error "--timeout requires a value"
                    exit 1
                fi
                ;;
            --min-coverage)
                if [[ -n "${2:-}" ]]; then
                    export MIN_COVERAGE="$2"
                    shift 2
                else
                    print_error "--min-coverage requires a value"
                    exit 1
                fi
                ;;
            unit|integration|e2e|benchmark|all)
                categories_to_run+=("$1")
                shift
                ;;
            -*)
                print_error "Unknown option: $1"
                show_usage
                exit 1
                ;;
            *)
                print_error "Unknown argument: $1"
                show_usage
                exit 1
                ;;
        esac
    done
    
    # Set default categories if none specified
    if [[ ${#categories_to_run[@]} -eq 0 ]]; then
        if [[ "$coverage_only" == true ]]; then
            categories_to_run=("coverage")
        elif [[ "$benchmark_only" == true ]]; then
            categories_to_run=("benchmark")
        else
            categories_to_run=("all")
        fi
    fi
    
    # Export categories for use in other functions
    export TEST_CATEGORIES_TO_RUN="${categories_to_run[*]}"
}

# Execute selected test categories
execute_tests() {
    local categories=(${TEST_CATEGORIES_TO_RUN})
    local failed_tests=()
    
    for category in "${categories[@]}"; do
        case "$category" in
            "unit")
                if ! run_unit_tests; then
                    failed_tests+=("unit")
                fi
                ;;
            "integration")
                if ! run_integration_tests; then
                    failed_tests+=("integration")
                fi
                ;;
            "e2e")
                if ! run_e2e_tests; then
                    failed_tests+=("e2e")
                fi
                ;;
            "benchmark")
                if ! run_benchmark_tests; then
                    failed_tests+=("benchmark")
                fi
                ;;
            "coverage")
                if ! generate_coverage_report; then
                    failed_tests+=("coverage")
                fi
                ;;
            "all")
                if ! run_unit_tests; then
                    failed_tests+=("unit")
                fi
                if ! run_integration_tests; then
                    failed_tests+=("integration")
                fi
                if ! run_e2e_tests; then
                    failed_tests+=("e2e")
                fi
                if ! run_benchmark_tests; then
                    failed_tests+=("benchmark")
                fi
                ;;
            *)
                print_error "Unknown test category: $category"
                failed_tests+=("$category")
                ;;
        esac
    done
    
    # Report failed tests
    if [[ ${#failed_tests[@]} -gt 0 ]]; then
        print_error "Failed test categories: ${failed_tests[*]}"
        return 1
    fi
    
    return 0
}

# Main execution function
main() {
    local start_time
    start_time=$(date +%s)
    
    print_header "PayBender Backend Test Runner v1.0.0"
    
    # Parse command line arguments
    parse_arguments "$@"
    
    # Log test run start
    log_message "INFO" "Test run started with categories: ${TEST_CATEGORIES_TO_RUN}"
    
    # Execute test pipeline
    local exit_code=0
    
    {
        validate_environment &&
        validate_test_dependencies &&
        setup_test_database &&
        execute_tests &&
        generate_coverage_report &&
        generate_test_summary
    } || exit_code=$?
    
    # Cleanup
    cleanup
    
    # Calculate execution time
    local end_time
    end_time=$(date +%s)
    local duration=$((end_time - start_time))
    local minutes=$((duration / 60))
    local seconds=$((duration % 60))
    
    # Final status
    if [[ $exit_code -eq 0 ]]; then
        print_header "TEST EXECUTION COMPLETED SUCCESSFULLY"
        print_success "All tests passed in ${minutes}m ${seconds}s"
        print_info "Reports available in: $REPORTS_DIR"
        print_info "Coverage reports in: $COVERAGE_DIR"
    else
        print_header "TEST EXECUTION FAILED"
        print_error "Some tests failed after ${minutes}m ${seconds}s"
        print_info "Check logs in: $LOGS_DIR"
    fi
    
    log_message "INFO" "Test run completed with exit code: $exit_code"
    
    exit $exit_code
}

# =============================================================================
# SCRIPT ENTRY POINT
# =============================================================================

# Ensure we're in the project root
cd "$PROJECT_ROOT"

# Execute main function with all arguments
main "$@"