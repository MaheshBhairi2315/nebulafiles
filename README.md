<div align="center">

# 🗄️ NebulaFiles

**An open-source, distributed file-services platform — SMB & NFS shares, snapshots, replication, and a web admin dashboard.**

_Inspired by [Nutanix Files](https://www.nutanix.com/products/files), built on a [SeaweedFS](https://github.com/seaweedfs/seaweedfs) storage core._

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![CI](https://github.com/MaheshBhairi2315/nebula-files/actions/workflows/ci.yml/badge.svg)](https://github.com/MaheshBhairi2315/nebula-files/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/MaheshBhairi2315/nebula-files)](https://goreportcard.com/report/github.com/MaheshBhairi2315/nebula-files)
[![Made with Go](https://img.shields.io/badge/Go-1.22-00ADD8.svg)](https://go.dev)
[![Dashboard: Next.js](https://img.shields.io/badge/Dashboard-Next.js%2014-black.svg)](https://nextjs.org)

</div>

---

## What is NebulaFiles?

NebulaFiles is a **scale-out network-attached storage (NAS) platform** that exposes file shares over **SMB** and **NFS** while keeping data on a horizontally-scalable, replicated, erasure-coded storage backend. It re-creates the core capabilities of a commercial files appliance (Nutanix Files) using a permissively-licensed open-source foundation, and adds a modern REST API, Kubernetes-native deployment, and a React/Next.js administration dashboard.

> ⚠️ **Project status: early development.** The architecture and roadmap are defined; implementation is tracked in [GitHub Issues](https://github.com/MaheshBhairi2315/nebula-files/issues) and [Milestones](https://github.com/MaheshBhairi2315/nebula-files/milestones). Contributions welcome — start with issues labeled [`good first issue`](https://github.com/MaheshBhairi2315/nebula-files/labels/good%20first%20issue).

## ✨ Core capabilities

| Capability | Description |
|---|---|
| 🪟 **SMB shares** | SMB3 file shares with AD/Kerberos auth, ACLs, and SMB signing |
| 🐧 **NFS exports** | NFSv3/NFSv4.1 exports with Kerberos and export policies |
| 🧩 **Distributed storage** | Multi-node, sharded namespace built on SeaweedFS volume servers |
| 👥 **Users & permissions** | Local users/groups, LDAP/Active Directory, OIDC SSO, RBAC |
| 📸 **Snapshots** | Scheduled & on-demand point-in-time snapshots with self-service restore |
| 🔁 **Replication** | Async cross-site replication and disaster recovery failover |
| 📊 **Monitoring & alerts** | Prometheus metrics, Grafana dashboards, Alertmanager rules |
| 🔌 **REST API** | Full management API with OpenAPI 3.1 spec and generated SDKs |
| ☸️ **Kubernetes-native** | Helm chart, CSI driver, operator, and raw manifests |
| 🖥️ **Web dashboard** | Next.js admin UI for shares, users, snapshots, and health |

## 🏗️ Architecture at a glance

```
                         ┌──────────────────────────┐
   SMB / NFS clients ───▶│     protocol-gateway     │
                         │  (Samba / NFS-Ganesha)   │
                         └────────────┬─────────────┘
                                      │ filer gRPC
   REST / Dashboard ──▶ ┌─────────────▼─────────────┐   ┌──────────────────┐
                        │        api-gateway        │──▶│   auth-service   │ (LDAP/AD/OIDC, RBAC)
                        └─────┬───────────────┬─────┘   └──────────────────┘
                              │               │
                ┌─────────────▼───┐   ┌───────▼──────────┐
                │ metadata-service│   │  storage-service │
                │ (shares, quotas,│   │ (SeaweedFS master│
                │  dir tree, ACLs)│   │ + volume + filer)│
                └────────┬────────┘   └───────┬──────────┘
                         │                    │
          ┌──────────────▼──┐      ┌──────────▼─────────┐
          │ snapshot-service│      │ replication-service│
          └─────────────────┘      └────────────────────┘
```

See [`docs/architecture/ARCHITECTURE.md`](docs/architecture/ARCHITECTURE.md) for the full design, data flow, and trade-offs.

## 🧱 Services

| Service | Language | Responsibility |
|---|---|---|
| [`api-gateway`](services/api-gateway) | Go | REST API, routing, authN/Z, rate limiting |
| [`storage-service`](services/storage-service) | Go | SeaweedFS master/volume/filer orchestration, EC, chunk placement |
| [`metadata-service`](services/metadata-service) | Go | Share/export catalog, directory tree, quotas, ACL store |
| [`auth-service`](services/auth-service) | Go | Users/groups, LDAP/AD/OIDC, Kerberos, RBAC, tokens |
| [`protocol-gateway`](services/protocol-gateway) | Go | SMB (Samba/VFS) & NFS (Ganesha/FSAL) front-ends |
| [`snapshot-service`](services/snapshot-service) | Go | Snapshot scheduling, retention, restore |
| [`replication-service`](services/replication-service) | Go | Async cross-site replication, DR failover |
| [`dashboard`](dashboard) | TypeScript / Next.js | Web administration UI |

## 🚀 Quick start (development)

```bash
# Prerequisites: Docker, Docker Compose, Go 1.22+, Node 20+, make
git clone https://github.com/MaheshBhairi2315/nebula-files.git
cd nebula-files

# Bring up the full stack (storage core, services, dashboard, monitoring)
make dev-up

# Dashboard:   http://localhost:3000
# API gateway: http://localhost:8080/api/v1
# Grafana:     http://localhost:3001
```

To deploy on Kubernetes:

```bash
helm repo add nebula-files https://maheshbhairi2315.github.io/nebula-files
helm install nebula nebula-files/nebula-files -n nebula --create-namespace
```

See [`docs/operations/`](docs/operations) for production deployment guidance.

## 🗺️ Roadmap

| Milestone | Theme |
|---|---|
| **MVP** | Single-node SMB/NFS share over storage core, basic REST API, local auth |
| **Alpha** | Multi-node distributed namespace, snapshots, dashboard MVP |
| **Beta** | LDAP/AD, replication, monitoring/alerting, Helm chart, CSI driver |
| **v1.0** | HA control plane, quotas, OIDC SSO, hardened security, GA docs |
| **Enterprise Features** | Multi-tenancy, audit/compliance, ransomware detection, analytics |

Full roadmap → [`docs/ROADMAP.md`](docs/ROADMAP.md) and [Milestones](https://github.com/MaheshBhairi2315/nebula-files/milestones).

## 🤝 Contributing

We ❤️ contributions. Read [`CONTRIBUTING.md`](CONTRIBUTING.md), pick an [open issue](https://github.com/MaheshBhairi2315/nebula-files/issues), and open a PR. Please follow the [Code of Conduct](CODE_OF_CONDUCT.md) and report vulnerabilities per [`SECURITY.md`](SECURITY.md).

## 📜 License

Licensed under the [Apache License 2.0](LICENSE). NebulaFiles builds on SeaweedFS (Apache-2.0) and other open-source components; see [`docs/NOTICE.md`](docs/NOTICE.md) for attributions.
