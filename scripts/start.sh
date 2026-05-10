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

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

log_success() {
    echo -e "${GREEN}${BOLD}[SUCCESS]${NC}${GREEN} $1${NC}"
}

check_dependencies() {
    log_info "Checking dependencies..."
    
    if ! command -v docker &> /dev/null; then
        log_error "Docker is not installed. Please install Docker first."
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null; then
        if ! docker compose version &> /dev/null; then
            log_error "Docker Compose is not installed. Please install Docker Compose first."
            exit 1
        fi
    fi
    
    log_success "All dependencies are installed."
}

setup_env_file() {
    if [ -f "$PROJECT_ROOT/.env" ]; then
        log_info ".env file already exists, skipping setup."
        return
    fi
    
    if [ -f "$PROJECT_ROOT/.env.example" ]; then
        log_info "Creating .env file from .env.example..."
        cp "$PROJECT_ROOT/.env.example" "$PROJECT_ROOT/.env"
        log_success ".env file created."
    else
        log_warn ".env.example file not found. Using default configuration."
    fi
}

start_services() {
    log_info "Starting all services with Docker Compose..."
    
    if command -v docker-compose &> /dev/null; then
        docker-compose up -d --build
    else
        docker compose up -d --build
    fi
    
    log_success "All services started."
}

wait_for_health_checks() {
    log_info "Waiting for services to be healthy..."
    
    declare -A container_names
    container_names["postgresql"]="api_postgresql"
    container_names["redis"]="api_redis"
    container_names["api"]="api_server"
    container_names["minio"]="myminio"
    
    services=("postgresql" "redis" "minio" "api")
    timeout=180
    interval=5
    
    for service in "${services[@]}"; do
        elapsed=0
        log_info "Checking health of $service..."
        
        container_name="${container_names[$service]}"
        
        while [ $elapsed -lt $timeout ]; do
            container_status=$(docker inspect --format='{{.State.Health.Status}}' "$container_name" 2>/dev/null || echo "unknown")
            
            if [ "$container_status" = "healthy" ]; then
                log_success "$service is healthy!"
                break
            fi
            
            if [ "$container_status" = "unhealthy" ]; then
                log_error "$service is unhealthy. Check logs with: docker logs $container_name"
                exit 1
            fi
            
            sleep $interval
            elapsed=$((elapsed + interval))
            echo -n "."
        done
        
        if [ $elapsed -ge $timeout ]; then
            log_error "Timeout waiting for $service to become healthy."
            exit 1
        fi
    done
    
    log_success "All services are healthy!"
}

print_service_info() {
    log_info "Service Information:"
    echo ""
    echo "========================================"
    echo -e "${BOLD}API Server:${NC}"
    echo "  - API:          http://localhost:5000"
    echo "  - Swagger UI:  http://localhost:5000/swagger/index.html"
    echo "  - Pprof:       http://localhost:5555"
    echo "  - Metrics:      http://localhost:7070"
    echo ""
    echo -e "${BOLD}PostgreSQL:${NC}"
    echo "  - Host:         localhost:5432"
    echo "  - Database:     auth_db"
    echo "  - User:         postgres"
    echo ""
    echo -e "${BOLD}Redis:${NC}"
    echo "  - Host:         localhost:6379"
    echo ""
    echo -e "${BOLD}MinIO:${NC}"
    echo "  - S3:           http://localhost:9000"
    echo "  - Console:      http://localhost:9001"
    echo "========================================"
    echo ""
}

main() {
    echo ""
    echo "========================================"
    echo "  Go Clean Architecture REST API"
    echo "  One-Click Development Environment"
    echo "========================================"
    echo ""
    
    check_dependencies
    setup_env_file
    start_services
    wait_for_health_checks
    print_service_info
    
    log_success "Environment is ready! 🚀"
    echo ""
    log_info "To stop services, run: ./scripts/stop.sh"
    echo ""
}

main "$@"
