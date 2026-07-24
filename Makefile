.PHONY: up down build logs test

up:
	docker compose up --build -d

down:
	docker compose down -v

build:
	docker compose build
	
rebuild-api:
	docker compose up --build --force-recreate -d part-api
logs:
	docker compose logs -f

test:
	go test -v ./...