.DEFAULT_GOAL := help

ENV_FILE ?= .env
COMPOSE_FILES := -f backend/docker/docker-compose.yaml
ifeq ($(PROXY),1)
COMPOSE_FILES += -f backend/docker/docker-compose.proxy.yaml
endif
COMPOSE ?= docker compose --project-directory . $(COMPOSE_FILES) --env-file "$(ENV_FILE)"
GO ?= go
NPM ?= npm
GOOSE ?= goose
MIGRATIONS := backend/internal/repository/migrations

.PHONY: help up down build ps logs config migrate migrate-status migrate-create gen-oapi test typecheck deps dev-web dev-api

help:
	@echo "up / down / build - run, stop, or build the Docker stack"
	@echo "PROXY=1 - attach the web service to the shared Nginx network"
	@echo "ps / logs / config - inspect status, follow logs, or validate Compose"
	@echo "migrate / migrate-status - apply or inspect Docker database migrations"
	@echo "migrate-create NAME=example - create a SQL migration (local goose)"
	@echo "gen-oapi / test / typecheck - generate API code, run Go tests, check TypeScript"
	@echo "deps / dev-web / dev-api - install client dependencies or run locally"

up:
	$(COMPOSE) up --build -d --wait

down:
	$(COMPOSE) down

build:
	$(COMPOSE) build

ps:
	$(COMPOSE) ps -a

logs:
	$(COMPOSE) logs -f $(SERVICE)

config:
	$(COMPOSE) config --quiet

migrate:
	$(COMPOSE) run --rm --build migrate up

migrate-status:
	$(COMPOSE) run --rm --build migrate status

migrate-create:
ifndef NAME
	$(error Usage: make migrate-create NAME=example)
endif
	$(GOOSE) -s -dir $(MIGRATIONS) create "$(NAME)" sql

gen-oapi:
	cd backend && $(GO) run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0 -config api/oapi-codegen.yaml api/openapi.yaml
	cd clients && $(NPM) run gen:api

test:
	cd backend && $(GO) test ./...

typecheck:
	cd clients && $(NPM) run typecheck

deps:
	cd clients && $(NPM) ci

dev-web:
	cd clients && $(NPM) run dev

dev-api:
	cd backend && $(GO) run ./cmd
