#!/bin/sh
set -e

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

(cd frontend && npm ci && npm run build)

echo "Backend"

mkdir -p web/html
rm -fr web/html/*
cp -R frontend/dist/* web/html/

. "$ROOT/build-tags.sh"
TAGS=$(tags_for test)
LDFLAGS=$(ldflags_for test)

go build -ldflags "$LDFLAGS" -tags "$TAGS" -o xS-SUI main.go
