#!/usr/bin/env bash
# Build from the checked-out frontend and backend. No registry push.
set -euo pipefail
cd "$(dirname "$0")"
platforms="linux/amd64,linux/386,linux/arm64/v8,linux/arm/v7,linux/arm/v6"
docker buildx build --platform "$platforms" --progress=plain . 2>&1 | tee docker-build-test.log
