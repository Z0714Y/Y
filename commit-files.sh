#!/usr/bin/env bash
set -Eeuo pipefail

message="${1:?Commit message prefix is required}"
repo="${2:-.}"

mapfile -d '' -t files < <(
  git -C "$repo" diff --cached --no-renames --name-only -z | LC_ALL=C sort -z
)

for file in "${files[@]}"; do
  git -C "$repo" commit -m "$message: $file" -- "$file"
done
