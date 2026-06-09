# NebulaFiles Architecture

This document describes the architecture of NebulaFiles, an open-source distributed file-services platform inspired by Nutanix Files and built on a SeaweedFS storage core.

## 1. Goals & non-goals

### Goals
- Serve **SMB3** and **NFSv3/v4.1** file shares from a horizontally scalable backend.
- Provide a **distributed, sharded namespace** across many nodes, with no single point of failure in the data path.
- First-class **snapshots**, **async replication**, **quotas**, and **monitoring**.
- A complete **REST API** and **web dashboard** for administration.
- **Kubernetes-native** deployment (Helm, operator, CSI driver) and bare-metal/VM deployment.

### Non-goals
- Re-implementing a POSIX block device or a SAN.
- Bit-for-bit protocol parity with proprietary appliances.
- Acting as a general object store (SeaweedFS already provides S3; we expose file semantics on top).

## 2. Why SeaweedFS as the foundation

| Criterion | SeaweedFS | Ceph/CephFS | Garage | MinIO |
|---|---|---|---|---|
| License | **Apache-2.0** (embeddable) | LGPL | AGPL (contagious) | AGPL / **CE archived 2/2026** |
| Small-file efficiency | **Excellent** | Moderate | Good | Poor |
| Operational complexity | **Low** | High | Low | Low |
| Architecture fit | master/volume/**filer** maps to our control/data/metadata split | mon/osd/mds | object only | object only |
| Community / maintenance | ~23k★, very active | very active | active | maintenance-only |

SeaweedFS gives us a battle-tested **master** (topology + volume assignment), **volume servers** (needle-based blob storage with replication & erasure coding), and a **filer** (POSIX-like namespace with pluggable metadata stores). NebulaFiles wraps and extends these rather than re-implementing them.

## 3. Component model

### Data plane
- **storage-service** — orchestrates SeaweedFS `master`, `volume`, and `filer` processes. Owns replication policy (e.g. `001`, `010`), erasure-coding profiles, volume placement, and disk lifecycle. Exposes a gRPC API consumed by `metadata-service` and `protocol-gateway`.
- **protocol-gateway** — terminates SMB and NFS. SMB is served via Samba with a custom VFS module (or `go-smb2` for the lightweight path); NFS via NFS-Ganesha with a FSAL that talks to the filer. Translates protocol operations into filer reads/writes and enforces share-level access.

### Control plane
- **metadata-service** — system of record for **shares/exports**, directory-tree attributes, **quotas**, ACLs, and the **snapshot catalog**. Backed by PostgreSQL for relational metadata and the SeaweedFS filer store for path metadata.
- **auth-service** — identity and access. Local users/groups, **LDAP/Active Directory** bind, **OIDC** SSO for the dashboard, Kerberos keytab management for SMB/NFS, RBAC roles, and short-lived API tokens (JWT).
- **api-gateway** — single REST entry point. AuthN (JWT/OIDC), authZ (RBAC), request validation, rate limiting, and fan-out to internal services. Publishes the OpenAPI 3.1 spec.

### Background services
- **snapshot-service** — snapshot scheduling, retention policies, and restore (including self-service "Previous Versions"/`.snapshot` browsing).
- **replication-service** — async, log-shipping-style replication of shares to a remote NebulaFiles cluster; manages DR failover/failback and consistency points.

### Observability
- **monitoring** — Prometheus scrapes all services; Grafana dashboards; Alertmanager rules for capacity, latency, replication lag, and node health.

## 4. Key data flows

### Write path (SMB/NFS)
1. Client issues a write to `protocol-gateway`.
2. Gateway authenticates the session (Kerberos/NTLM/AUTH_SYS) via `auth-service` and resolves the share → filer path via `metadata-service`.
3. Gateway streams data to the **filer**, which chunks it and places needles on **volume servers** per the replication/EC policy chosen by `storage-service`.
4. Quota usage is updated transactionally in `metadata-service`.

### Snapshot
1. `snapshot-service` quiesces writes to a share (or uses copy-on-write at the filer metadata layer).
2. Records an immutable metadata manifest (path → chunk-fid map) in the snapshot catalog.
3. Restore re-points the live tree (or copies) from the manifest; self-service exposes snapshots under a virtual `.snapshot/` directory.

### Replication
1. `replication-service` tails the filer change log for a share.
2. Ships changed chunks + metadata to the remote cluster, maintaining ordered consistency points.
3. DR failover promotes the remote replica and updates DNS/SMB referrals.

## 5. High availability

- **Control plane**: each service runs ≥3 replicas; leader election via the Kubernetes lease API (or etcd for bare metal). Stateless services scale horizontally behind the gateway.
- **Storage core**: SeaweedFS master runs as a Raft group (≥3); volume servers replicate per policy; filer metadata store is HA (PostgreSQL with replication, or a distributed filer store).
- **Quorum model**: mirrors Nutanix's ≥3-node requirement — the platform refuses to enter "distributed" mode without a healthy quorum.

## 6. Security model

- mTLS between all internal services (SPIFFE-style identities).
- Kerberos for SMB/NFS; LDAP/AD and OIDC for management.
- RBAC with built-in roles (`viewer`, `operator`, `admin`, `auditor`) and custom roles.
- Encryption at rest (volume-level) and in transit; audit log for all mutating API and protocol operations.

## 7. Deployment topologies

- **Single-node (MVP)**: all services + storage core on one host via Docker Compose.
- **Distributed (Alpha+)**: ≥3 nodes, sharded shares, replicated volumes.
- **Kubernetes (Beta+)**: Helm chart + operator; volume servers as StatefulSets with local PVs; CSI driver to consume NebulaFiles shares from other workloads.

## 8. Technology choices

| Concern | Choice | Rationale |
|---|---|---|
| Service language | Go 1.22 | Performance, static binaries, SeaweedFS is Go |
| Storage core | SeaweedFS | See §2 |
| SMB | Samba / go-smb2 | Maturity vs. embeddability trade-off |
| NFS | NFS-Ganesha | Userspace FSAL plugs into the filer |
| Relational metadata | PostgreSQL | ACID quotas/catalog |
| API style | REST + OpenAPI 3.1, gRPC internal | External ergonomics, internal performance |
| Dashboard | Next.js 14 + React + TypeScript | Modern SSR admin UI |
| Packaging | Docker, Helm, Kustomize | Cloud-native standard |
| Observability | Prometheus + Grafana + Alertmanager | De-facto standard |

## 9. Open questions

Tracked as `discussion` and `epic` issues — e.g. embedded-SMB vs. Samba, filer metadata store selection at scale, and the CSI driver's snapshot integration.
