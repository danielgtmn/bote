.PHONY: test test-services lint okf

# go vet and the tests with the race detector (memory and SQLite; the
# Postgres and Mailpit tests skip unless the servers run, see test-services).
test:
	go vet ./... && go test -race ./...

# The tests with Postgres and Mailpit running (scripts/test-services.sh), so
# the outbox runs on Postgres too and the mail channel talks to a real SMTP
# server. Needs Docker. This is what CI runs.
test-services:
	@eval "$$(scripts/test-services.sh start)" && go vet ./... && go test -race -count=1 ./...; \
	status=$$?; scripts/test-services.sh stop; exit $$status

lint:
	shellcheck scripts/*.sh && scripts/commit-type_test.sh && go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12

# The knowledge bundle in .okf/ (Open Knowledge Format), see AGENTS.md.
okf:
	uv run .claude/skills/okf-validate/scripts/okf_validate.py .okf --strict
