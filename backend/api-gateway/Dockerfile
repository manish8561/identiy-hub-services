FROM golang:1.26.11-alpine AS builder

RUN apk --no-cache add make

COPY . /src
WORKDIR /src

RUN GOPROXY=https://goproxy.cn make build

FROM alpine:3.22

RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates curl \
    && addgroup -S -g 10001 app \
    && adduser -S -D -H -u 10001 -G app app


# Copy built binaries
COPY --from=builder --chown=10001:10001 /src/bin /app
# Copy Swagger UI static files and OpenAPI spec
COPY --from=builder --chown=10001:10001 /src/swagger-ui /app/swagger-ui

WORKDIR /app

EXPOSE 8080
EXPOSE 9000
VOLUME /data/conf

USER 10001:10001

CMD ["./api-gateway", "-conf", "/data/conf"]
