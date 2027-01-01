.PHONY: setup run test test-integration

# First run after cloning. Safe to repeat: it keeps an existing .env and key.
setup: .env keys/jwt_private.pem
	docker compose -f devtools/docker-compose.yaml up -d --wait

run:
	go run ./cmd/api

test:
	go test ./...

# Also runs the tests that start PostgreSQL in a container. Needs Docker.
test-integration:
	INTEGRATION_TEST=true go test -count=1 ./...

.env:
	cp .env.example .env

keys/jwt_private.pem:
	mkdir -p keys
	umask 077 && openssl genrsa -out $@ 2048
