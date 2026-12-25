# FraudShield

FraudShield is an AI-powered financial fraud detection system. Phase 1 establishes
the service boundaries and local development environment; fraud prediction and
transaction processing are intentionally not implemented.

## Architecture

- **API** — Go and Gin, organized under `cmd/api` and `internal/` by config,
  handlers, services, repository, models, and middleware responsibilities.
- **ML service** — Python and FastAPI, reserved for model training and inference.
  Scikit-learn is available for future model work; no model or prediction endpoint
  is included yet.
- **Database** — PostgreSQL. SQL migrations and seed data live in `database/`.
- **Frontend** — React with Vite, built as a static application.
- **Local orchestration** — Docker Compose starts PostgreSQL, the API, ML service,
  and frontend independently.

## Prerequisites

- Docker Engine and Docker Compose plugin
- For running services without Docker: Go 1.23+, Python 3.12+, and Node.js 20+

## Run with Docker Compose

```sh
cp .env.example .env
# Set POSTGRES_PASSWORD in .env before starting the services.
docker compose up --build
```

Compose requires `POSTGRES_PASSWORD` to be set and will not use a fallback
credential. PostgreSQL is published on loopback only. `.env` is ignored by Git;
use a secret manager for shared or deployed environments.

| Service | URL |
| --- | --- |
| React frontend | http://localhost:3000 |
| Go API liveness | http://localhost:8080/healthz |
| Go API readiness | http://localhost:8080/readyz |
| ML service liveness | http://localhost:8000/healthz |
| ML service readiness | http://localhost:8000/readyz |
| PostgreSQL | 127.0.0.1:5432 (local host only) |

The health endpoints report process/service availability only. Database and ML
connectivity checks are not part of this phase. The Compose network allows
service-to-service routing, but Phase 1 does not add application-level calls from
the API to PostgreSQL or the ML service, or from the frontend to the API.
PostgreSQL initializes the `fraudshield` schema on its first start; its data is
kept in the `postgres_data` Docker volume.

Stop the services with `docker compose down`. To also remove the local database
volume, use `docker compose down --volumes`.

## Run services independently

### Go API

```sh
go test ./...
go run ./cmd/api
```

Configuration is read from `API_PORT` (default `8080`) and `APP_ENV` (default
`development`).

### ML service

```sh
python -m venv .venv
. .venv/bin/activate
python -m pip install --require-hashes -r ml-service/requirements.txt
cd ml-service
python -m pytest
uvicorn app.main:app --reload
```

Direct dependency pins are in `ml-service/requirements.in`; the hash-verified
`requirements.txt` lock is generated with `pip-compile --generate-hashes`.

### Frontend

```sh
cd frontend
npm install
npm run dev
```

The development server prints its local URL. `npm run build` creates a
production static build in `frontend/dist`.

## Repository layout

```text
cmd/api/                 Go API entry point
internal/{config,...}/   Go application packages
ml-service/app/          FastAPI application
ml-service/{training,
  inference,models}/     Reserved ML responsibilities (no model artifacts)
ml-service/tests/        ML service tests
frontend/                React application
database/migrations/     PostgreSQL initialization/migration SQL
database/seeds/          Optional local seed data
```

Do not commit credentials, `.env` files, datasets, or trained model artifacts.
