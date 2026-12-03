#!/bin/sh
set -e

REPO_ROOT=$(git rev-parse --show-toplevel)
HOOK_DIR="$REPO_ROOT/.git/hooks"

if [ ! -d "$HOOK_DIR" ]; then
    echo "No .git/hooks directory found. Run 'git init' from the repository root first."
    exit 1
fi

cp "$REPO_ROOT/apps/api/scripts/git-hooks/pre-commit" "$HOOK_DIR/pre-commit"
chmod +x "$HOOK_DIR/pre-commit"
echo "Installed pre-commit hook at $HOOK_DIR/pre-commit"
