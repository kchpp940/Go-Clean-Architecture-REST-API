#!/bin/bash

set -e

unset GOROOT

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

MOCK_DIRS=(
    "$PROJECT_ROOT/internal/auth"
    "$PROJECT_ROOT/internal/news"
    "$PROJECT_ROOT/internal/comments"
    "$PROJECT_ROOT/internal/session"
)

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}       Mock Generation Script           ${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

export PATH=$PATH:$(go env GOPATH)/bin

if ! command -v mockgen &> /dev/null; then
    echo -e "${YELLOW}Warning: mockgen not found in PATH${NC}"
    echo -e "${YELLOW}Installing mockgen...${NC}"
    go install github.com/golang/mock/mockgen@v1.4.4
    echo ""
fi

echo -e "mockgen version: $(mockgen -version 2>/dev/null || echo "unknown")"
echo ""

for dir in "${MOCK_DIRS[@]}"; do
    if [ ! -d "$dir" ]; then
        echo -e "${YELLOW}Warning: Directory not found: $dir${NC}"
        continue
    fi

    module_name=$(basename "$dir")
    echo -e "${GREEN}Generating mocks for module: $module_name${NC}"
    echo -e "  Directory: $dir"

    relative_dir="./${dir#$PROJECT_ROOT/}"
    go generate "$relative_dir/..."

    mock_subdir="$dir/mock"
    if [ -d "$mock_subdir" ]; then
        mock_count=$(find "$mock_subdir" -name "*_mock.go" -type f | wc -l | tr -d ' ')
        echo -e "  Generated $mock_count mock file(s)"
    fi

    echo ""
done

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Mock generation completed successfully!${NC}"
echo -e "${GREEN}========================================${NC}"
