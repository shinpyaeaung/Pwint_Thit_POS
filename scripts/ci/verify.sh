#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
export COMPOSE_FILE="$PWD/scripts/ci/compose.yaml"
export COMPOSE_PROJECT_NAME="pwint-ci-$(openssl rand -hex 10)"
export POSTGRES_PASSWORD="$(openssl rand -hex 32)"
export COMPOSE_DISABLE_ENV_FILE=1
compose=(docker compose)
if command -v docker-compose >/dev/null; then compose=(docker-compose); fi
trap '"${compose[@]}" down -v' EXIT
"${compose[@]}" up -d --wait postgres
address=$("${compose[@]}" port postgres 5432)
[[ $address =~ ^127\.0\.0\.1:[0-9]+$ ]] || exit 1
unset DATABASE_URL RUN_BROWSER_TESTS E2E_PRODUCTION TEST_DATABASE_URL
make check
export TEST_DATABASE_URL="postgres://postgres:$POSTGRES_PASSWORD@$address/postgres?sslmode=disable"
make test-integration
make test-e2e-production
python3 -B scripts/ops/test_monitor.py
