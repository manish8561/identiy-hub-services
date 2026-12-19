# Identity Hub Services

A full-stack application with Angular frontend and Go microservices backend.

## Project Structure

```
.
├── backend/           # Go microservices backend
│   ├── auth-service/  # Authentication service
│   ├── user-service/  # User management service
│   ├── api-gateway/   # API Gateway service
│   └── README.md      # Backend documentation
├── frontend/          # Angular frontend
├── deploy/                    # Deployment configurations
│   ├── docker-compose.yml       # Local / development, including observability
│   ├── docker-compose.prod.yml  # Production
│   ├── docker-compose.test.yml  # Testing
│   └── k8s/                     # Kubernetes Kustomize deployment
└── deploy.sh                  # Production deploy helper (uses .env + prod compose)
```

## Prerequisites

- Docker and Docker Compose
- Node.js (for frontend development)
- Go 1.26+ (for backend development)

### Git hooks (optional)

Install the pre-commit and pre-push hooks once after cloning. The pre-commit hook checks staged Go files in each backend service with `gofmt` and runs `go vet ./...` and `go test ./...` for affected services. Format a file if needed with `gofmt -w <file>`, then stage it and commit again. The pre-push hook scans all backend services for vulnerabilities when backend files change, builds each changed backend service, and builds the frontend when frontend files change. The backend vulnerability scan requires `govulncheck`, `jq`, and a running Docker daemon. Trivy runs from the `aquasec/trivy` Docker image, so no host Trivy installation is needed:

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
./.githooks/install.sh
```

Run the same formatting, lint, and test checks locally for all backend services at any time:

```bash
make -C backend lint-format
```

Run the vulnerability scan manually at any time, including before pushing. It runs `govulncheck`, scans Go dependencies and freshly built service images with Trivy, and prints results for all backend services:

```bash
make -C backend security-check
```

Skip checks for a single commit or push: `SKIP_GIT_HOOKS=1 git commit ...` or `SKIP_GIT_HOOKS=1 git push ...`

Run the scanners separately for local testing. Run `govulncheck` across all Go services:

```bash
for service in auth-service user-service api-gateway; do
  (cd "backend/$service" && govulncheck ./...) || exit 1
done
```

Run Trivy filesystem and container image scans without `govulncheck`:

```bash
make -C backend trivy-security-check
```

## Quick start

### Local environment (development)

Runs the full stack and local observability tools, with application ports published for debugging.

1. **Start all services (backend + frontend)**:

```bash
docker compose -f deploy/docker-compose.yml up -d --build
```

Access points:

- Frontend: http://localhost:8085
- API Gateway: http://localhost:8080
- Swagger UI: http://localhost:8080/swagger/
- Auth Service: http://localhost:8081
- User Service: http://localhost:8082
- Notification Service: http://localhost:8083
- MongoDB: localhost:27017
- Kafka: localhost:9092
- Grafana: http://localhost:3000
- Prometheus: http://localhost:9090
- Tempo: http://localhost:3200

Stop everything:

```bash
docker compose -f deploy/docker-compose.yml down
```

Notes:

- The frontend proxies API calls to the gateway via `/api` (configured in `frontend/nginx.conf`).
- Angular environments use `apiUrl: '/api'` for containerized runs.

### Production environment

Uses `deploy/docker-compose.prod.yml` with secrets from a root `.env` file. Only the API gateway and frontend are published; MongoDB, Kafka, and the auth, user, and notification services stay on the Docker network.

Configure `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, and `EMAIL_FROM` in `.env` for email delivery by notification-service. Auth-service publishes verification and password-reset email requests through Kafka; set `FRONTEND_URL` to the public frontend origin (for example `https://identity.example.com`) so action links resolve correctly. The local Compose stack can use the same SMTP variables.

1. **Deploy (recommended)**:

```bash
./deploy.sh
```

   On first run this creates `.env` with random Mongo password and `JWT_SECRET`.

2. **Or run Compose directly**:

   ```bash
   # Create .env first if it does not exist (or run ./deploy.sh once)
   docker compose -f deploy/docker-compose.prod.yml --env-file .env up -d --build
   ```

3. **Access**:
   - Frontend: http://localhost:8085
   - API Gateway: http://localhost:8080
   - Swagger UI: http://localhost:8080/swagger/

4. **Stop**:

   ```bash
   ./deploy.sh stop
   # or
   docker compose -f deploy/docker-compose.prod.yml --env-file .env down
   ```

### Kubernetes deployment

Kubernetes is a separate deployment path; keep using `deploy/docker-compose.yml` for local development. The Kustomize manifests use managed MongoDB and Kafka for the cluster deployment. See [deploy/k8s/README.md](deploy/k8s/README.md) for registry image configuration, Secrets, Ingress/TLS, and apply commands.

### Testing environment

1. **Start test environment**:

   ```bash
   docker compose -f deploy/docker-compose.test.yml up --build
   ```

2. **Access test services**:
   - API Gateway: http://localhost:8080
   - Auth Service: http://localhost:8081
   - User Service: http://localhost:8082
   - Notification Service: http://localhost:8083
   - MongoDB: localhost:27017

3. **Stop**:

   ```bash
   docker compose -f deploy/docker-compose.test.yml down
   ```

## API Documentation

### Swagger Documentation

The API Gateway provides centralized Swagger documentation for all microservices:

- **Swagger UI**: http://localhost:8080/swagger/index.html
- **OpenAPI YAML**: http://localhost:8080/swagger/openapi.yaml

### Documentation Features

✅ **Centralized Documentation**: Single entry point for all API documentation
✅ **Interactive Testing**: Test APIs directly from the Swagger UI
✅ **Authentication Support**: HttpOnly cookie session (`access_token`) with Bearer fallback for API clients
✅ **Request/Response Examples**: Detailed examples for all endpoints
✅ **Error Codes**: Comprehensive error response documentation
✅ **API Versioning**: Version control for API changes

### Documentation Structure

The API documentation is organized by service:

#### Authentication Service (`/api/auth`)

- `POST /api/auth/login` - User login (sets session cookie)
- `POST /api/auth/register` - Register and send an email verification link
- `POST /api/auth/verify-email` - Verify email using a single-use link token
- `POST /api/auth/verification/resend` - Resend email verification instructions
- `POST /api/auth/password/forgot` - Request password reset instructions
- `POST /api/auth/password/reset` - Reset password using a single-use link token
- `POST /api/auth/password` - Change password while signed in
- `PUT /api/auth/profile` - Update the signed-in user's name or email
- `DELETE /api/auth/account` - Delete the signed-in account after current-password confirmation
- `PUT /api/auth/users/:id` - Admin profile and role update
- `DELETE /api/auth/users/:id` - Admin customer deletion
- `PUT /api/auth/users/:id/status` - Admin suspend/reactivate a customer account
- `GET /api/auth/me` - Current session user ID
- `POST /api/auth/logout` - Clear session cookie
- `POST /api/auth/validate` - Validate session (cookie, body, or Bearer)
- `POST /api/auth/refresh` - Refresh session cookie

#### User Service (`/api/users`)

- `GET /api/users/me` - Get current user's profile
- `GET /api/users/profile/:id` - Get user profile (must match session user)
- `GET /api/users/list` - List users (paginated)
- `PUT /api/users/profile/:id` - Update user profile
- `DELETE /api/users/profile/:id` - Delete user profile

#### Notification Service (`/api/notifications`)

- `GET /api/notifications/preferences` - Read the signed-in user's email notification preference
- `PUT /api/notifications/preferences` - Update the signed-in user's email notification preference
- `GET /api/notifications/history?page=1&size=20` - Paginate the signed-in user's delivery history
- `GET /api/notifications/in-app?size=5` - List recent in-app notifications and unread count
- `GET /api/notifications/in-app/unread-count` - Get the unread count
- `PATCH /api/notifications/in-app/:id/read` - Mark one notification as read
- `PUT /api/notifications/in-app/read-all` - Mark all notifications as read

### Account lifecycle

The authentication service and Angular app support the full account lifecycle:

- **Registration and email verification**: New accounts are created unverified. Registration sends a verification link and does not sign the user in; login is available after verification. Users can request another verification email from the login page.
- **Password recovery**: Users can request a password-reset link from the login page. Reset and verification links use single-use tokens stored as hashes and expire automatically (30 minutes for password reset; 24 hours for verification). Password resets revoke the user's active sessions.
- **Profile and account controls**: Users can change their name and email from their profile. Changing an email requires the current password, triggers verification of the new address, and revokes existing sessions. Account deletion requires the current password and removes the authentication account and synchronized profile.
- **Administrator controls**: Admins can view and edit user profiles and roles, suspend or reactivate customer accounts, and delete customer accounts. Role changes and suspensions revoke active sessions. Admins cannot manage their own account, suspend or delete other admins, or demote the last active administrator.
- **Immediate access enforcement**: Protected user-service requests check the synchronized account state and active session, so suspension, email-verification requirements, and session revocation apply without waiting solely for Kafka synchronization.

Verification and password-reset email delivery requires SMTP configuration on notification-service. Set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, and `EMAIL_FROM`, and configure `FRONTEND_URL` on auth-service with the public frontend origin. Auth-service queues transactional email requests via Kafka. See [.env.example](.env.example) for the available settings.

### Why Centralized Documentation?

1. **Single Source of Truth**: All API documentation in one place
2. **Consistent Experience**: Uniform documentation across all services
3. **Easier Maintenance**: One documentation to update
4. **Better Developer Experience**: No need to navigate multiple Swagger UIs
5. **API Gateway Integration**: Documentation matches the actual API Gateway routes

## Microservices Architecture

### Services Overview

1. **Auth Service** (Port 8081)
   - User authentication and registration
   - HttpOnly cookie session management (JWT stored in `access_token` cookie)
   - Email verification, password reset/change, and account deletion
   - Admin role and suspend/reactivate controls

2. **User Service** (Port 8082)
   - User profile management
   - User data CRUD operations
   - User search and listing
   - Cookie-based auth middleware on all `/api/users/*` routes

3. **API Gateway** (Port 8080)
   - Single entry point for all requests
   - Request routing to appropriate services
   - Forwards cookies between client and backend services
   - CORS handling
   - **Centralized API Documentation**

4. **Frontend** (Port 8085 in Docker)
   - Angular application
   - User interface for all operations
   - Cookie sessions via `withCredentials: true` (no token in localStorage)
   - Authentication and protected routes

5. **Notification Service** (Port 8083)
   - Email preferences and delivery history, plus an in-app notification inbox
   - Kafka consumers for `user.created.v1` and account events on `account.notifications.v1`
   - Six-month scheduled cleanup for in-app notifications
   - SMTP welcome-email delivery
   - Per-IP rate limiting and authenticated access

### Database

- **MongoDB**: Database-per-service model
- **Auth data**: `auth_db.auth_users` and `auth_db.user_sessions` (owned by auth-service)
- **Profile data**: `user_db.user_profiles` (owned by user-service)
- **Notification data**: `notification_db.notification_preferences`, `notification_db.notification_records`, and `notification_db.in_app_notifications` (owned by notification-service)

### Message Queue

Kafka is enabled in Docker Compose for user lifecycle synchronization.

## Logging (Zap)

All backend services use **Uber's Zap** for high-performance structured logging.

### Features

- **Structured JSON Output**: All logs in JSON format for easy parsing
- **Environment-based Log Levels**: Configure via `LOG_LEVEL` environment variable
- **Service Identification**: Each log entry includes service name
- **Performance Optimized**: Minimal overhead logging

### Log Levels

Set the `LOG_LEVEL` environment variable:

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
  "port": "8081"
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

## Kafka Integration

### Architecture

- **Event-Driven Communication**: Services communicate asynchronously via Kafka topics
- **Producer**: Auth Service publishes user lifecycle events
- **Consumer**: User Service processes events for data consistency
- **Topics**: Versioned event schemas for backward compatibility
- **Docker Image**: `apache/kafka:4.1.2` (pinned for reproducible local/test runs)

### Event Flow

1. **User Registration**: Auth Service creates user → publishes `user.created.v1`
2. **User Profile Sync**: User Service consumes `user.updated.v1` and upserts profile data
3. **User Profile Cleanup**: User Service consumes `user.deleted.v1` and deletes profile data
4. **In-app account notices**: Auth Service publishes verification, password, profile/email, and role/status changes to `account.notifications.v1`; Notification Service persists one user-scoped notice per event

### Configuration

```bash
# Kafka Configuration
KAFKA_BROKERS=kafka:9092
KAFKA_CLIENT_ID=auth-service
KAFKA_TOPIC_USER_CREATED=user.created.v1
KAFKA_TOPIC_USER_UPDATED=user.updated.v1
KAFKA_TOPIC_USER_DELETED=user.deleted.v1
KAFKA_TOPIC_ACCOUNT_NOTIFICATIONS=account.notifications.v1
```

### Event Schema Example

```json
{
  "event_id": "evt_123456789",
  "event_type": "user.created.v1",
  "timestamp": "2024-01-15T10:30:45.123Z",
  "user_id": "user_123",
  "email": "user@example.com",
  "metadata": {
    "source": "auth-service",
    "trace_id": "trace_abc123"
  }
}
```

### Correlation, trace, and span propagation

The API gateway and auth, user, and notification services implement HTTP context propagation with these headers:

- `X-Correlation-ID`: end-to-end request identifier; valid values contain 1–128 letters, digits, `.`, `_`, `:`, or `-`; missing or invalid values are replaced with a UUIDv4.
- `X-Trace-ID`: 32-character hexadecimal trace identifier; a valid value is preserved and normalized to lowercase, while missing or invalid values receive a generated 32-character hex ID.
- `X-Span-ID`: fresh 16-character hexadecimal span identifier generated for each HTTP hop.
- `X-Parent-Span-ID`: set to the valid incoming `X-Span-ID` for child spans.

The gateway generates or validates the context before proxying, then forwards the headers to downstream services. Every Gin-based backend service repeats validation and creates a new span for its own request hop. Structured HTTP logs include all four context fields. Responses include the effective correlation, trace, and span headers, and browser CORS configuration allows and exposes them.

Lifecycle Kafka events include `trace_id` and `correlation_id` in both JSON payloads and Kafka headers. User and notification DLQ publications preserve those identifiers and add the original topic, partition, offset, processing-attempt count, and processing error. Kafka processing logs also include the context fields when available.

### OpenTelemetry tracing

The API gateway and all three Gin services initialize an OpenTelemetry SDK tracer provider. HTTP requests extract W3C Trace Context (`traceparent` and `tracestate`) and create service spans; the gateway injects the active context when forwarding requests. Kafka producer and consumer spans use the same W3C propagator through Kafka message headers. The existing `X-Correlation-ID`, `X-Trace-ID`, `X-Span-ID`, and `X-Parent-Span-ID` headers remain for application-level correlation and compatibility.

Both Compose stacks run the OpenTelemetry Collector. Services export OTLP/gRPC to `otel-collector:4317` by default; override `OTEL_EXPORTER_OTLP_ENDPOINT` when running services outside Compose. Service names are set through `OTEL_SERVICE_NAME` in Compose. The collector currently uses its debug exporter, so received spans appear in collector logs; a trace backend (such as Jaeger or Tempo) is not configured, and metrics are not yet instrumented.

## Development Setup

### Backend Development

1. **Individual Service Development**:

   ```bash
   # Auth Service
   cd backend/auth-service
   go mod tidy
   go run ./cmd/auth-service

   # User Service
   cd backend/user-service
   go mod tidy
   go run ./cmd/user-service

   # API Gateway
   cd backend/api-gateway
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
   COOKIE_SECURE=false
   COOKIE_SAME_SITE=Lax
   ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085

   # User Service
   PORT=8082
   MONGO_URI=mongodb://localhost:27017
   MONGO_DB=user_db
   JWT_SECRET=your-secret-key
   ALLOWED_ORIGINS=http://localhost:4200,http://localhost:8085

   # API Gateway
   PORT=8080
   AUTH_SERVICE_URL=http://localhost:8081
   USER_SERVICE_URL=http://localhost:8082

   # Kafka (for local development)
   KAFKA_BROKERS=localhost:9092
   KAFKA_CLIENT_ID=auth-service
   KAFKA_GROUP_ID=user-service-group
   KAFKA_TOPIC_USER_CREATED=user.created.v1
   KAFKA_TOPIC_USER_UPDATED=user.updated.v1
   KAFKA_TOPIC_USER_DELETED=user.deleted.v1
   KAFKA_TOPIC_ACCOUNT_NOTIFICATIONS=account.notifications.v1
   ```

### Frontend Development

```bash
cd frontend
npm install
ng serve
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
```

### User Management (via API Gateway)

```bash
# Get current user profile (requires session cookie)
curl -b cookies.txt http://localhost:8080/api/users/me

# List users (requires authentication)
curl -b cookies.txt http://localhost:8080/api/users/list
```

## Production Deployment Script

A comprehensive production deployment script is available to automate the deployment process.

### Quick Deployment

```bash
# Deploy the application (default command)
./deploy.sh

# Or explicitly specify deploy
./deploy.sh deploy
```

### Available Commands

```bash
# Deploy the application
./deploy.sh deploy

# Stop all services
./deploy.sh stop

# Restart all services
./deploy.sh restart

# View and follow logs
./deploy.sh logs

# Check service status
./deploy.sh status

# Run health checks
./deploy.sh health

# Show help
./deploy.sh help
```

### Features

- **Environment Setup**: Automatically generates secure secrets and creates `.env` file
- **Compose file**: Deploys with `deploy/docker-compose.prod.yml`
- **Dependency Checks**: Validates Docker and Docker Compose installation
- **Backup System**: Creates backups of existing data before deployment
- **Health Monitoring**: Waits for services to become healthy with timeout
- **Health Checks**: Verifies published gateway and frontend endpoints after deployment
- **Graceful Error Handling**: Proper error handling and cleanup

### Deployment Information

After successful deployment, the script will display:

```bash
=== Production Deployment Information ===
API Gateway:     http://localhost:8080
Swagger UI:      http://localhost:8080/swagger/
Frontend:        http://localhost:8085
Auth/User/Mongo/Kafka: internal Docker network only

=== Useful Commands ===
View logs:       docker compose -f deploy/docker-compose.prod.yml --env-file .env logs -f
Check status:    docker compose -f deploy/docker-compose.prod.yml --env-file .env ps
Stop services:   docker compose -f deploy/docker-compose.prod.yml --env-file .env down
Restart service: docker compose -f deploy/docker-compose.prod.yml --env-file .env restart [service-name]

=== Monitoring ===
Monitor health:  watch docker compose -f deploy/docker-compose.prod.yml --env-file .env ps
View resources:  docker stats
```

## Docker Commands

### Local

```bash
# Start all services (detached)
docker compose -f deploy/docker-compose.yml up -d --build

# Stop services
docker compose -f deploy/docker-compose.yml down

# View logs
docker compose -f deploy/docker-compose.yml logs

# View specific service logs
docker compose -f deploy/docker-compose.yml logs auth-service
docker compose -f deploy/docker-compose.yml logs user-service
docker compose -f deploy/docker-compose.yml logs notification-service
docker compose -f deploy/docker-compose.yml logs api-gateway
docker compose -f deploy/docker-compose.yml logs frontend
```

### Local Observability

The local observability stack starts with the application through
`deploy/docker-compose.yml`:

```bash
docker compose -f deploy/docker-compose.yml up -d --build
```

Open Grafana at `http://localhost:3000` (default login: `admin` / `admin`).
Set `GRAFANA_ADMIN_PASSWORD` in your environment to change the local password.
The provisioned data sources are Loki for container logs, Prometheus for
container metrics, and Tempo for distributed traces. In Grafana, open
**Explore**, select Loki, and try `{container="api-gateway"}`. Use
`{container="api-gateway"} |= "Bad Gateway"` to find gateway errors.

Prometheus currently scrapes cAdvisor container metrics; application-level
request metrics are not exposed yet. Alloy reads the local Docker socket to
collect logs, so these observability services are for local development only
and should not be used as a production deployment.

Stop the application and observability stack with:

```bash
docker compose -f deploy/docker-compose.yml down
```

### Production

```bash
# Start (requires .env at repo root — created by ./deploy.sh)
docker compose -f deploy/docker-compose.prod.yml --env-file .env up -d --build

# Stop services
docker compose -f deploy/docker-compose.prod.yml --env-file .env down

# View logs
docker compose -f deploy/docker-compose.prod.yml --env-file .env logs

# View specific service logs
docker compose -f deploy/docker-compose.prod.yml --env-file .env logs auth-service
docker compose -f deploy/docker-compose.prod.yml --env-file .env logs user-service
docker compose -f deploy/docker-compose.prod.yml --env-file .env logs api-gateway
docker compose -f deploy/docker-compose.prod.yml --env-file .env logs frontend
```

### Testing

```bash
# Start test environment
docker compose -f deploy/docker-compose.test.yml up --build

# Stop test services
docker compose -f deploy/docker-compose.test.yml down

# View test logs
docker compose -f deploy/docker-compose.test.yml logs
```

### Individual Services

```bash
# Build individual services
docker build -t auth-service backend/auth-service/
docker build -t user-service backend/user-service/
docker build -t notification-service backend/notification-service/
docker build -t api-gateway backend/api-gateway/

# Run individual services
docker run -p 8081:8081 auth-service
docker run -p 8082:8082 user-service
docker run -p 8083:8083 notification-service
docker run -p 8080:8080 api-gateway
```

## Health Checks

```bash
# Local / test (services published to host)
curl http://localhost:8080/health  # API Gateway
curl http://localhost:8081/health  # Auth Service
curl http://localhost:8082/health  # User Service
curl http://localhost:8083/health  # Notification Service
curl http://localhost:8080/api/auth/health
curl http://localhost:8080/api/users/health
curl http://localhost:8080/api/notifications/health

# Production (only gateway + frontend are published)
curl http://localhost:8080/health
curl http://localhost:8085
./deploy.sh health
```

## Troubleshooting

### Common Issues

1. **Port conflicts (local/test)**: Ensure ports 8080, 8081, 8082, 8085, 27017, and 9092 are available
2. **Port conflicts (prod)**: Ensure ports 8080 and 8085 are available (Mongo/Kafka/auth/user/notification are not host-published)
3. **MongoDB connection**: Check if MongoDB is running and accessible; for prod, confirm `.env` credentials match the volume
4. **Service communication**: Verify service URLs in API Gateway configuration
5. **Authentication errors**: Check `JWT_SECRET` matches across auth, user, and notification services; verify cookies are sent (`withCredentials: true` in browser, `-b` in curl)
6. **Missing `.env` (prod)**: Run `./deploy.sh` once, or create `.env` from the Production Environment section below

7. **Image pull/DNS errors**: If you see errors like `server misbehaving` when pulling base images, try:
   ```bash
   sudo systemctl restart systemd-resolved
   docker system prune -f
   docker compose -f deploy/docker-compose.yml build --pull
   ```

### Logs and Debugging

```bash
# Local
docker compose -f deploy/docker-compose.yml logs -f

# Production
docker compose -f deploy/docker-compose.prod.yml --env-file .env logs -f
# or
./deploy.sh logs

# Testing
docker compose -f deploy/docker-compose.test.yml logs -f
```

## Environment Variables

### Production (`.env` at repo root)

Used by `deploy/docker-compose.prod.yml` and `./deploy.sh`. Generated automatically on first deploy:

```bash
MONGO_INITDB_ROOT_USERNAME=admin
MONGO_INITDB_ROOT_PASSWORD=<random-hex>
MONGO_INITDB_DATABASE=auth_db
JWT_SECRET=<random-hex>
LOG_LEVEL=0
API_GATEWAY_PORT=8080
FRONTEND_PORT=8085
# Set COOKIE_SECURE=true and COOKIE_SAME_SITE=None when serving over HTTPS
COOKIE_SECURE=false
COOKIE_SAME_SITE=Lax
ALLOWED_ORIGINS=http://localhost:8085
```

Inside the compose stack, services also use:

```bash
# Wired from .env by docker-compose.prod.yml
MONGO_URI=mongodb://${MONGO_INITDB_ROOT_USERNAME}:${MONGO_INITDB_ROOT_PASSWORD}@mongodb:27017
MONGO_DB=auth_db   # auth-service
MONGO_DB=user_db   # user-service
MONGO_DB=notification_db # notification-service
GIN_MODE=release
KAFKA_BROKERS=kafka:9092
```

### Test Environment

```bash
# MongoDB
MONGO_INITDB_ROOT_USERNAME=admin
MONGO_INITDB_ROOT_PASSWORD=password123
MONGO_INITDB_DATABASE=auth_db

# Auth Service
PORT=8081
MONGO_URI=mongodb://admin:password123@mongodb:27017
MONGO_DB=auth_db
JWT_SECRET=test-jwt-secret-key-for-testing

# User Service
PORT=8082
MONGO_URI=mongodb://admin:password123@mongodb:27017
MONGO_DB=user_db
KAFKA_CLIENT_ID=user-service-test
KAFKA_GROUP_ID=user-service-group-test

# Notification Service
PORT=8083
MONGO_URI=mongodb://admin:password123@mongodb:27017
MONGO_DB=notification_db
JWT_SECRET=test-jwt-secret-key-for-testing
KAFKA_GROUP_ID=notification-service-group-test

# API Gateway
PORT=8080

# Kafka
KAFKA_BROKERS=kafka:9092
KAFKA_CLIENT_ID=auth-service-test
KAFKA_TOPIC_USER_CREATED=user.created.v1
KAFKA_TOPIC_USER_UPDATED=user.updated.v1
KAFKA_TOPIC_USER_DELETED=user.deleted.v1
KAFKA_TOPIC_ACCOUNT_NOTIFICATIONS=account.notifications.v1
```

## Features

- **Microservices Architecture**: Scalable and maintainable service decomposition
- **User Authentication**: HttpOnly cookie session (JWT in `access_token` cookie)
- **Account Lifecycle**: Email verification, password reset, profile email re-verification, self-service deletion, and admin account controls
- **User Management**: Complete CRUD operations for user profiles
- **Notification Preferences**: Authenticated email preferences and paginated delivery history
- **API Gateway**: Single entry point with routing and middleware
- **MongoDB Integration**: Service-owned databases with event-driven sync
- **Event-Driven Communication**: Kafka-based async messaging between services
- **Structured Logging**: Zap-based JSON logging across all services
- **Docker Support**: Complete containerization for all services
- **Local / Prod / Test Environments**: Separate Docker Compose files for each environment
- **Health Checks**: Service health monitoring
- **CORS Support**: Cross-origin resource sharing
- **Protected Routes**: Authentication-based route protection
- **Centralized API Documentation**: Swagger/OpenAPI documentation

### Verified Achievements

- **Backend Build Validation**: Auth, User, Notification, and API Gateway services compile successfully.
- **Frontend Production Build**: Angular production bundle builds successfully.
- **Deployment Configuration Validation**: Local and test Docker Compose configurations are valid.
- **Production Configuration Validation**: Production Docker Compose configuration is valid when supplied with the required environment variables.
- **Kafka Integration**: User lifecycle events are configured for asynchronous service communication.
- **MongoDB Integration**: Auth and user data use service-owned MongoDB databases.
- **Docker Containerization**: Backend services and the frontend have dedicated container images.
- **Cookie-Based Authentication**: Authentication uses an HttpOnly `access_token` cookie with protected routes.
- **API Gateway**: Centralized routing connects clients to the backend services.
- **Backend Services**: Authentication, user profile management, notifications, and API routing are implemented as separate services.
- **Message Queues**: Kafka integration for async communication
- **Structured Logging**: Zap-based JSON logging
- **API Documentation**: Swagger/OpenAPI documentation
- **Backend Hardening**: Implement rate limiting in the API Gateway and service-level middleware.
- **Backend Hardening**: Refactor route definitions into dedicated router modules in Go services.

## Documentation

- [Backend README](backend/README.md) - Detailed backend documentation
- [Frontend README](frontend/README.md) - Frontend-specific instructions

## Future Implementations and Enhancements

The prioritized, implementation-ready roadmap is maintained in [architect.md](architect.md).

Priority areas:

- **P0 security and correctness**: secret-provider integration, MFA/passkeys, abuse controls, security audit events, centralized authorization, and end-to-end security tests.
- **P1 reliability and quality**: integration/contract tests, CI pipelines, event schema contracts, idempotency/reconciliation, backups and restore testing, API compatibility, and dependency upgrades.
- **P1 observability**: OpenTelemetry distributed tracing and OTLP export are implemented for HTTP and Kafka flows. Remaining work includes Prometheus/Grafana metrics and dashboards, readiness checks, alerting, runbooks, and a persistent trace backend. `X-Correlation-ID`, `X-Trace-ID`, and per-hop `X-Span-ID`/`X-Parent-Span-ID` propagation is also implemented.
- **P2 product and infrastructure**: additional notification channels, Kubernetes/Helm, load balancing and discovery, circuit breakers, OIDC/SAML federation, multi-tenancy, privacy controls, and deployment promotion/rollback.

## Proposed Implementation Roadmap

See [architect.md](architect.md) for the complete phased roadmap. Kafka retries, DLQ handling, and the authentication event outbox are already implemented; remaining work is organized by security, reliability, observability, product, and infrastructure priority.


# Issue follow-up
- [ ] No in-app notification for admin role user for new user register
- [x] Frontend API errors now display backend messages inline or through toaster.
- [ ] check email settings etc are not present in other service. 
- [ ] Getting bad gateway error in the backend