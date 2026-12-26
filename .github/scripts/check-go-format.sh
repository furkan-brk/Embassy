#!/usr/bin/env bash
set -euo pipefail

if [[ -z "$(git ls-files 'services/**/*.go' | head -n 1)" ]]; then
  echo "No Go files found."
  exit 0
fi

unformatted="$(git ls-files -z 'services/**/*.go' | xargs -0 gofmt -l)"
if [[ -n "$unformatted" ]]; then
  echo "Go files need gofmt:"
  echo "$unformatted"
  exit 1
fi

echo "Go format check passed."
