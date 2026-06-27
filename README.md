# Blog Reaction Service

Blog Reaction Service is a microservice developed by me as part of an organization's backend ecosystem.

The service is responsible for handling reactions to blog posts. It provides gRPC methods for adding reactions, deleting reactions, and getting the reaction count for a specific post.

## Project Structure

- `cmd/`                - application entry point
- `internal/`           - internal application logic
- `migrations/`         - database migrations
- `protos/`             - Protocol Buffers contracts
- `Dockerfile`          - Docker build configuration
- `docker-compose.yml`  - Docker Compose configuration
- `.env.example`        - example environment configuration

## gRPC API

The service provides the following gRPC methods:

- `AddReaction`
- `DeleteReaction`
- `GetReactionsCount`

## Running Tests

The functionality of the project can be checked by running the tests:

```bash
go test ./...
```

## Running with Docker Compose

Create the external Docker network if it does not exist:

```bash
docker network create services-network
```

Then start the service:

```bash
docker compose up --build
```

## Purpose

This project was created as a backend microservice for processing reactions in a blog platform. It demonstrates working with Go, gRPC, PostgreSQL, Docker, and service-to-service communication.
