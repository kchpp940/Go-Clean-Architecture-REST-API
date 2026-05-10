#!/bin/bash

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
GIT_HOOKS_DIR="$PROJECT_ROOT/.git/hooks"
CUSTOM_HOOKS_DIR="$SCRIPT_DIR/hooks"

echo "=============================================="
echo "Setting up Git hooks..."
echo "=============================================="
echo ""

if [ ! -d "$GIT_HOOKS_DIR" ]; then
  echo "❌ Git hooks directory not found: $GIT_HOOKS_DIR"
  exit 1
fi

echo "Project root: $PROJECT_ROOT"
echo "Custom hooks directory: $CUSTOM_HOOKS_DIR"
echo "Git hooks directory: $GIT_HOOKS_DIR"
echo ""

for hook_file in "$CUSTOM_HOOKS_DIR"/*; do
  if [ -f "$hook_file" ]; then
    hook_name=$(basename "$hook_file")
    target="$GIT_HOOKS_DIR/$hook_name"
    
    if [ -f "$target" ]; then
      if [ -L "$target" ]; then
        current_target=$(readlink "$target")
        if [ "$current_target" = "$hook_file" ]; then
          echo "✅ Hook already installed: $hook_name"
          continue
        else
          echo "⚠️  Overwriting existing symlink for: $hook_name"
          rm "$target"
        fi
      else
        backup="$target.backup.$(date +%Y%m%d%H%M%S)"
        echo "⚠️  Backing up existing hook to: $backup"
        mv "$target" "$backup"
      fi
    fi
    
    chmod +x "$hook_file"
    ln -s "$hook_file" "$target"
    
    if [ $? -eq 0 ]; then
      echo "✅ Installed hook: $hook_name"
    else
      echo "❌ Failed to install hook: $hook_name"
    fi
  fi
done

echo ""
echo "=============================================="
echo "✅ Git hooks setup complete!"
echo "=============================================="
echo ""
echo "The following hooks are now active:"
for hook in "$CUSTOM_HOOKS_DIR"/*; do
  if [ -f "$hook" ]; then
    echo "  - $(basename "$hook")"
  fi
done
echo ""
