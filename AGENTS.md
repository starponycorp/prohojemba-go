Operational guide for AI agent.

## Stack

Backend: Go 1.27.4, gorilla/mux - http router
Storage: PostgreSQL, driver jackc/pgx/v5
TempStorage: Redis, go-redis/redis (Auth tokens and cache data)

## Repo map

* main.go - entry point
* docs/api - markdown files with api description
* internal/<package_name> - internal packages

## Code style

* don't write long functions > 40 lines
* write tests for all new functions, use default testing package
* add comments for complex logic
* add api description for http handlers in /docs/api