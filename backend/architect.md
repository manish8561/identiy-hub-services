# Backend Architecture Diagram

This document defines the complete backend flow for the application, including the client, API gateway, auth service, user service, notification service, MongoDB storage, and Kafka event sync.

## High-level architecture

```mermaid
flowchart LR
    subgraph Client[Client Layer]
        FE[Angular Frontend\nlocalhost:8085]
        BROWSER[Browser Cookies\naccess_token JWT]
    end

    subgraph Backend[Backend Services]
        GW[API Gateway\nlocalhost:8080\nRoutes + CORS]
        AS[Auth Service\nlocalhost:8081\nLogin / Register / Validate / Refresh]
        US[User Service\nlocalhost:8082\nProfile CRUD + Auth Middleware]
        NS[Notification Service\nlocalhost:8083\nEmail + In-App Inbox APIs]
        KAFKA[Kafka\nUser and account events]
    end

    subgraph Data[Data Stores]
        AUTHDB[(MongoDB\nauth_db)]
        USERDB[(MongoDB\nuser_db)]
        NOTIFYDB[(MongoDB\nnotification_db)]
    end

    FE -->|HTTP + credentials| GW
    FE -->|Session cookie| BROWSER
    BROWSER -->|JWT access_token| GW
    BROWSER -->|JWT access_token| AS
    BROWSER -->|JWT access_token| US

    GW -->|/api/auth/*| AS
    GW -->|/api/users/*| US
    GW -->|/api/notifications/*| NS

    AS -->|Create / validate / refresh user session| AUTHDB
    AS -->|Publish user.created.v1| KAFKA
    AS -->|Publish user.updated.v1| KAFKA
    AS -->|Publish user.deleted.v1| KAFKA
    AS -->|Publish account.notifications.v1| KAFKA

    KAFKA -->|Consume user lifecycle events| US
    US -->|Read / write user profiles| USERDB
    KAFKA -->|user.created.v1| NS
    KAFKA -->|account.notifications.v1| NS
    NS -->|Persist preferences, delivery history, and in-app notices| NOTIFYDB
    NS -->|SMTP welcome email| EMAIL[Email provider]

    US -->|Return profile data| FE
    AS -->|Return auth result / cookie| FE
    NS -->|Return preference and history| FE
```

## Authentication flow

```mermaid
sequenceDiagram
    participant User
    participant Frontend
    participant Gateway
    participant AuthService
    participant MongoDB

    User->>Frontend: Enter credentials
    Frontend->>Gateway: POST /api/auth/login
    Gateway->>AuthService: Forward login request
    AuthService->>MongoDB: Validate email/password
    MongoDB-->>AuthService: User record
    AuthService-->>Gateway: JWT token + success response
    AuthService-->>Frontend: Set HttpOnly access_token cookie
    Frontend-->>User: Authenticated session

    User->>Frontend: Request protected page
    Frontend->>Gateway: GET /api/users/me (cookie included)
    Gateway->>AuthService: Validate token
    AuthService-->>Gateway: Valid user session
    Gateway->>UserService: Forward request with auth context
    UserService-->>Frontend: User profile data
```

## User profile synchronization flow

```mermaid
flowchart TD
    AUTH[Auth Service]
    KAFKA[Kafka Topic: user.events]
    USER[User Service]
    MONGO[(MongoDB user_db.user_profiles)]

    AUTH -->|user.created.v1| KAFKA
    AUTH -->|user.updated.v1| KAFKA
    AUTH -->|user.deleted.v1| KAFKA

    KAFKA -->|Consume event| USER
    USER -->|Upsert / Delete profile| MONGO

    USER -->|Read profile| MONGO
```

## Notification flow

```mermaid
flowchart LR
    AUTH[Auth Service]
    KAFKA[Kafka Topics: user.created.v1 + account.notifications.v1]
    NOTIFY[Notification Service]
    PREF[(notification_db.notification_preferences)]
    HIST[(notification_db.notification_records)]
    INAPP[(notification_db.in_app_notifications)]
    SMTP[SMTP provider]

    AUTH -->|User created| KAFKA
    AUTH -->|Verification / password / profile / access change| KAFKA
    KAFKA -->|Consume event| NOTIFY
    NOTIFY -->|Load user preference| PREF
    NOTIFY -->|Store delivery result| HIST
    NOTIFY -->|Persist user-scoped inbox item| INAPP
    NOTIFY -->|Send welcome email| SMTP
```

## Request lifecycle summary

1. The frontend sends requests to the API gateway.
2. The gateway routes the request to the relevant microservice.
3. Auth service handles login, registration, verification, password/session lifecycle, token validation, refresh, and logout.
4. User service handles profile retrieval, updates, listing, and deletion.
5. JWT is stored in an HttpOnly cookie named `access_token`.
6. Events are published to Kafka when user lifecycle changes occur.
7. User service consumes those events to keep the profile database synchronized.
8. Notification service consumes `user.created.v1` for the welcome email and account-created inbox item, and `account.notifications.v1` for verification, password, profile/email, and role/status notices. Authenticated users can access only their own in-app items and email preference/history through the gateway.
9. The Angular header polls the in-app inbox and unread count every 30 seconds while signed in. Users can mark one or all items read.
10. A cancellable daily Notification Service job deletes in-app notifications older than six months; email delivery history retains its separate 90-day TTL.
11. Failed consumer events are retried with backoff and written to service-specific DLQ topics after the retry budget is exhausted.

## Tracing and correlation

- The API gateway validates or creates `X-Correlation-ID` and `X-Trace-ID`, generates a 16-character hexadecimal `X-Span-ID`, and propagates the context to proxy targets.
- Auth, user, and notification routers validate the same headers and generate a new span for each service hop. A valid incoming `X-Span-ID` becomes `X-Parent-Span-ID`; a forged or malformed parent is discarded.
- HTTP response headers expose the effective correlation, trace, and span IDs. CORS allows and exposes the tracing headers to browser clients.
- Structured service logs include `correlation_id`, `trace_id`, `span_id`, and `parent_span_id`.
- Auth lifecycle events store `trace_id` and `correlation_id` in the event payload and publish matching Kafka headers.
- Consumer and DLQ logs preserve trace/correlation context. DLQ messages include source topic, partition, offset, processing attempt count, and processing error.
- All Go services initialize an OpenTelemetry tracer provider, extract and inject W3C `traceparent` context, and export traces over OTLP/gRPC to the OpenTelemetry Collector.
- Kafka producer and consumer spans carry W3C context in message headers. Custom `X-*` and lifecycle-event fields remain for application correlation and backward compatibility.
- The production Compose stack starts the collector using `deploy/otel-collector.yml`, whose debug exporter emits spans to collector logs. The local stack uses `deploy/observability/otel-collector.yml` and Tempo for traces; OpenTelemetry metrics remain future work.

## Notes

- `auth-service` owns `auth_db` authentication data.
- `user-service` owns `user_db` profile data.
- [x] Documented the relationship: each `user_profiles` document corresponds to an `auth_users` document by the same user ID (`_id`). They are separate collections with no database-level foreign key; Kafka lifecycle events asynchronously create, update, and delete the profile.
- `notification-service` owns `notification_db` preferences, email delivery history, and the in-app notification collection.
- The API gateway is the single entry point for frontend traffic.
- Cookie-based auth is used for browser sessions, and token validation also supports bearer-token fallback in some flows.
- The gateway exposes `/health` and proxied service health endpoints at `/api/auth/health`, `/api/users/health`, and `/api/notifications/health`.
