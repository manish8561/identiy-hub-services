# Microservices Architecture

This directory contains the microservices implementation of the backend, breaking down the monolithic application into smaller, focused services.

## Architecture Overview

The application has been decomposed into the following microservices:

### 1. Auth Service (`auth-service`)

- **Port**: 8081
- **Purpose**: Handles user authentication, registration, and session management via HttpOnly cookies
- **Endpoints**:
  - `POST /api/auth/login` - User login (sets `access_token` cookie)
  - `POST /api/auth/register` - Register and send an email verification link
  - `POST /api/auth/verify-email` - Verify an email with a one-time token
  - `POST /api/auth/verification/resend` - Resend a verification email
  - `POST /api/auth/password/forgot` - Request a password reset email
  - `POST /api/auth/password/reset` - Reset a password with a one-time token
  - `POST /api/auth/password` - Change password while signed in
  - `PUT /api/auth/profile` - Update the signed-in user's name or email
  - `DELETE /api/auth/account` - Permanently delete the signed-in account (requires current password)
  - `PUT /api/auth/users/:id` - Admin-only profile and role update
  - `DELETE /api/auth/users/:id` - Admin-only customer deletion
  - `PUT /api/auth/users/:id/status` - Admin-only suspend/reactivate
  - `GET /api/auth/me` - Get current session user ID from cookie
  - `POST /api/auth/logout` - Revoke the current server-side session and clear its cookie
  - `POST /api/auth/validate` - Token validation (cookie, body, or Bearer)
  - `POST /api/auth/refresh` - Refresh session (sets new cookie)

### 2. User Service (`user-service`)

- **Port**: 8082
- **Purpose**: Manages user data and profiles
- **Endpoints** (all require `access_token` cookie or Bearer token):
  - `GET /api/users/me` - Get current user's profile
  - `GET /api/users/profile/:id` - Get user profile by ID (must match session user)
  - `GET /api/users/list` - List users (paginated; admin role required)
  - `PUT /api/users/profile/:id` - Update own profile, or any user as an admin
  - `DELETE /api/users/profile/:id` - Delete a user (admin role required)

Admin accounts must be provisioned through a trusted operational process; users cannot grant themselves the `admin` role through profile updates. Admin changes to profile and role are persisted by auth-service and synchronized to `user_db.user_profiles` through Kafka. User list and update responses omit password fields.

### 3. Notification Service (`notification-service`)

- **Port**: 8083 (internal in production)
- **Purpose**: Sends backend-triggered notifications through channel adapters; email is the first channel
- **Endpoints** (all require `access_token` cookie or Bearer token and use the authenticated user ID):
  - `GET /api/notifications/preferences` - Read the current user's email preference
  - `PUT /api/notifications/preferences` - Update it with `{"emailEnabled": true}`
  - `GET /api/notifications/history?page=1&size=20` - List the current user's delivery history
- `GET /api/notifications/in-app?size=5` - List recent in-app notifications and unread count
- `GET /api/notifications/in-app/history?page=1&size=20` - List all current-user in-app notifications with pagination, total, and unread count
- `GET /api/notifications/in-app/unread-count` - Get the unread count
- `PATCH /api/notifications/in-app/:id/read` - Mark one of the current user's notifications read
- `PUT /api/notifications/in-app/read-all` - Mark all of the current user's notifications read
- **Events**: Consumes `user.created.v1` for the registrant's welcome email and in-app notification. The event also includes active administrator IDs so each admin receives an in-app registration notice. The service consumes `account.notifications.v1` for transactional verification/reset emails and account notifications. Event IDs make delivery and notification creation idempotent on redelivery.
- **Retention**: Email delivery history expires after 90 days. A cancellable daily service job deletes in-app notifications older than six months.
- **Email configuration**: Set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, and `EMAIL_FROM` on notification-service. These values are not committed; attempted delivery without SMTP configuration is recorded as failed.

### 4. API Gateway (`api-gateway`)

- **Port**: 8080
- **Purpose**: Single entry point for all client requests, handles routing and authentication
- **Features**:
  - Request routing to appropriate services
  - CORS handling
  - Centralized Swagger/OpenAPI routing
  - Gateway-level per-IP rate limiting
  - Correlation, trace, and span ID propagation
  - Service health proxy endpoints

### 5. Shared Database

- **MongoDB**: Database-per-service model
- **Collections**: `auth_db.auth_users` and `auth_db.user_sessions` (auth-service), `user_db.user_profiles` (user-service, synced via Kafka)
- **Action tokens**: `auth_db.auth_action_tokens` stores only SHA-256 token hashes, with TTL expiry; verification links expire after 24 hours and password-reset links after 30 minutes. Tokens are single-use.
- **Notification database**: `notification_db.notification_preferences`, `notification_db.notification_records`, and `notification_db.in_app_notifications`
- The notification service checks `auth_db.auth_users` for active admins before storing a single `admin`-audience new-user alert. Only authenticated admin accounts can read it; customer welcome notifications remain private to the new user.

### Kafka delivery and recovery

The user and notification consumers retry failed event processing up to five times with exponential backoff (1, 2, 4, then 8 seconds). After the final failure they publish the original payload to their configured dead-letter topic (`KAFKA_DLQ_TOPIC`, defaulting to `user.events.user-service.dlq` or `user.events.notification-service.dlq`) with source offset and failure metadata. The source offset is committed only after successful processing or successful DLQ publication; if the DLQ is unavailable, the source event remains eligible for redelivery.

Registration stores its `user.created.v1` event alongside the new account in `auth_db.auth_users`. Auth-service periodically publishes pending events and clears the stored event only after Kafka acknowledges it, so a broker outage does not lose a successful registration's synchronization event. Publication is at-least-once; downstream consumers should continue to handle duplicate event IDs idempotently.

Successful verification, password, profile/email, and admin role/status changes publish account notifications to `account.notifications.v1`. The frontend polls recent notifications and unread count every 30 seconds while signed in; the authenticated `/notifications` page loads the full in-app history in pages. It does not use SSE or WebSockets.

## Authentication

Sessions use an **HttpOnly cookie** named `access_token` containing a JWT. The browser sends this cookie automatically on subsequent requests; the frontend does not store tokens in `localStorage`.

Each issued cookie has a corresponding `auth_db.user_sessions` document keyed by the JWT session ID (`jti`). Session documents store the user ID, creation and expiration times, and an optional revocation time; the bearer token itself is never persisted. Auth validation checks that the session is active. Logout and refresh revoke the replaced session, account deletion revokes all of the user's sessions, and MongoDB's TTL index removes expired session documents. Existing cookies issued before this change have no session ID and must sign in again after deployment.

New self-registered accounts must verify their email before signing in. Legacy accounts without the `emailVerified` field remain verified and are marked verified at auth-service startup. Password reset and email verification use expiring, single-use, hashed tokens; auth-service publishes the resulting email requests to Kafka for notification-service to send. Configure `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, and `EMAIL_FROM` on notification-service, and set `FRONTEND_URL` on auth-service to the public frontend origin so emailed links return to the correct app. User-service checks both synced account status and the active session record, so suspended/revoked sessions are rejected immediately.

| Setting         | Env var            | Default                                       |
| --------------- | ------------------ | --------------------------------------------- |
| Cookie name     | —                  | `access_token`                                |
| HttpOnly        | —                  | `true`                                        |
| SameSite        | `COOKIE_SAME_SITE` | `Lax`                                         |
| Secure          | `COOKIE_SECURE`    | `false` (set `true` in HTTPS production)      |
| Max age         | `COOKIE_MAX_AGE`   | `86400` (24 hours)                            |
| Allowed origins | `ALLOWED_ORIGINS`  | `http://localhost:4200,http://localhost:8085` |

Both auth-service and user-service must share the same `JWT_SECRET`. CORS is configured with explicit origins and `Access-Control-Allow-Credentials: true` (wildcard `*` is not used with cookies).

Auth, user, and notification services also enforce a per-client-IP token bucket on their API routes, independently of the API Gateway. Each service allows 10 requests per second with a burst of 20 per process; excess requests receive HTTP 429 with a `Retry-After` header. Limits are in-memory and therefore apply separately to each service replica. The middleware uses the first address in `X-Forwarded-For` (then `X-Real-IP`, then the connection peer); only trusted proxies should be allowed to supply those headers.

## Correlation, trace, and span propagation

The API gateway and all backend services propagate:

- `X-Correlation-ID` as the request-wide identifier.
- `X-Trace-ID` as the distributed trace identifier.
- `X-Span-ID` as the current HTTP hop.
- `X-Parent-Span-ID` as the preceding hop's span.

Correlation IDs accept 1–128 ASCII letters, digits, `.`, `_`, `:`, or `-`; otherwise a UUIDv4 is generated. Trace IDs must be 32 hexadecimal characters and are normalized to lowercase. Each HTTP hop generates a fresh 16-character hexadecimal span ID, validates the incoming span before using it as the parent, and does not trust a separate parent header.

The gateway applies this context before routing and forwards it to auth, user, and notification services. Gin routers in those services apply the same validation and span replacement for direct requests. Request and response headers are updated consistently, and CORS permits `X-Correlation-ID`, `X-Trace-ID`, and `X-Span-ID` while exposing all four tracing headers.

HTTP logging middleware records `correlation_id`, `trace_id`, `span_id`, and `parent_span_id`. Auth lifecycle events carry `trace_id` and `correlation_id` in JSON and Kafka headers. User and notification consumers log those fields and copy them to DLQ metadata, alongside original-topic, partition, offset, processing-attempt, and processing-error details.

OpenTelemetry SDK tracing is enabled for the API gateway and all Gin services. Incoming W3C `traceparent`/`tracestate` context is extracted, HTTP and Kafka spans are created, and context is injected into downstream HTTP and Kafka messages. Each service configures an OTLP/gRPC exporter to `otel-collector:4317` by default; override `OTEL_EXPORTER_OTLP_ENDPOINT` when running outside Compose. The production Compose stack uses `deploy/otel-collector.yml`; the local stack uses `deploy/observability/otel-collector.yml` to export traces to Tempo.

The production collector configuration uses its debug exporter. The local Compose stack also starts Grafana, Loki, Tempo, Alloy, Prometheus, and cAdvisor; Grafana is provisioned with data sources for Tempo, Loki, and Prometheus. Alloy collects local Docker container logs, and Prometheus scrapes cAdvisor container metrics. Application-level metrics are not exposed yet. The custom `X-*` headers and lifecycle-event trace/correlation fields remain for compatibility and application-level correlation.

## Directory Structure

```
backend/
├── auth-service/
│   ├── cmd/auth-service/main.go
│   ├── go.mod
│   ├── Dockerfile
│   └── internal/
│       ├── config/
│       ├── handlers/
│       ├── logger/          # Zap structured logging
│       ├── models/
│       ├── middleware/
│       ├── router/
│       └── services/
├── user-service/
│   ├── cmd/user-service/main.go
│   ├── go.mod
│   ├── Dockerfile
│   └── internal/
│       ├── config/
│       ├── handlers/
│       ├── logger/          # Zap structured logging
│       ├── models/
│       ├── middleware/
│       ├── router/
│       └── services/
├── notification-service/
│   ├── cmd/notification-service/main.go
│   ├── go.mod
│   ├── Dockerfile
│   └── internal/
│       ├── config/
│       ├── handlers/
│       ├── models/
│       ├── middleware/
│       ├── router/
│       └── services/
├── api-gateway/
│   ├── cmd/
│   │   └── api-gateway/
│   │       └── main.go
│   ├── go.mod
│   ├── Dockerfile
│   └── internal/
│       ├── config/
│       ├── handlers/
│       ├── logger/          # Zap structured logging
│       └── middleware/
└── README.md
```

## Getting Started

### Prerequisites

- Docker and Docker Compose
- Go 1.26 or later (for local development)
- `govulncheck` for dependency vulnerability scans (`go install golang.org/x/vuln/cmd/govulncheck@latest`)
- `jq` to format vulnerability scan results
- A running Docker daemon to run Trivy from the `aquasec/trivy` image and build the service images

### Pre-commit Checks

Install the repository Git hooks from the repository root:

```bash
./.githooks/install.sh
```

When a commit includes Go files in a backend service, the pre-commit hook checks the staged files with `gofmt`, then runs `go vet ./...` and `go test ./...` for each affected service. If formatting fails, format the file(s) with `gofmt -w <file>`, stage the result, and commit again. The hook does not rewrite files automatically. Set `SKIP_GIT_HOOKS=1` for a one-time bypass.

Run the same formatting, lint, and test checks for all backend services locally:

```bash
make -C backend lint-format
```

### Vulnerability Checks

Scan all backend services (`auth-service`, `user-service`, `notification-service`, and `api-gateway`) from the repository root before pushing. The check runs `govulncheck`, Trivy filesystem scans of each Go module, and Trivy vulnerability scans of freshly built Docker images. Trivy runs in disposable `aquasec/trivy:latest` containers using `docker run`; the image is pulled before each scan so the scanner stays current. Image scans mount the local Docker socket, the vulnerability database is cached in the `backend-trivy-cache` Docker volume, and temporary service images are removed when the scan finishes. The first scan downloads the vulnerability database.

```bash
make -C backend security-check
```

The Trivy ignore list in `backend/.trivyignore` records two scoped exceptions: `GO-2026-5932` affects OpenPGP, which these services do not import (they use `x/crypto/pbkdf2`); `GO-2026-5471` / `CVE-2026-6993` is mitigated by explicitly configuring safe 404 and 405 handlers in the API gateway, pending an upstream Kratos release with the fix. The `govulncheck` summary labels these as `NOT REACHABLE` and `MITIGATED`, respectively.

Run either scanner independently for local testing. From the repository root, run `govulncheck` across all Go services:

```bash
for service in auth-service user-service notification-service api-gateway; do
  (cd "backend/$service" && govulncheck ./...) || exit 1
done
```

Run Trivy filesystem and container image scans without `govulncheck`:

```bash
make -C backend trivy-security-check
```

To use a pinned Trivy image or a different cache volume, set `TRIVY_IMAGE` or `TRIVY_CACHE_VOLUME` when running the Make target:

```bash
TRIVY_IMAGE=aquasec/trivy:0.74.0 TRIVY_CACHE_VOLUME=custom-trivy-cache make -C backend trivy-security-check
```

The repository's pre-push hook runs the full check automatically when backend files are included in a push. Install the hook with `./.githooks/install.sh` from the repository root.

### Running the Services

1. **Start all services with Docker Compose**:

   ```bash
   cd deploy
   docker compose up --build
   ```

2. **Access the services**:
   - API Gateway: http://localhost:8080
   - Auth Service: http://localhost:8081
   - User Service: http://localhost:8082
   - MongoDB: localhost:27017

### Testing Environment

Run unit tests for every backend Go module from the repository root:

```bash
make -C backend test
```

The repository-level `test.sh` script starts the test MongoDB container and runs this same backend test target.

1. **Start test environment**:

   ```bash
   cd deploy
   docker compose -f docker-compose.test.yml up --build
   ```

2. **Access test services**:
   - API Gateway: http://localhost:8080
   - Auth Service: http://localhost:8081
   - User Service: http://localhost:8082
   - MongoDB: localhost:27017

### Development

1. **Build and run individual services**:

   ```bash
   # Auth Service
   cd auth-service
   go mod tidy
   go run ./cmd/auth-service

   # User Service
   cd user-service
   go mod tidy
   go run ./cmd/user-service

   # Notification Service
   cd notification-service
   go mod tidy
   go run ./cmd/notification-service

   # API Gateway
   cd api-gateway
   go mod tidy
   go run ./cmd/api-gateway
   ```

2. **Environment Variables**:

   ```bash
   # Auth Service
   PORT=8081
   MONGO_URI=mongodb://localhost:27017
   MONGO_DB=auth_db
   JWT_SECRET=your-secret-key
   KAFKA_BROKERS=localhost:9092
   COOKIE_SECURE=false
   COOKIE_SAME_SITE=Lax
   ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085
   LOG_LEVEL=info

   # User Service
   PORT=8082
   MONGO_URI=mongodb://localhost:27017
   MONGO_DB=user_db
   JWT_SECRET=your-secret-key
   ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085
   LOG_LEVEL=info

   # API Gateway
   PORT=8080
   AUTH_SERVICE_URL=http://localhost:8081
   USER_SERVICE_URL=http://localhost:8082
   LOG_LEVEL=info
   ```

## API Endpoints

### Authentication (via API Gateway)

Login sets an `access_token` HttpOnly cookie after email verification. Registration sends a verification email and does not create a session. Use `-c` / `-b` with curl to persist and send cookies.

```bash
# Login (saves cookie to cookies.txt)
curl -c cookies.txt -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password"}'

# Register
curl -c cookies.txt -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"user@example.com","password":"password","confirmPassword":"password"}'

# Current session
curl -b cookies.txt http://localhost:8080/api/auth/me

# Delete the account (also removes the user profile)
curl -b cookies.txt -X DELETE http://localhost:8080/api/auth/account

# Logout
curl -b cookies.txt -X POST http://localhost:8080/api/auth/logout

# Validate session (cookie sent automatically with -b)
curl -b cookies.txt -X POST http://localhost:8080/api/auth/validate

# Refresh session (sets a new cookie)
curl -b cookies.txt -c cookies.txt -X POST http://localhost:8080/api/auth/refresh
```

Legacy Bearer/body token usage is still supported for validate and refresh:

```bash
curl -X POST http://localhost:8080/api/auth/validate \
  -H "Content-Type: application/json" \
  -d '{"token":"your-jwt-token"}'
```

### User Management (via API Gateway)

```bash
# Get current user profile (requires session cookie)
curl -b cookies.txt http://localhost:8080/api/users/me

# Get user profile by ID (must match session user)
curl -b cookies.txt http://localhost:8080/api/users/profile/USER_ID

# List users (requires authentication)
curl -b cookies.txt http://localhost:8080/api/users/list
```

## Rate Limiting (API Gateway)

The API Gateway enforces a simple per-IP token bucket rate limit on proxied routes (e.g., `/api/auth/*`, `/api/users/*`). Defaults can be tuned via environment variables:

- `RATE_LIMIT_RPS`: Requests per second refill rate (float, default: 10)
- `RATE_LIMIT_BURST`: Burst capacity in requests (int, default: 20)

When the limit is exceeded, requests receive HTTP 429 Too Many Requests with body `rate limit exceeded`.

### Examples

```bash
# Allow a higher throughput during load testing
RATE_LIMIT_RPS=50 RATE_LIMIT_BURST=100 \
  docker compose -f deploy/docker-compose.yml up -d --build
```

## Docker Commands

### Production

```bash
# Start all services
cd deploy
docker compose up --build

# Stop services
docker compose down

# View logs
docker compose logs

# View specific service logs
docker compose logs auth-service
docker compose logs user-service
docker compose logs notification-service
docker compose logs api-gateway
```

### Testing

```bash
# Start test environment
cd deploy
docker compose -f docker-compose.test.yml up --build

# Stop test services
docker compose -f docker-compose.test.yml down

# View test logs
docker compose -f docker-compose.test.yml logs
```

### Individual Services

```bash
# Build individual services
docker build -t auth-service auth-service/
docker build -t user-service user-service/
docker build -t api-gateway api-gateway/

# Run individual services
docker run -p 8081:8081 auth-service
docker run -p 8082:8082 user-service
docker run -p 8080:8080 api-gateway
```

## Logging

All services implement structured logging using **Zap** for high-performance, structured JSON logging.

### Features

- **Structured JSON Output**: All logs are in JSON format for easy parsing
- **Environment-based Log Levels**: Configure via `LOG_LEVEL` environment variable
- **Service Identification**: Each log entry includes the service name
- **Performance Optimized**: Uses Uber's Zap logger for minimal overhead

### Log Levels

Set the `LOG_LEVEL` environment variable to control logging verbosity:

- `debug`: Most verbose, includes debug information
- `info`: General information (default)
- `warn`: Warning messages
- `error`: Error messages only

### Example Log Output

```json
{
  "level": "info",
  "timestamp": "2024-01-15T10:30:45.123Z",
  "caller": "main.go:25",
  "message": "Server starting",
  "service": "auth-service",
  "port": 8081
}
```

### Usage in Code

```go
import "your-service/internal/logger"

// Initialize logger (done in main.go)
logger.InitLogger()

// Use logger
logger.GetLogger().Info("User authenticated",
    zap.String("user_id", userID),
    zap.String("email", email),
)

logger.GetLogger().Error("Database connection failed",
    zap.Error(err),
    zap.String("database", "mongodb"),
)
```

## Benefits of This Architecture

1. **Scalability**: Each service can be scaled independently
2. **Maintainability**: Smaller, focused codebases
3. **Technology Flexibility**: Each service can use different technologies
4. **Fault Isolation**: Failure in one service doesn't affect others
5. **Team Organization**: Different teams can work on different services
6. **Observability**: Structured logging across all services for better monitoring

## Future Enhancements

The backend roadmap is maintained in the repository-level [architecture document](../architect.md). `X-Correlation-ID` accepts 1–128 alphanumeric or `._:-` characters; absent or invalid values are replaced with a random UUIDv4. `X-Trace-ID` accepts 32 hexadecimal characters and is propagated unchanged across services. Each HTTP hop generates a fresh 16-character hex `X-Span-ID`; a valid incoming span ID becomes `X-Parent-Span-ID`. Correlation/trace IDs are included in HTTP and Kafka processing logs, lifecycle event payloads and Kafka headers, and DLQ metadata. HTTP tracing headers are returned on responses; CORS permits and exposes them to browsers. OpenTelemetry distributed tracing and OTLP export are implemented; follow-up priorities include secret management, MFA/passkeys, security audit trails, centralized authorization, end-to-end and contract testing, CI, schema compatibility, reconciliation tooling, persistent trace storage, metrics, Prometheus/Grafana, alerting, Kubernetes/Helm, and service discovery/load balancing.

## Troubleshooting

### Common Issues

1. **Port conflicts**: Ensure ports 8080, 8081, 8082, and 27017 are available
2. **MongoDB connection**: Check if MongoDB is running and accessible
3. **Service communication**: Verify service URLs in API Gateway configuration
4. **Authentication errors**: Check `JWT_SECRET` matches across auth-service and user-service; verify `ALLOWED_ORIGINS` includes your frontend origin when using credentialed CORS
5. **Cookie not sent**: Ensure requests use credentials (`withCredentials: true` in browsers); in Docker, use the frontend at `http://localhost:8085` so `/api` is same-origin

### Logs

```bash
# View all service logs
docker compose logs

# View specific service logs
docker compose logs auth-service
docker compose logs user-service
docker compose logs notification-service
docker compose logs api-gateway

# Follow logs in real-time
docker compose logs -f
```

### Health Checks

```bash
# Check service health
curl http://localhost:8080/health  # API Gateway
curl http://localhost:8081/health  # Auth Service
curl http://localhost:8082/health  # User Service
curl http://localhost:8083/health  # Notification Service
curl http://localhost:8080/api/auth/health
curl http://localhost:8080/api/users/health
curl http://localhost:8080/api/notifications/health
```

## Environment Variables

### Production Environment

```bash
# MongoDB
MONGO_INITDB_ROOT_USERNAME=admin
MONGO_INITDB_ROOT_PASSWORD=password
MONGO_INITDB_DATABASE=auth_db

# Auth Service
PORT=8081
MONGO_URI=mongodb://admin:password@mongodb:27017
MONGO_DB=auth_db
JWT_SECRET=your-super-secret-jwt-key
COOKIE_SECURE=false
COOKIE_SAME_SITE=Lax
ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085
LOG_LEVEL=info

# User Service
PORT=8082
MONGO_URI=mongodb://admin:password@mongodb:27017
MONGO_DB=user_db
JWT_SECRET=your-super-secret-jwt-key
ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085
LOG_LEVEL=info

# Notification Service
PORT=8083
MONGO_URI=mongodb://admin:password@mongodb:27017
MONGO_DB=notification_db
JWT_SECRET=your-super-secret-jwt-key
ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085
KAFKA_BROKERS=kafka:9092
KAFKA_GROUP_ID=notification-service-group
KAFKA_TOPIC_USER_CREATED=user.created.v1
KAFKA_TOPIC_ACCOUNT_NOTIFICATIONS=account.notifications.v1
KAFKA_DLQ_TOPIC=user.events.notification-service.dlq

# API Gateway
PORT=8080
LOG_LEVEL=info
```

### Test Environment

```bash
# MongoDB
MONGO_INITDB_ROOT_USERNAME=admin
MONGO_INITDB_ROOT_PASSWORD=password123
MONGO_INITDB_DATABASE=testdb

# Auth Service
PORT=8081
MONGO_URI=mongodb://admin:password123@mongodb:27017
MONGO_DB=testdb
JWT_SECRET=test-jwt-secret-key-for-testing
COOKIE_SECURE=false
COOKIE_SAME_SITE=Lax
ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085
LOG_LEVEL=debug

# User Service
PORT=8082
MONGO_URI=mongodb://admin:password123@mongodb:27017
MONGO_DB=testdb
JWT_SECRET=test-jwt-secret-key-for-testing
ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085
LOG_LEVEL=debug

# API Gateway
PORT=8080
LOG_LEVEL=debug
```
