#!/bin/sh
set -e

./build.sh
XSUI_DB_FOLDER="db" XSUI_DEBUG=true exec ./xS-SUI