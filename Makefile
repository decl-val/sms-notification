COMPOSE_FILES=docker-compose.yml
COMPOSE_PROFILES=
COMPOSE_COMMAND=docker-compose

ifeq (, $(shell which $(COMPOSE_COMMAND)))
	COMPOSE_COMMAND=docker compose
	ifeq (, $(shell which $(COMPOSE_COMMAND)))
		$(error "No docker compose in path, consider installing docker on your machine.")
	endif
endif

env:
	@[ -e ./.env ] || cp -v ./.env.example ./.env

up:
	$(COMPOSE_COMMAND) -f $(COMPOSE_FILES) up -d
down:
	$(COMPOSE_COMMAND) -f $(COMPOSE_FILES) down --remove-orphans
postgres-shell:
	$(COMPOSE_COMMAND) -f $(COMPOSE_FILES) exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DATABASE)

redis-shell:
	$(COMPOSE_COMMAND) -f $(COMPOSE_FILES) exec -u 0 redis redis-cli