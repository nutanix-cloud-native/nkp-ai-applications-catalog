# runai-control-plane

Self-hosted NVIDIA Run:ai control plane (UI, API, Keycloak, PostgreSQL, Thanos,
NATS) on NKP. Pair it with the [`runai-cluster`](../runai-cluster/README.md) app
to register GPU clusters.

## Chart Source

| Field | Value |
|-------|-------|
| Chart OCI URL | `oci://ghcr.io/nutanix-cloud-native/nkp-ai-applications-catalog/charts/control-plane` |
| Chart tag | `3.0.20` |
| Target namespace | `runai-backend` |
| Helm release name | `runai-backend` |

The upstream chart is published by NVIDIA on NGC and mirrored into our OCI
registry. The chart reference and pinned tag are defined in
`helmrelease/helmrelease.yaml`.

## Default Configuration

Defaults in `helmrelease/cm.yaml` set `kommander-traefik` ingress, automatic
TLS issuance via cert-manager (`cert-manager.io/cluster-issuer: kommander-ca`
on the control-plane Ingress), and CA trust from `runai-backend-tls`, while
preserving upstream resource requests and limits for production clusters. Set
`global.domain` in **App Config Overrides** (workspace-wide or per-cluster) and
open the UI at `https://<domain>/`.

> **First-install CA race:** `runai-backend-tls` is mounted as an optional
> directory so pods can start while cert-manager issues the certificate.
> Because Node (`NODE_EXTRA_CA_CERTS`) and Go (`SystemCertPool`) only read CAs
> on process startup / first use, any pod that starts before `runai-backend-tls`
> is populated will fail TLS verification to `global.domain` until restarted:
>
> ```bash
> kubectl rollout restart deployment -n runai-backend
> ```

## Optional Small-Cluster Resource Override

Upstream resource requests (~9 vCPU across all control-plane services) may not
fit alongside NKP platform apps on small dev/test clusters (such as 4 × 8 vCPU
workers). For non-production clusters, you can merge the following sizing block
into **App Config Overrides** (not recommended for production):

```yaml
assetsService:
  resources:
    requests:
      cpu: 50m
auditService:
  resources:
    requests:
      cpu: 50m
frontend:
  resources:
    requests:
      cpu: 50m
identityManager:
  resources:
    requests:
      cpu: 50m
tenantsManager:
  resources:
    requests:
      cpu: 50m
authorization:
  resources:
    requests:
      cpu: 50m
clusterService:
  resources:
    requests:
      cpu: 50m
k8sObjectsTracker:
  resources:
    requests:
      cpu: 50m
orgUnitService:
  resources:
    requests:
      cpu: 50m
orgUnitHelper:
  resources:
    requests:
      cpu: 50m
policyService:
  resources:
    requests:
      cpu: 50m
traefik:
  resources:
    requests:
      cpu: 50m
identityProviderReconciler:
  resources:
    requests:
      cpu: 50m
workloads:
  resources:
    requests:
      cpu: 50m
workloadsHelper:
  resources:
    requests:
      cpu: 50m
notificationsService:
  resources:
    requests:
      cpu: 50m
cliExposer:
  resources:
    requests:
      cpu: 50m
datavolumes:
  resources:
    requests:
      cpu: 50m
catalogService:
  resources:
    requests:
      cpu: 50m
workloadsManager:
  resources:
    requests:
      cpu: 50m
notificationsProxy:
  resources:
    requests:
      cpu: 50m
bffService:
  resources:
    requests:
      cpu: 50m
tempBackendSettings:
  resources:
    requests:
      cpu: 50m
metricsService:
  resources:
    requests:
      cpu: 100m
      memory: 512Mi
thanos:
  query:
    resources:
      requests:
        cpu: 50m
  receive:
    resources:
      requests:
        cpu: 100m
keycloakx:
  resources:
    requests:
      cpu: 250m
      memory: 1024Mi
postgresql:
  primary:
    resources:
      requests:
        cpu: 250m
        memory: 1Gi
nats:
  resources:
    requests:
      cpu: 100m
      memory: 512Mi
    limits:
      cpu: "1"
      memory: 1Gi
```

## Dependencies

`requiredDependencies` includes:

- `cert-manager`
- `traefik`

## Links

- [Install the control plane](https://run-ai-docs.nvidia.com/self-hosted/getting-started/installation/install-using-helm/install-control-plane)
- [System requirements](https://run-ai-docs.nvidia.com/self-hosted/getting-started/installation/install-using-helm/system-requirements)
