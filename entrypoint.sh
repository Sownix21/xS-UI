#!/bin/sh
set -e

XSUI_UID="${XSUI_UID-${SUI_UID:-}}"
XSUI_GID="${XSUI_GID-${SUI_GID:-}}"
DB_FOLDER="${XSUI_DB_FOLDER-${SUI_DB_FOLDER:-/app/db}}"
DB_FOLDER="${DB_FOLDER:-/app/db}"
DB_PATH="${DB_FOLDER}/xS-SUI.db"

if [ -f "$DB_PATH" ] || [ -f "$DB_FOLDER/s-ui.db" ]; then
	./xS-SUI migrate
fi

# Run unprivileged when the operator asks for it.
#
# The default stays root because a TUN inbound needs CAP_NET_ADMIN in the
# process's permitted set and a panel port below 1024 needs
# CAP_NET_BIND_SERVICE; neither survives dropping to an ordinary user, so
# making this the default would break those deployments with no warning.
#
# With XSUI_UID set, the data directory is handed over first -- it is normally a
# volume owned by root, and a panel that cannot write its own database is worse
# than one running with more privilege than it needs.
if [ -n "$XSUI_UID" ]; then
	XSUI_GID="${XSUI_GID:-$XSUI_UID}"
	if [ "$(id -u)" != "0" ]; then
		echo "entrypoint: XSUI_UID is set but this container is not running as root; ignoring" >&2
	else
		mkdir -p "$DB_FOLDER"
		chown -R "${XSUI_UID}:${XSUI_GID}" "$DB_FOLDER" /app/xS-SUI /app/libcronet.so 2>/dev/null || true
		echo "entrypoint: dropping to uid ${XSUI_UID}:${XSUI_GID}"
		exec su-exec "${XSUI_UID}:${XSUI_GID}" ./xS-SUI
	fi
fi

exec ./xS-SUI
