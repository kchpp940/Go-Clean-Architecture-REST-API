#!/bin/bash

set -e

unset GOROOT

RED='\033[0;31m'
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
echo -e "${GREEN}  Mock Consistency Verification Script  ${NC}"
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

HAS_DIFF=false
TOTAL_MOCKS=0
UPDATED_MOCKS=0

for dir in "${MOCK_DIRS[@]}"; do
    if [ ! -d "$dir" ]; then
        echo -e "${YELLOW}Warning: Directory not found: $dir${NC}"
        continue
    fi

    mock_subdir="$dir/mock"

    if [ ! -d "$mock_subdir" ]; then
        echo -e "${YELLOW}Warning: Mock directory not found: $mock_subdir${NC}"
        continue
    fi

    module_name=$(basename "$dir")
    echo -e "${GREEN}Checking module: $module_name${NC}"
    echo -e "  Directory: $dir"

    original_mocks=$(find "$mock_subdir" -name "*_mock.go" -type f | sort)
    mock_count=$(echo "$original_mocks" | grep -c . || echo 0)
    TOTAL_MOCKS=$((TOTAL_MOCKS + mock_count))

    if [ -z "$original_mocks" ]; then
        echo -e "${YELLOW}  Warning: No mock files found in $mock_subdir${NC}"
        echo ""
        continue
    fi

    echo -e "  Found $mock_count mock file(s)"

    temp_dir=$(mktemp -d)
    trap 'rm -rf "$temp_dir"' EXIT

    for mock_file in $original_mocks; do
        cp "$mock_file" "$temp_dir/"
    done

    relative_dir="./${dir#$PROJECT_ROOT/}"
    go generate "$relative_dir/..."

    regenerated_mocks=$(find "$mock_subdir" -name "*_mock.go" -type f | sort)

    if [ "$original_mocks" != "$regenerated_mocks" ]; then
        echo -e "${RED}  ERROR: Mock file list mismatch${NC}"
        echo -e "  Original files:"
        echo "$original_mocks" | while read f; do echo "    - $(basename "$f")"; done
        echo -e "  Regenerated files:"
        echo "$regenerated_mocks" | while read f; do echo "    - $(basename "$f")"; done
        HAS_DIFF=true

        for mock_file in $original_mocks; do
            base_name=$(basename "$mock_file")
            cp "$temp_dir/$base_name" "$mock_file"
        done

        echo ""
        continue
    fi

    module_has_diff=false
    for mock_file in $original_mocks; do
        base_name=$(basename "$mock_file")
        original="$temp_dir/$base_name"
        regenerated="$mock_file"

        if ! diff -q "$original" "$regenerated" > /dev/null 2>&1; then
            echo -e "${RED}  ✗ OUT OF DATE: $base_name${NC}"
            echo ""
            echo -e "  Differences:"
            diff -u "$original" "$regenerated" | sed 's/^/  /' || true
            echo ""
            module_has_diff=true
            HAS_DIFF=true
            UPDATED_MOCKS=$((UPDATED_MOCKS + 1))
        else
            echo -e "${GREEN}  ✓ UP TO DATE: $base_name${NC}"
        fi
    done

    for mock_file in $original_mocks; do
        base_name=$(basename "$mock_file")
        cp "$temp_dir/$base_name" "$mock_file"
    done

    if [ "$module_has_diff" = false ]; then
        echo -e "${GREEN}  All $mock_count mock file(s) are up to date${NC}"
    fi

    echo ""
done

echo -e "${GREEN}========================================${NC}"
echo -e "Verification Summary:"
echo -e "  Total mock files checked: $TOTAL_MOCKS"
echo -e "  Files needing update: $UPDATED_MOCKS"
echo -e "${GREEN}========================================${NC}"
echo ""

if [ "$HAS_DIFF" = true ]; then
    echo -e "${RED}ERROR: Some mock files are out of date!${NC}"
    echo ""
    echo "To fix this, run one of the following commands:"
    echo "  make mock-generate"
    echo "  or"
    echo "  go generate ./internal/auth/... ./internal/news/... ./internal/comments/... ./internal/session/..."
    echo ""
    echo "This will regenerate all mock files to match the current interface signatures."
    exit 1
else
    echo -e "${GREEN}SUCCESS: All mock files are up to date!${NC}"
    echo ""
    exit 0
fi
