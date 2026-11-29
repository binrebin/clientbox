#!/usr/bin/env bash
# Runs the Go tests against a throwaway Postgres, so database tests cannot skip.
set -euo pipefail
if [[ -z "${TEST_DATABASE_URL:-}" ]]; then
  name="voicecrm-test-pg-$$"
  docker run -d --rm --name "$name" -e POSTGRES_PASSWORD=test-only -p 127.0.0.1::5432 \
    --tmpfs /var/lib/postgresql/data postgis/postgis:16-3.4 -c max_connections=300 >/dev/null
  trap 'docker stop "$name" >/dev/null' EXIT
  port=$(docker port "$name" 5432/tcp | head -1 | sed 's/.*://')
  # The image restarts once during setup; TCP answers only on the final server.
  for _ in $(seq 120); do
    docker exec "$name" pg_isready -q -h 127.0.0.1 -U postgres && ready=1 && break
    sleep 0.5
  done
  [[ -n "${ready:-}" ]] || { echo "postgres did not start" >&2; exit 1; }
  export TEST_DATABASE_URL="postgres://postgres:test-only@127.0.0.1:${port}/postgres?sslmode=disable"
fi
REQUIRE_DB=true go test "$@"
