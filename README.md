# Static Viking - StageFast Orchestrator

A staging environment orchestrator that enables instant, copy-on-write preview deployments using Docker and ZFS snapshots.

## Features

- **Instant Previews**: Sub-second staging environment spin-up
- **ZFS Integration**: Copy-on-write database snapshots
- **Dynamic Routing**: Traefik-based automatic subdomain routing
- **Redis State Management**: Centralized environment tracking
- **Docker API Integration**: Programmatic container orchestration

## Architecture

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│   Coordinator   │────▶│   Traefik Proxy  │────▶│  Preview Envs   │
│   (Go Service)  │     │  (Dynamic Routes)│     │  (Containers)   │
└─────────────────┘     └──────────────────┘     └─────────────────┘
        │                        ▲
        ▼                        │
┌─────────────────┐     ┌────────┴────────┐
│      Redis      │     │   Template DB   │
│  (State Store)  │     │   (PostgreSQL)  │
└─────────────────┘     └─────────────────┘
```

## Quick Start

```bash
# Start all services
docker-compose up -d

# Create a preview environment
curl -X POST http://localhost:8080/preview \
  -H "Content-Type: application/json" \
  -d '{"branch": "feature-xyz", "commit": "abc123"}'

# Access preview at: http://feature-xyz.preview.localhost
```

## Services

| Service | Port | Description |
|---------|------|-------------|
| Coordinator | 8080 | Main API |
| Traefik | 80/8080 | Reverse proxy + Dashboard |
| Redis | 6379 | State store |
| Template DB | 5432 | PostgreSQL source |

## Tech Stack

- **Go** orchestrator service
- **Docker API** for container management
- **Traefik v2** for dynamic routing
- **Redis** for state management
- **PostgreSQL** template database
