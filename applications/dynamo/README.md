# dynamo

NVIDIA Dynamo Platform operator for distributed LLM inference on NKP.

## Chart Source

| Field | Value |
|-------|-------|
| Upstream Helm repo | `https://helm.ngc.nvidia.com/nvidia/ai-dynamo` |
| Upstream chart | `dynamo-platform` |
| Chart OCI URL | `oci://ghcr.io/nutanix-cloud-native/charts/dynamo-platform` |
| Chart tag | `1.7.0` |
| Helm release name | `dynamo-platform` |
| Target namespace | `dynamo-system` |

The chart reference and pinned tag are defined in
`helmrelease/helmrelease.yaml`.

## Default Configuration

Bare-minimum install: only the cluster-wide Dynamo operator, its webhooks, and
the mandatory upgrade-path preflight Job. Everything else is disabled:

- **NATS** (chart default): optional; the default request and event planes use
  TCP and ZMQ, so KV-aware routing works without it.
- **etcd** (chart default): not needed; workers are discovered through the
  Kubernetes API.
- **Grove and KAI Scheduler** (chart default): only needed for multinode
  deployments and gang scheduling.
- **Snapshot** (chart default): worker checkpoint/restore, an advanced feature
  not needed to serve models.
- **Operator metrics Service, ServiceMonitor, and component PodMonitors**
  (`helmrelease/cm.yaml`): NKP Prometheus only scrapes monitors labeled
  `prometheus.kommander.d2iq.io/select: "true"`, which the chart does not set,
  so the defaults would create monitors that are never scraped. Enable them
  with that label through configuration overrides if metrics or the Planner are
  needed.
- **GPU-discovery RBAC** (`helmrelease/cm.yaml`): in cluster-wide mode it only
  adds a ClusterRole duplicating node access the operator's main ClusterRole
  already has.

## Dependencies

No hard dependencies are declared. `nvidia-gpu-operator` is a soft dependency
because Dynamo workloads need GPU nodes. The NKP GPU Operator allocates GPUs
through DRA (DeviceClass `gpu.nvidia.com`) with the device plugin disabled, so
DGD workers must request GPUs with a `ResourceClaimTemplate` instead of
`nvidia.com/gpu` resource limits.

## Validation Notes

- `nkpVersionSupport` is `>=2.21.0`.
- The operator applies its CRDs through a `crd-apply` init container, not the
  chart's `crds/` directory. CRDs are not removed on uninstall.
- `allowMultipleInstances` is `false`; upstream supports one cluster-wide
  operator per cluster.
- The preflight Job `dynamo-platform-dynamo-operator-check-upgrade-path`
  carries `helm.sh/hook-output-log-policy: hook-failed`. helm-controller before
  v1.7.0 (Flux v2.10) panics when a hook with this annotation fails
  ([fluxcd/helm-controller#1562](https://github.com/fluxcd/helm-controller/issues/1562),
  fixed in [#1604](https://github.com/fluxcd/helm-controller/pull/1604)), and
  the controller restarts repeatedly while the hook keeps failing, blocking
  every HelmRelease on the cluster. NKP 2.20 and current NKP 2.21 builds
  (`kommander-flux` 2.9.5) ship helm-controller v1.6.5. The HelmRelease
  post-renderer strips the annotation; nothing is lost because helm-controller
  does not surface hook logs. Read a failed preflight with
  `kubectl logs -n dynamo-system job/dynamo-platform-dynamo-operator-check-upgrade-path`.
  Post-renderers only apply to hooks under Helm v4 (NKP 2.18+). Remove the
  patch once NKP 2.21 (the minimum supported NKP) ships helm-controller v1.7.0
  or later.

## Testing

- Deployed via Flux (`AppDeployment` -> `HelmRelease`) on an NKP 2.21 workload
  cluster with an NVIDIA A40 managed by NKP's default DRA-only GPU Operator
  (`devicePlugin.enabled=false`, `DeviceClass: gpu.nvidia.com`). Verified:
  - **DRA GPU inference:** vLLM DGD (`Qwen/Qwen3-0.6B`) requesting the GPU via
    `ResourceClaimTemplate` allocated the A40 cleanly and served `/v1/models`
    and `/v1/chat/completions`.
  - **PVC-backed model cache:** mounted a `nutanix-volume` RWO PVC at `HF_HOME`;
    confirmed weights downloaded once to the PVC and were reused on restart
    without re-downloading.
  - **Pod restart/failover:** deleting the worker pod cleanly released and
    re-allocated the DRA `ResourceClaim`, re-mounted the PVC from cache, and
    resumed serving (~2m); deleting the frontend pod recovered and rediscovered
    the worker via Kubernetes discovery (~12s).
- Also validated on an NKP 2.21 GPU cluster with the legacy device plugin
  (`nvidia.com/gpu: 1`) and on an NKP 2.20 CPU-only cluster with the upstream
  mocker DGD.
- Not tested: multinode serving, disaggregated serving, the Planner, upgrades,
  and air-gapped installs.

## Links

- [Dynamo Kubernetes installation guide](https://docs.nvidia.com/dynamo/latest/kubernetes/installation/install-dynamo)
- [Dynamo project](https://github.com/ai-dynamo/dynamo)
- [Platform chart README](https://github.com/ai-dynamo/dynamo/tree/v1.7.0/deploy/helm/charts/platform)
