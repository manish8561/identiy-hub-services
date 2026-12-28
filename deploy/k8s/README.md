# Kubernetes deployment

The Kubernetes manifests are a separate deployment path. Keep using the root `deploy/docker-compose.yml` for local development; it builds images from source and provides local MongoDB and Kafka containers.

## Configure the cluster deployment

The Kustomize base is in `deploy/k8s/base`. Before deploying:

1. Build and push the five application images to a registry reachable by the cluster. Replace the `ghcr.io/your-org/...` image references in the individual backend and frontend YAML files with your registry and immutable image tags.
2. Update the frontend origin, `FRONTEND_URL`, and `ALLOWED_ORIGINS` in `base/config.yaml`; set `KAFKA_BROKERS` to the managed Kafka bootstrap address.
3. Configure the Ingress host in `base/ingress.yaml` and set `spec.ingressClassName` for the controller installed in your cluster.
4. Create `identity-hub-secrets` in the `identity-hub` namespace. Keep the secret out of source control. Configure Kubernetes Secret encryption at rest or use your organization’s external secret manager.

The gateway ConfigMap at `base/api-gateway-config.yaml` mirrors `backend/api-gateway/configs/config.yaml`; keep the service addresses in sync if that configuration changes.

For example, after authenticating Docker to your registry, build and push versioned images:

```sh
REGISTRY=ghcr.io/your-org
TAG=v1
for service in auth-service user-service notification-service api-gateway; do
  docker build -t "$REGISTRY/identity-hub-$service:$TAG" "backend/$service"
  docker push "$REGISTRY/identity-hub-$service:$TAG"
done
docker build -t "$REGISTRY/identity-hub-frontend:$TAG" frontend
docker push "$REGISTRY/identity-hub-frontend:$TAG"
```

Update the five image references in `base/auth-service.yaml`, `base/user-service.yaml`, `base/notification-service.yaml`, `base/api-gateway.yaml`, and `base/frontend.yaml` to those same registry paths and version tags before applying. Each backend YAML contains both its Deployment and Service. For a private registry, also configure an `imagePullSecret` on the application pods.

For example, after exporting the values from a secure source in your shell:

```sh
: "${MONGO_URI:?export MONGO_URI from a secure source first}"
: "${JWT_SECRET:?export JWT_SECRET from a secure source first}"
kubectl apply -f deploy/k8s/base/namespace.yaml
kubectl -n identity-hub create secret generic identity-hub-secrets \
  --from-literal=MONGO_URI="$MONGO_URI" \
  --from-literal=JWT_SECRET="$JWT_SECRET" \
  --from-literal=SMTP_USERNAME="${SMTP_USERNAME:-}" \
  --from-literal=SMTP_PASSWORD="${SMTP_PASSWORD:-}"
```

`MONGO_URI` should be a URI for the managed MongoDB service. It is shared by the services, which select their own database using `MONGO_DB`. Kafka broker credentials are not configured by these services; use a broker endpoint reachable from the cluster.

SMTP host, port, and sender address are configured in `identity-hub-notification-config` for notification-service only. Add `SMTP_USERNAME` and `SMTP_PASSWORD` to the `identity-hub-secrets` Secret when SMTP authentication is required.

Create the TLS Secret referenced by the Ingress using your certificate and key:

```sh
kubectl -n identity-hub create secret tls identity-hub-tls \
  --cert=/path/to/tls.crt \
  --key=/path/to/tls.key
```

The Ingress requires an installed Ingress controller. Configure DNS for the chosen host to point to that controller.

## Apply and inspect

Render the manifests before applying:

```sh
kubectl kustomize deploy/k8s/base
```

Apply and check the rollout:

```sh
kubectl apply -k deploy/k8s/base
kubectl -n identity-hub rollout status deployment --timeout=5m
kubectl -n identity-hub get pods,services,ingress
```

The collector currently uses the `debug` exporter, matching the local Compose setup; traces are written to collector logs rather than a persistent tracing backend. Replace that exporter configuration before relying on production trace storage.

## Environment overlays

Use the overlays when the deployment is run in Kubernetes:

| Environment | Namespace | Ingress host | Default replicas |
| --- | --- | --- | --- |
| `dev` | `identity-hub-dev` | `dev.identity.example.com` | 1 |
| `test` | `identity-hub-test` | `test.identity.example.com` | 2 |
| `prod` | `identity-hub-prod` | `identity.example.com` | 3 |

Render or apply an environment:

```sh
kubectl kustomize deploy/k8s/overlays/dev
kubectl apply -k deploy/k8s/overlays/dev

kubectl kustomize deploy/k8s/overlays/test
kubectl apply -k deploy/k8s/overlays/test

kubectl kustomize deploy/k8s/overlays/prod
kubectl apply -k deploy/k8s/overlays/prod
```

The overlays change the namespace, application replicas, image tags, CORS/frontend values, ingress hosts, and TLS Secret names. Update the example image registry and tags in `deploy/k8s/base/*.yaml` or replace the image tags in the overlay `kustomization.yaml` files for your CI/CD system. Create `identity-hub-secrets` and `identity-hub-tls` in each target namespace before applying.

## Local development

No Kubernetes cluster is needed for local development:

```sh
docker compose -f deploy/docker-compose.yml up -d --build
```

The existing Compose stack continues to publish the frontend at `http://localhost:8085` and the API gateway at `http://localhost:8080`.
