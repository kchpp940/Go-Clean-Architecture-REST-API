#!/bin/bash

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'
BOLD='\033[1m'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}${BOLD}[SUCCESS]${NC}${GREEN} $1${NC}"
}

usage() {
    echo "Usage: $0 [options]"
    echo ""
    echo "Options:"
    echo "  -v, --volumes    Remove named volumes declared in the volumes section of the Compose file and anonymous volumes"
    echo "  -h, --help       Display this help message"
    echo ""
}

main() {
    REMOVE_VOLUMES=false
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            -v|--volumes)
                REMOVE_VOLUMES=true
                shift
                ;;
            -h|--help)
                usage
                exit 0
                ;;
            *)
                echo "Unknown option: $1"
                usage
                exit 1
                ;;
        esac
    done
    
    echo ""
    echo "========================================"
    echo "  Stopping Development Environment"
    echo "========================================"
    echo ""
    
    log_info "Stopping all services..."
    
    if [ "$REMOVE_VOLUMES" = true ]; then
        log_info "Removing volumes as well..."
        if command -v docker-compose &> /dev/null; then
            docker-compose down -v
        else
            docker compose down -v
        fi
    else
        if command -v docker-compose &> /dev/null; then
            docker-compose down
        else
            docker compose down
        fi
    fi
    
    log_success "All services stopped successfully!"
    echo ""
    
    if [ "$REMOVE_VOLUMES" = true ]; then
        log_info "All data volumes have been removed."
    else
        log_info "Data volumes are preserved. To remove volumes, use: $0 -v"
    fi
    echo ""
}

main "$@"
