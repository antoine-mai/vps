#!/bin/bash
set -euo pipefail

# Determine the commit message, or use a default one.
MSG="${1:-System update $(date '+%Y-%m-%d %H:%M')}"

echo "Staging all changes..."
git add .

if ! git diff --cached --quiet; then
  echo "Creating commit with message: $MSG"
  git commit -m "$MSG"
else
  echo "No local changes to commit."
fi

echo "Syncing latest changes from origin/main..."
git pull --no-rebase --no-edit --autostash origin main

echo "Pushing code..."
git push

echo "Push completed!"
