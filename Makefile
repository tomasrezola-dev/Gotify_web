.PHONY: generate clean up

generate:
	@docker run --rm -u "$(shell id -u):$(shell id -g)" -v "$(shell pwd):/src" -w /src ghcr.io/a-h/templ:latest generate >/dev/null

up: generate
	@docker compose run --rm --no-deps webserver go build -buildvcs=false ./...
	@echo "Aplicacion en http://localhost:8080 (Ctrl+C para terminar y limpiar)"
	@trap 'docker compose down -v' EXIT; docker compose up webserver

clean:
	@rm views/*.go 2>/dev/null || true