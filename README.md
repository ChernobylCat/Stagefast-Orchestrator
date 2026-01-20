# Stagefast-Orchestrator

> **StageFast** - Ephemeral preview environment orchestrator for Docker/Kubernetes workflows.

---

**Stagefast-Orchestrator** is a Go-based platform engineering tool enabling instant, copy-on-write preview deployments. It orchestrates Docker containers and ZFS snapshots to spin up full-stack staging environments in sub-seconds.

## 🏗 Architecture

- **Coordinator (Go)**  : Manages environment lifecycle and snapshots.
- **Proxy (Traefik)**   : Handles dynamic routing to ephemeral domains.
- **State (Redis)**     : Tracks active environments.

## 🛠 Tech Stack

- **Language**        : Go
- **Infrastructure**  : Docker API, ZFS
- **Routing**         : Traefik v2
- **Database**        : PostgreSQL (Templates) + Redis (State)

## 🚀 Getting Started

```bash
# Start Platform
docker-compose up -d

# Provision Environment
curl -X POST http://localhost:8080/preview \
  -d '{"branch": "feature-xyz", "commit": "latest"}'
```

## 📄 License
Proprietary
