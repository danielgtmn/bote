#!/usr/bin/env bash
# Starts or stops the servers the full test run uses: Postgres (for the
# outbox on Postgres) and Mailpit (a mail catcher, for the mail channel
# against a real SMTP server). Needs Docker.
#
#   eval "$(scripts/test-services.sh start)"   # prints the env variables to set
#   scripts/test-services.sh stop
#
# Ports and container names can be changed if they clash with something
# running already: BOTE_PG_PORT (55433), BOTE_MAILPIT_SMTP_PORT (51025),
# BOTE_MAILPIT_HTTP_PORT (58025), BOTE_CONTAINER_PREFIX (bote-test).
set -euo pipefail

prefix=${BOTE_CONTAINER_PREFIX:-bote-test}
pg_port=${BOTE_PG_PORT:-55433}
smtp_port=${BOTE_MAILPIT_SMTP_PORT:-51025}
http_port=${BOTE_MAILPIT_HTTP_PORT:-58025}

wait_for() {
	local what=$1
	shift
	for _ in $(seq 1 60); do
		if "$@" >/dev/null 2>&1; then
			return 0
		fi
		sleep 1
	done
	echo "$what did not start in time" >&2
	return 1
}

case "${1:-}" in
start)
	docker rm -f "$prefix-postgres" "$prefix-mailpit" >/dev/null 2>&1 || true
	docker run -d --rm --name "$prefix-postgres" -p "127.0.0.1:$pg_port:5432" \
		-e POSTGRES_HOST_AUTH_METHOD=trust postgres:18-alpine >/dev/null
	docker run -d --rm --name "$prefix-mailpit" -p "127.0.0.1:$smtp_port:1025" \
		-p "127.0.0.1:$http_port:8025" axllent/mailpit:latest >/dev/null
	wait_for Postgres docker exec "$prefix-postgres" pg_isready -U postgres
	wait_for Mailpit curl -fsS "http://127.0.0.1:$http_port/api/v1/info"
	echo "export BOTE_TEST_POSTGRES='postgres://postgres@127.0.0.1:$pg_port/postgres?sslmode=disable'"
	echo "export BOTE_TEST_MAILPIT='127.0.0.1:$smtp_port,http://127.0.0.1:$http_port'"
	;;
stop)
	docker rm -f "$prefix-postgres" "$prefix-mailpit" >/dev/null 2>&1 || true
	;;
*)
	echo "usage: $0 start|stop" >&2
	exit 2
	;;
esac
