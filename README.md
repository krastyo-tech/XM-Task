# Company Microservice

A production-ready Go microservice for managing companies with REST API, JWT authentication, PostgreSQL persistence, and Kafka event streaming.

## Quick Start

### 1. Start all services with Docker Compose

```bash
docker compose up --build -d
```

This starts:
- **PostgreSQL** on port `5432`
- **Kafka** (with Zookeeper) on port `9092`
- **Application** on port `8080`

### 2. Run locally (development)

Start external services only:

```bash
docker compose up postgres kafka zookeeper -d
```

Build and run the application:

```bash
make run
```

Or with environment variables:

```bash
DB_HOST=localhost DB_PORT=5432 JWT_SECRET=my-secret go run ./cmd/server
```

## API Endpoints

| Method | Path              | Auth Required | Description      |
|--------|-------------------|---------------|------------------|
| GET    | `/health`         | No            | Health check     |
| POST   | `/auth/login`     | No            | Get JWT token    |
| POST   | `/companies/`     | Yes           | Create company   |
| GET    | `/companies/{id}` | No            | Get company      |
| PATCH  | `/companies/{id}` | Yes           | Patch company    |
| DELETE | `/companies/{id}` | Yes           | Delete company   |

## Usage Examples

### Authenticate

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin"}'
```

Response:

```json
{"token": "eyJhbGciOiJIUzI1NiIs..."}
```

### Create a Company

```bash
curl -X POST http://localhost:8080/companies/ \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "name": "Acme Corp",
    "description": "A sample corporation",
    "amount_of_employees": 250,
    "registered": true,
    "type": "Corporations"
  }'
```

### Get a Company

```bash
curl http://localhost:8080/companies/<company-id>
```

### Patch a Company

```bash
curl -X PATCH http://localhost:8080/companies/<company-id> \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "description": "Updated description",
    "amount_of_employees": 300
  }'
```

### Delete a Company

```bash
curl -X DELETE http://localhost:8080/companies/<company-id> \
  -H "Authorization: Bearer <token>"
```

## Company Types

Valid values for the `type` field:
- `Corporations`
- `NonProfit`
- `Cooperative`
- `Sole Proprietorship`

## Configuration

Configuration is loaded from `config.yaml` with environment variable overrides:

| Env Variable    | Config Path       | Default                         |
|-----------------|-------------------|---------------------------------|
| `SERVER_PORT`   | `server.port`     | `8080`                          |
| `DB_HOST`       | `database.host`   | `localhost`                     |
| `DB_PORT`       | `database.port`   | `5432`                          |
| `DB_USER`       | `database.user`   | `postgres`                      |
| `DB_PASSWORD`   | `database.password`| `postgres`                     |
| `DB_NAME`       | `database.dbname` | `companydb`                     |
| `DB_SSLMODE`    | `database.sslmode`| `disable`                       |
| `KAFKA_BROKERS` | `kafka.brokers`   | `localhost:9092`                |
| `KAFKA_TOPIC`   | `kafka.topic`     | `company-events`                |
| `KAFKA_ENABLED` | `kafka.enabled`   | `true`                          |
| `JWT_SECRET`    | `jwt.secret`      | `change-me-in-production`       |

## Events

On each mutating operation (Create, Patch, Delete), an event is produced to Kafka:

| Event Type        | Trigger          |
|-------------------|------------------|
| `company.created` | Company created  |
| `company.updated` | Company patched  |
| `company.deleted` | Company deleted  |

Event payload structure:

```json
{
  "type": "company.created",
  "timestamp": "2024-01-01T00:00:00Z",
  "data": { ... }
}
```

## Testing

### Unit Tests

```bash
make test-unit
```

### Integration Tests

Requires Docker for the test database:

```bash
make test-integration
```

### All Tests

```bash
make test
```

## Linting

```bash
make lint
```
