# NebulaFiles REST API

Base path: `/api/v1`. Auth: `Authorization: Bearer <JWT>`.

The full contract lives in [`openapi.yaml`](openapi.yaml) (OpenAPI 3.1). Highlights:

| Method | Path | Description |
|---|---|---|
| GET/POST | `/shares` | List / create shares |
| GET/PATCH/DELETE | `/shares/{id}` | Manage a share |
| POST | `/shares/{id}/snapshots` | Create a snapshot |
| GET | `/shares/{id}/snapshots` | List snapshots |
| POST | `/snapshots/{id}/restore` | Restore a snapshot |
| GET/POST | `/users`, `/groups` | Identity management |
| GET | `/cluster/health` | Cluster + node health |
| GET | `/metrics` | Prometheus metrics |
