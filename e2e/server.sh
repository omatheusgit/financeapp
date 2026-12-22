#!/usr/bin/env bash
# Start a throwaway app instance (empty SQLite in a temp dir) for the browser tests.
# Needs `npm run build` (dist/) and the server binary (E2E_BINARY, default ./ezbookkeeping).
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
binary="${E2E_BINARY:-$root/ezbookkeeping}"
data="$(mktemp -d)"
mkdir -p "$data/storage" "$data/log"

export EBK_SERVER_HTTP_PORT="${E2E_PORT:-18090}"
export EBK_SERVER_STATIC_ROOT_PATH="$root/dist"
export EBK_DATABASE_DB_PATH="$data/ezbookkeeping.db"
export EBK_STORAGE_LOCAL_FILESYSTEM_PATH="$data/storage"
export EBK_LOG_LOG_PATH="$data/log/ezbookkeeping.log"
export EBK_SECURITY_SECRET_KEY="e2e-only-key-not-a-secret-000000000000"
# No calls to external rate providers: runs must not depend on the internet.
export EBK_EXCHANGE_RATES_DATA_SOURCE="user_custom"

cd "$root"
exec "$binary" --conf-path "$root/conf/ezbookkeeping.ini" server run
