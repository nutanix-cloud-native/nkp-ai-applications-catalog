# runai-cluster

NVIDIA Run:ai cluster components (operator, scheduler, workload controllers) on
NKP. The cluster registers with a Run:ai control plane—either
[`runai-control-plane`](../runai-control-plane/README.md) on the same or another
NKP cluster, or a remote control plane.

## Chart Source

| Field | Value |
|-------|-------|
| Chart OCI URL | `oci://ghcr.io/nutanix-cloud-native/nkp-ai-applications-catalog/charts/runai-cluster` |
| Chart tag | `3.0.20` |
| Target namespace | `runai` |
| Helm release name | `runai-cluster` |

The upstream chart is published by NVIDIA on NGC and mirrored into our OCI
registry. The chart reference and pinned tag are defined in
`helmrelease/helmrelease.yaml`. Keep this app in step with
`runai-control-plane` (cluster version must not be newer than the control
plane).

## Default Configuration

Defaults in `helmrelease/cm.yaml` set `clusterConfig.global.ingress.ingressClass`
to `kommander-traefik`, OpenShift mode to `Disabled`, and enable
`global.customCA` (optional `runai-ca-cert` secret in `runai`). App Config
Overrides supply `controlPlane.url`, `controlPlane.bootstrapToken` (or
`clientSecret`), `cluster.uid`, and `cluster.url` from the Run:ai UI cluster
wizard.

Do not deploy `runai-cluster` and the `kai-scheduler` catalog app on the same
cluster; this chart bundles KAI Scheduler and installs the same CRDs.

## Dependencies

`requiredDependencies` includes:

- `kube-prometheus-stack`
- `nvidia-gpu-operator`
- `traefik`

`dependencies` includes `knative` (optional; standard inference) and
`runai-control-plane`.

## NVIDIA GPU Operator Overrides

**Disclaimer:** Do not override the NVIDIA GPU Operator configuration in ways
that conflict with NAI / Run:ai requirements. Unsupported overrides can break
cluster connectivity, GPU scheduling, fractional GPU (`MpsdReady`), and other
NAI functionality.

In particular:

- Prefer the device plugin (`devicePlugin.enabled: true`). It is mutually
  exclusive with DRA GPU / compute-domain resources.
- Use container toolkit `v1.20.1` or newer when using GPU fractioning.
- Fractional GPU also needs NVIDIA driver **r615+** on the nodes and
  containerd 2.0+ with NRI.

Changing GPU Operator values outside these expectations is unsupported and may
leave the Run:ai cluster not ready or unable to run GPU workloads.

## Links

- [Install the cluster](https://run-ai-docs.nvidia.com/self-hosted/getting-started/installation/install-using-helm/helm-install)
- [System requirements](https://run-ai-docs.nvidia.com/self-hosted/getting-started/installation/install-using-helm/system-requirements)
