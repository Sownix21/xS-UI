#!/bin/sh
# Cache the shared modules and just this target's large native library.
# go mod download resolves each module at the version pinned in go.mod.
set -eu
case "${1:-}" in
    docker) library="linux_${GOARCH:?}" ;;
    release) library="linux_${GOARCH:?}_musl" ;;
    test) library="" ;;
    *) echo "Expected docker, release or test" >&2; exit 2 ;;
esac
prefix=github.com/sagernet/cronet-go/lib/
modules=$(awk -v prefix="$prefix" '$2 ~ /^v[0-9]/ && index($1, prefix) != 1 {print $1}' go.mod)
[ -n "$modules" ] || exit 1
# Module paths in go.mod are whitespace-free. Avoid pathname expansion.
set -f
set -- $modules
if [ -n "$library" ]; then
    set -- "$@" "$prefix$library"
fi
export GOPROXY="${GOPROXY:-https://proxy.golang.org|direct}"
# Stop a stalled direct fallback from holding the runner indefinitely.
export GIT_HTTP_LOW_SPEED_LIMIT=1024 GIT_HTTP_LOW_SPEED_TIME=60
for delay in 0 5 15; do
    sleep "$delay"
    if go mod download "$@"; then exit 0; fi
done
echo "Failed to download the pinned Go dependencies" >&2
exit 1
