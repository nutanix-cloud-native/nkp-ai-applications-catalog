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

Defaults in `helmrelease/cm.yaml` set `kommander-traefik` ingress, CA trust from
`runai-backend-tls`, and reduced CPU requests for small NKP clusters. Set the
domain before deploy via ConfigMap `runai-control-plane-config` in the workspace
namespace (`runaiDomain`). TLS is issued by cert-manager
(`helmrelease/runai-control-plane-certificate.yaml`). Open the UI at
`https://<runaiDomain>/`.

## Dependencies

`requiredDependencies` includes:

- `traefik`

## NVIDIA GPU Operator Overrides

**Disclaimer:** Do not override the NVIDIA GPU Operator configuration in ways
that conflict with NAI / Run:ai requirements (for example disabling the device
plugin, enabling mutually exclusive DRA GPU resources, or pinning an unsupported
toolkit/driver stack). Unsupported GPU Operator overrides can break Run:ai
cluster registration, GPU scheduling, fractional GPU (`MpsdReady`), and other
NAI functionality that depends on a working GPU stack. Prefer the settings
documented for [`runai-cluster`](../runai-cluster/README.md).

## Links

- [Install the control plane](https://run-ai-docs.nvidia.com/self-hosted/getting-started/installation/install-using-helm/install-control-plane)
- [System requirements](https://run-ai-docs.nvidia.com/self-hosted/getting-started/installation/install-using-helm/system-requirements)
