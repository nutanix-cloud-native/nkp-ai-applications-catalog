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

## TLS & Custom CA Certificates

If the Run:ai control plane uses a private CA (the default when installed via
`runai-control-plane` with `kommander-ca`), create the `runai-ca-cert` secret
in the `runai` namespace on the workload cluster **before** enabling
`runai-cluster` (otherwise the chart's `pre-install` hook fails TLS verification):

```bash
# Export the control-plane CA (run against the control-plane cluster)
kubectl get secret runai-backend-tls -n runai-backend \
  -o jsonpath='{.data.ca\.crt}' | base64 -d > runai-ca.pem

# Create and label the secret on the workload cluster so Run:ai replicates it
# into every project namespace (required for project workloads / oauth2-proxy)
kubectl create namespace runai --dry-run=client -o yaml | kubectl apply -f -
kubectl create secret generic runai-ca-cert -n runai \
  --from-file=runai-ca.pem=runai-ca.pem \
  --dry-run=client -o yaml | kubectl apply -f -
kubectl label secret runai-ca-cert -n runai \
  run.ai/cluster-wide=true \
  run.ai/name=runai-ca-cert \
  --overwrite
```

Skip `runai-ca-cert` if the control plane certificate is signed by a public CA.

### Cluster Domain TLS (Remote Control Plane or Different Domain on the Same Cluster)

When `cluster.url` uses a different domain than the control plane—either with a
**remote** control plane or when both `runai-control-plane` and `runai-cluster`
run on the **same cluster with different domains**—`runai-backend-tls` only
covers the control-plane domain, so the cluster domain needs its own TLS
certificate (and DNS pointing at `kommander-traefik`, plus a wildcard record if
using subdomain-based workload URLs). Choose one of:

- **Option A — Pre-create and replicate `runai-cluster-domain-tls-secret`**
  (manual secret or cert-manager `Certificate` in `runai`), labeled so Run:ai's
  `shared-objects-controller` copies it into every project namespace for
  workspace/inference Ingresses:

  ```bash
  kubectl create secret tls runai-cluster-domain-tls-secret -n runai \
    --cert=/path/to/fullchain.pem --key=/path/to/private.pem
  kubectl label secret runai-cluster-domain-tls-secret -n runai \
    run.ai/cluster-wide=true \
    run.ai/name=runai-cluster-domain-tls-secret \
    --overwrite
  ```

- **Option B — Let cert-manager issue Ingress certificates automatically** by
  adding the cluster issuer annotation in `runai-cluster` App Config Overrides:

  ```yaml
  clusterConfig:
    global:
      ingress:
        annotations:
          cert-manager.io/cluster-issuer: kommander-ca
  ```

## Dependencies

`requiredDependencies` includes:

- `kube-prometheus-stack`
- `nvidia-gpu-operator`
- `traefik`

`dependencies` includes `knative` (optional; standard inference) and
`runai-control-plane`.

## NVIDIA GPU Operator Overrides

NKP's `nvidia-gpu-operator` defaults to DRA mode with the legacy device plugin
disabled. Run:ai requires `nvidia.com/gpu` resources advertised by the NVIDIA
device plugin for **all** GPU scheduling (not only fractional GPUs), and the
device plugin is mutually exclusive with DRA GPU / compute-domain resources.

Before running GPU workloads with Run:ai, configure `nvidia-gpu-operator` on
the workload cluster with the following tested App Config Override:

```yaml
devicePlugin:
  enabled: true
toolkit:
  version: v1.20.1
gpuResourcesEnabledOverride: false
resources:
  gpus:
    enabled: false
  computeDomains:
    enabled: false
webhook:
  enabled: false
```

Additional requirements and caveats:

- **Fractional GPU (`MpsdReady`):** Requires container toolkit `v1.20.1` or
  newer, NVIDIA driver **r615+** baked into the GPU node image, and containerd
  2.0+ with NRI.
- **NAI compatibility:** Disabling DRA is cluster-wide and may affect NAI or
  other workloads on the same cluster that expect DRA GPU resources. Avoid
  other unsupported GPU Operator overrides outside the configuration above.

## Links

- [Install the cluster](https://run-ai-docs.nvidia.com/self-hosted/getting-started/installation/install-using-helm/helm-install)
- [System requirements](https://run-ai-docs.nvidia.com/self-hosted/getting-started/installation/install-using-helm/system-requirements)
