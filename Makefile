.PHONY: up down logs test fmt lint load

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f api processor

test:
	go test -race -cover ./...

fmt:
	gofmt -w .

lint:
	go vet ./...

load:
	docker compose run --rm k6 run /scripts/load.js
