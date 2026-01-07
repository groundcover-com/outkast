# Outkast

Monitor SaaS outages and get notified instantly.

![Outkast Screenshot](image.png)

## Development

Run the local development environment with hot reload:

```bash
./scripts/dev.sh
```

- **Frontend**: http://localhost:3000 (hot reload)
- **API**: http://localhost:9090
- **Database**: `data/outkast.db`

### Prerequisites

- Go 1.21+
- Node.js 18+

## Docker

### Build

```bash
docker build -t outkast:latest .
```

### Run with Docker Compose

```bash
# Start
docker compose up -d

# View logs
docker compose logs -f

# Stop
docker compose down
```

Access at http://localhost:9090

## Kubernetes

Deploy using the pre-built image:

```bash
# Create namespace
kubectl create namespace outkast

# Deploy
kubectl apply -k k8s/ -n outkast

# Check status
kubectl get pods -n outkast

# Port forward to access locally
kubectl port-forward svc/outkast 9090:9090 -n outkast
```

Access at http://localhost:9090

### Copy existing database to the pod

```bash
kubectl cp ./data/outkast.db outkast-0:/app/data/outkast.db -n outkast
```
