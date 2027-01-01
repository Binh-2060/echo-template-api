.PHONY: setup run

# First run after cloning. Safe to repeat: it keeps an existing .env and key.
setup: .env keys/jwt_private.pem
	docker compose -f devtools/docker-compose.yaml up -d --wait

run:
	go run ./cmd/api

.env:
	cp .env.example .env

keys/jwt_private.pem:
	mkdir -p keys
	umask 077 && openssl genrsa -out $@ 2048
