# Deployment guide

## Docker Compose (dev / single node)
`make dev-up` — see [`deploy/docker/docker-compose.yml`](../../deploy/docker/docker-compose.yml).

## Kubernetes (Kustomize)
`kubectl apply -k deploy/kubernetes/overlays/prod`

## Helm
`helm install nebula deploy/helm/nebula-files -n nebula --create-namespace`

## Sizing
Minimum 3 nodes for a distributed quorum (mirrors Nutanix Files FSVM quorum).
