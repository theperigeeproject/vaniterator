#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

if [[ ! -x ./vaniterator ]]; then
    echo "vaniterator binary not found; run ./build.sh first" >&2
    exit 1
fi

exec ./vaniterator "$@"
