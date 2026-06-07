# 🚀 Kubernetes Learning — Production-Ready from Scratch

> **Goal:** Go from zero to CKA-ready with real production patterns, using an actual project you build incrementally.
>
> **Stack:** Go · PostgreSQL · Redis · Docker · Kubernetes · Helm · Prometheus · GitHub Actions · ArgoCD

---

## 🏗️ The Project: GoLink (URL Shortener Platform)

You'll build **GoLink** — a production-grade URL shortener — across all 5 phases.
It starts as a single Go binary and evolves into a fully containerized, auto-scaling,
observable microservices system on Kubernetes.

| Service | Tech | Purpose |
|---------|------|---------|
| `api` | Go (net/http) | Core REST API — shorten & redirect URLs |
| `db` | PostgreSQL | Persistent storage for URLs |
| `cache` | Redis | Fast redirect lookups |
| `metrics` | Prometheus + Grafana | Observability |

By the end you'll have:
- Multi-service app running on a local K8s cluster (`kind`)
- HPA autoscaling based on CPU + custom metrics
- TLS termination via Ingress
- RBAC with least-privilege ServiceAccounts
- Full CI/CD pipeline (GitHub Actions → ArgoCD)
- Helm charts for every component

---

## 📋 Prerequisites

Install these before starting Module 1:

```bash
# Docker Desktop (Mac/Windows) or Docker Engine (Linux)
# https://docs.docker.com/get-docker/

# Go 1.22+
brew install go          # Mac
# https://go.dev/dl/     # others

# kind — Kubernetes in Docker (local cluster)
brew install kind

# kubectl
brew install kubectl

# Helm
brew install helm

# Verify
docker --version
go version
kind version
kubectl version --client
helm version
```

---

## 🗺️ Roadmap

### Phase 1 — Foundation

#### Module 1: Containers & Docker
**Concepts:** Why containers exist, Linux namespaces & cgroups, how Docker works under the hood.

**Topics:**
- Linux namespaces (PID, NET, MNT, UTS, IPC)
- cgroups — resource limits
- Container vs VM — what's actually different
- Dockerfile instructions deep dive
- Multi-stage builds (critical for Go)
- `.dockerignore`
- `docker-compose` for local dev

**GoLink milestone:** Dockerize the Go API service with a production multi-stage Dockerfile (<10MB image).

---

#### Module 2: Images & Registries
**Concepts:** How image layers work, why it matters for build speed and security.

**Topics:**
- Image layer model — Union filesystem (OverlayFS)
- Layer caching — how to write Dockerfiles that cache well
- Image tagging strategy (semver, sha, latest anti-pattern)
- Push to Docker Hub and GHCR (GitHub Container Registry)
- Image security scanning with Trivy
- Distroless and scratch base images

**GoLink milestone:** Push versioned GoLink image to GHCR, add Trivy scan to local workflow.

---

### Phase 2 — Kubernetes Core

#### Module 3: Kubernetes Architecture
**Concepts:** What Kubernetes actually is, every component and its role, how a request flows.

**Topics:**
- Control plane: API Server, etcd, Scheduler, Controller Manager
- Data plane: kubelet, kube-proxy, container runtime
- CRI, CNI, CSI — the three plugin interfaces
- Local cluster with `kind` (multi-node)
- `kubectl` fundamentals — get, describe, logs, exec, apply, delete
- kubeconfig — contexts and namespaces
- Declarative vs imperative — why declarative wins

**GoLink milestone:** Deploy GoLink to a local `kind` cluster manually (imperative), then convert to YAML.

---

#### Module 4: Workloads
**Concepts:** The objects that run your code — when to use each one.

**Topics:**
- Pod — the atomic unit, why you rarely create them directly
- ReplicaSet — desired state reconciliation
- Deployment — rolling updates, rollback, revision history
- StatefulSet — stable network identity + ordered scaling (for Postgres, Redis)
- DaemonSet — one pod per node (log agents, metrics collectors)
- Job & CronJob — batch and scheduled work
- Init containers & sidecar pattern
- Pod lifecycle — phases, conditions, probes (liveness, readiness, startup)

**GoLink milestone:** Deploy API as a Deployment, Postgres as a StatefulSet, Redis as a StatefulSet.

---

#### Module 5: Networking
**Concepts:** How pods talk to each other, to the outside world, and how DNS works.

**Topics:**
- Kubernetes networking model — every pod gets a routable IP
- Service types: ClusterIP, NodePort, LoadBalancer, ExternalName, Headless
- Ingress + Ingress Controllers (nginx-ingress)
- CoreDNS — how `<service>.<namespace>.svc.cluster.local` resolves
- CNI — how pod networking is plugged in (Flannel, Calico, Cilium)
- NetworkPolicy — firewall rules between pods
- `kube-proxy` modes (iptables vs IPVS)

**GoLink milestone:** Expose GoLink externally via Ingress with hostname-based routing.

---

#### Module 6: Config & Secrets
**Concepts:** Externalizing configuration — the 12-factor app principle applied to K8s.

**Topics:**
- ConfigMap — non-sensitive config (env vars, config files)
- Secret — base64 encoding ≠ encryption (what it actually means)
- Injecting config: env vars vs volume mounts — when to use each
- Sealed Secrets (Bitnami) — encrypting secrets for GitOps
- External Secrets Operator — pulling from Vault / AWS SSM
- Namespace-based environment isolation

**GoLink milestone:** Move all DB credentials and app config into ConfigMaps/Secrets, never hardcode again.

---

### Phase 3 — Production Patterns

#### Module 7: Storage
**Concepts:** Running stateful workloads reliably — the hardest part of Kubernetes.

**Topics:**
- Volumes vs PersistentVolumes — lifecycle difference
- PersistentVolumeClaim — requesting storage
- StorageClass — dynamic provisioning
- Access modes: ReadWriteOnce, ReadWriteMany, ReadOnlyMany
- CSI drivers — how storage is plugged in
- Local path provisioner for dev clusters
- StatefulSet + PVC templates for Postgres and Redis
- Backup strategies

**GoLink milestone:** Postgres and Redis with proper PVC-backed storage — data survives pod restarts.

---

#### Module 8: Autoscaling
**Concepts:** Let Kubernetes handle capacity — scale out under load, scale in to save money.

**Topics:**
- Resource requests vs limits — why this matters enormously
- HPA (Horizontal Pod Autoscaler) — CPU and memory scaling
- Custom metrics with Prometheus adapter — scale on RPS
- VPA (Vertical Pod Autoscaler) — right-sizing your containers
- Cluster Autoscaler — adding/removing nodes (cloud)
- KEDA — event-driven autoscaling (queue depth, cron, etc.)
- PodDisruptionBudget — maintain availability during scaling/updates

**GoLink milestone:** Add HPA to GoLink API — scales from 2 to 10 replicas under load, tested with `hey`.

---

#### Module 9: Security & RBAC
**Concepts:** Least-privilege everything — how production clusters enforce security.

**Topics:**
- ServiceAccounts — identity for pods
- RBAC: Role, ClusterRole, RoleBinding, ClusterRoleBinding
- Authentication vs Authorization vs Admission
- PodSecurity Standards (baseline, restricted)
- Security contexts — runAsNonRoot, readOnlyRootFilesystem, allowPrivilegeEscalation
- NetworkPolicy for pod-level firewalling
- Policy enforcement with Kyverno (admission controller)
- Image pull secrets

**GoLink milestone:** Each GoLink service runs with its own minimal ServiceAccount; Kyverno enforces no root containers.

---

### Phase 4 — Operations

#### Module 10: Helm & Packaging
**Concepts:** Templatize your K8s YAML — deploy the same app to dev/staging/prod with different values.

**Topics:**
- Helm 3 architecture — charts, releases, repositories
- Chart structure: `Chart.yaml`, `values.yaml`, `templates/`
- Helm template functions and conditionals
- Chart dependencies (`requirements.yaml` / subchart)
- Helm hooks — run migrations before deployment
- Helmfile — declarative multi-chart management
- Deploying community charts (cert-manager, nginx-ingress)

**GoLink milestone:** Full Helm chart for GoLink — deploy to dev and prod with a single values file swap.

---

#### Module 11: Observability
**Concepts:** You can't operate what you can't see — the three pillars: metrics, logs, traces.

**Topics:**
- Prometheus — scraping, metrics types (counter, gauge, histogram)
- Instrumenting Go services with `prometheus/client_golang`
- Grafana dashboards — visualizing the golden signals (latency, traffic, errors, saturation)
- Loki — log aggregation without the Elasticsearch cost
- Structured logging in Go (`log/slog`)
- OpenTelemetry — the vendor-neutral standard for traces
- Distributed tracing with Tempo / Jaeger
- Alerting with Alertmanager

**GoLink milestone:** Grafana dashboard showing GoLink RPS, p99 latency, error rate, and DB connection pool stats.

---

#### Module 12: CI/CD Pipeline
**Concepts:** Automate the path from commit to production — GitOps style.

**Topics:**
- GitHub Actions — build, test, scan, push pipeline
- Multi-arch builds with `docker buildx` (amd64 + arm64)
- Semantic versioning and image promotion
- ArgoCD — GitOps operator for Kubernetes
- App of Apps pattern — managing many services with ArgoCD
- Rollback strategies — Helm rollback vs git revert
- Progressive delivery with Argo Rollouts (canary, blue/green)

**GoLink milestone:** Push to `main` → GitHub Actions builds + pushes image → ArgoCD auto-deploys to cluster.

---

### Phase 5 — CKA / Interview Prep

#### Module 13: Troubleshooting
**Concepts:** Systematic debugging — how SREs diagnose production incidents.

**Topics:**
- Pod failure states: `CrashLoopBackOff`, `OOMKilled`, `ImagePullBackOff`, `Pending`, `Evicted`
- Debugging with `kubectl describe`, `kubectl logs`, `kubectl exec`
- `kubectl debug` — ephemeral debug containers (K8s 1.23+)
- Node-level debugging — `crictl`, checking kubelet logs
- Networking issues — DNS failures, Service not routing, NetworkPolicy blocking
- etcd backup and restore (critical CKA topic)
- `kubeadm` cluster upgrade procedure
- Common `kubectl` flags every SRE should know

**GoLink milestone:** Intentionally break GoLink in 5 different ways, practice diagnosing and fixing each.

---

#### Module 14: CKA & Interviews
**Concepts:** Pass the exam, ace the interviews.

**Topics:**
- CKA exam format — what to expect, time management
- Imperative `kubectl` commands — speed is everything in the exam
- Alias and autocompletion setup for the exam terminal
- Top 20 CKA scenario walkthroughs
- System design interview: "Design a URL shortener on Kubernetes"
- Common K8s interview questions (with model answers)
- Mock exam — full timed walkthrough

---

## 📁 Repository Structure (End State)

```
k8s-learning/
├── README.md
├── golink/                    # The application
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── handler/
│   │   ├── store/
│   │   └── cache/
│   ├── Dockerfile
│   └── go.mod
├── docker/
│   └── docker-compose.yml     # Local dev
├── k8s/                       # Raw Kubernetes manifests
│   ├── namespace.yaml
│   ├── api/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   ├── hpa.yaml
│   │   └── configmap.yaml
│   ├── postgres/
│   │   ├── statefulset.yaml
│   │   ├── service.yaml
│   │   └── pvc.yaml
│   ├── redis/
│   │   ├── statefulset.yaml
│   │   └── service.yaml
│   └── ingress.yaml
├── helm/                      # Helm chart
│   └── golink/
│       ├── Chart.yaml
│       ├── values.yaml
│       ├── values.dev.yaml
│       ├── values.prod.yaml
│       └── templates/
├── monitoring/                # Observability
│   ├── prometheus/
│   └── grafana/
│       └── dashboards/
└── .github/
    └── workflows/
        ├── ci.yml
        └── cd.yml
```

---

## 🎯 CKA Exam Quick Reference

| Domain | Weight |
|--------|--------|
| Cluster Architecture, Installation & Configuration | 25% |
| Workloads & Scheduling | 15% |
| Services & Networking | 20% |
| Storage | 10% |
| Troubleshooting | 30% |

> Troubleshooting is the biggest domain. Practice `kubectl describe` and `kubectl logs` until it's muscle memory.

---

## 🔗 Resources

- [Kubernetes Official Docs](https://kubernetes.io/docs/)
- [CKA Curriculum](https://github.com/cncf/curriculum)
- [killer.sh](https://killer.sh) — CKA exam simulator (2 free sessions with exam purchase)
- [kubectl Cheat Sheet](https://kubernetes.io/docs/reference/kubectl/cheatsheet/)
- [Play with Kubernetes](https://labs.play-with-k8s.com/) — free browser-based cluster

---

*Built incrementally through 14 hands-on modules. Each module = concept + production pattern + GoLink milestone.*
