# Course Registration API

## Overview

Course Registration API is a Go REST API for managing students, classes, and class enrollment.


## Tech Stack
The API uses Chi for HTTP routing and middleware, PostgreSQL for persistence, pgx for connection pooling, SQLC-generated queries for type-safe database access, and Goose for schema migrations. Unit tests cover the HTTP handlers and service layer, while Docker Compose provides a complete local stack containing PostgreSQL, a one-time migration job, and the API.

## Quick Run

Docker and Docker Compose are the only prerequisites for the quickest local setup.

```sh
cp .env.example .env
docker compose up --build
```

Compose starts PostgreSQL, waits for it to become healthy, applies all database migrations, and then starts the API at `http://localhost:8080`. Confirm that it is ready with:

```sh
curl http://localhost:8080/health
```

The response should be `all good!`. The primary resources are available at `/students` and `/classes`; enrollment is managed through `/students/{student_id}/classes/` and `/students/{student_id}/classes/drop`. To stop the stack, press `Ctrl+C` and run `docker compose down`. Add `--volumes` if you also want to remove the local PostgreSQL data volume.

Run the automated test suite separately with:

```sh
go test ./...
```

## API Endpoints

| Route name | Description |
| --- | --- |
| `GET /health` | Checks whether the API is running. |
| `GET /students` | Lists students with optional name filtering and pagination. |
| `POST /students` | Creates a student record. |
| `GET /students/{student_id}` | Retrieves a student by ID. |
| `DELETE /students/{student_id}` | Deletes a student by ID. |
| `GET /students/{student_id}/classes` | Lists the classes in which a student is enrolled. |
| `GET /classes` | Lists classes with optional name filtering and pagination. |
| `POST /classes` | Creates a class. |
| `GET /classes/{class_id}` | Retrieves a class by ID. |
| `DELETE /classes/{class_id}` | Deletes a class by ID. |
| `POST /students/{student_id}/classes/` | Enrolls a student in one or more classes. |
| `POST /students/{student_id}/classes/drop` | Drops one or more classes for a student. |

## API Architecture

```mermaid
flowchart TD
    Handler[HTTP handler] -->|depends on| Service[Service interface]
    Service -->|implemented by| Svc[svc]
    Svc -->|depends on| Querier[repo.Querier]
    Querier -->|implemented by| Repository[SQLC-generated repository]
```

The API follows a clean, layered architecture. HTTP handlers own transport concerns such as routing, request validation, and response encoding, then call service interfaces that contain the business rules. Concrete services depend on the `repo.Querier` abstraction rather than a database implementation, and SQLC-generated PostgreSQL queries satisfy that interface. Dependencies are assembled when the router is mounted, keeping each layer loosely coupled, independently testable, and replaceable without requiring callers to know its implementation details.
