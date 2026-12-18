---
title: 'Chart values: controller and sidecars'
description: The values of the qumulo-csi-driver Helm chart that configure the controller pod and the sidecar containers, with each key's meaning, default and limits.
type: reference
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 57/59 found; 2 open
---

# Chart values: controller and sidecars

The release-wide values, images and Qumulo connection are in [Chart values](chart-values.md).

## Sidecars

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `sidecars.<name>.image` | Image of the [sidecar](../glossary.md#sidecar-kubernetes): provisioner, resizer, livenessProbe, nodeDriverRegistrar, snapshotter, healthMonitor or csiAddons. | Pinned by tag and digest. | Needs a tag or a digest; the tag `latest` is refused, enabled or not. |
| `sidecars.<name>.extraArgs` | Further flags appended to the sidecar. Not for the liveness probe. | None. | Each starts with `--`. For the snapshotter only, `--snapshot-name-prefix` is refused. |
| `sidecars.provisioner.extraCreateMetadata` | Adds the PVC and PV names to CreateVolume. | `true` | - |
| `sidecars.provisioner.timeout`, `sidecars.resizer.timeout`, `sidecars.snapshotter.timeout` | Sidecar call timeout. | `60s` | A zero duration is refused. |
| `sidecars.capacity.enabled` | Storage capacity reporting. | `false` | - |
| `sidecars.snapshotter.enabled` | Runs csi-snapshotter. | `false` | Needed before any `volumeSnapshotClasses` entry renders. |
| `sidecars.snapshotter.snapshotNamePrefix` | Prefix the sidecar and the driver use to recognise snapshots. | `snapshot` | Not empty, no whitespace or `/`. |
| `sidecars.csiAddons.enabled` | Runs the csi-addons sidecar, for replication. | `false` | Needed before any `volumeReplicationClasses` entry renders. |
| `sidecars.csiAddons.controllerPort` | Port the csi-addons controller reaches the sidecar on. | `9070` | 1 to 65535. |
| `sidecars.csiAddons.revertSnapshotRetention` | How long the array keeps the snapshot taken before a revert. | `168h` | A Go duration. |
| `sidecars.healthMonitor.enabled` | Runs the external health monitor. | `false` | Needs `controller.inventory.enabled`. |
| `sidecars.healthMonitor.timeout`, `.monitorInterval` | Monitor call timeout and poll interval. | `15s` and `5m` | - |

- The chart's notes say the snapshot sidecar cannot start without the VolumeSnapshot CRDs and the snapshot controller, which an administrator installs once.
- The chart's notes say the csi-addons sidecar cannot start without the csi-addons CRDs and controller.
- The chart's notes say a sidecar that cannot start leaves the controller pod un-Ready and stops provisioning, because every container shares one pod.
- The chart's notes check the snapshot prerequisites with `kubectl get crd | grep snapshot` and `kubectl get pods -A | grep snapshot-controller`.
- The chart's notes check the csi-addons prerequisites with `kubectl get crd | grep csiaddons` and `kubectl get pods -A | grep csi-addons-controller`.
- The driver treats a snapshot whose name does not start with `snapshotNamePrefix` followed by `-` as one it did not make.
- Deleting such a foreign snapshot needs `allowForeignSnapshotDelete` in the deletion Secret.
- Changing `snapshotNamePrefix` on a release that has snapshots makes those snapshots foreign.
- With `sidecars.csiAddons.revertSnapshotRetention` set to `0s`, the revert snapshots never expire.
- The driver refuses a negative `revertSnapshotRetention`.
- The chart's notes say that after a reconnect, a resync reports ready only once the revert snapshot has its expiry, which takes up to 2 minutes.
- With `controller.hostNetwork` and `sidecars.csiAddons.enabled`, the chart refuses a `controllerPort` already used by the controller's livenessprobe on `29652`, by `node.healthPort` or `node.registrarHealthPort`, or by a metrics port.
- With `controller.hostNetwork`, the chart also refuses a `controllerPort` that another DaemonSet on the Kubernetes cluster holds as a host port.
- The chart's notes say the `CSIStorageCapacity` objects from `sidecars.capacity.enabled` are informational, because every StorageClass the chart renders uses `volumeBindingMode: Immediate`.
- A StorageClass whose provisioner Secret reference contains `${`, such as `${pvc.namespace}`, cannot report capacity: its GetCapacity call fails.
- The chart's notes say Kubernetes records health on the PVC only from 1.37, with the `CSIVolumeHealth` feature gate on the API server.
- The chart's notes say the health monitor on Kubernetes 1.36 runs and records nothing.

## Controller

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `controller.replicaCount` | Controller replicas. | `2` | At least 1. |
| `controller.leaderElection` | [Leader election](../glossary.md#leader-election-kubernetes) between replicas. | `true` | Off with more than one replica is refused. |
| `controller.leaderElectionTimings` | `leaseDuration`, `renewDeadline`, `retryPeriod`. | `{}` | Durations with `ms`, `s`, `m` or `h`. |
| `controller.podDisruptionBudget.enabled` | A PodDisruptionBudget for the controller. | `true` | Rendered only with more than one replica. |
| `controller.hostNetwork` | Runs controller pods on the node network. | `false` | On OpenShift, a controller SCC whose name starts with `restricted` is refused. |
| `controller.dnsPolicy` | The pod's `dnsPolicy`. | Empty. | Empty, `ClusterFirst`, `ClusterFirstWithHostNet`, `Default` or `None`. |
| `controller.inventory.enabled` | Lets ListVolumes and ControllerGetVolume find the Qumulo clusters from the classes. | `false` | - |
| `controller.logLevel`, `node.logLevel` | Driver log level. | `info` | `debug`, `info`, `warn` or `error`. |
| `controller.resources`, `.sidecarResources`, `.provisionerResources`, `.resizerResources` | Container resources. | Memory limit equals request: `1Gi`, `128Mi`, `512Mi`, `256Mi`. | - |
| `controller.priorityClassName` | The pod's PriorityClass. | `system-cluster-critical` | - |
| `controller.proxy.httpsProxy`, `.httpProxy`, `.noProxy` | Proxy for calls to the Qumulo REST API. | Empty. | - |
| `controller.terminationGracePeriodSeconds` | Time before the pod is killed. | `90` | - |
| `controller.securityContext` | Container security context. | Non-root, uid and gid `65532`, read-only root. | - |
| `controller.podSecurityContext` | Pod-level security context. | `seccompProfile` type `RuntimeDefault`. | The schema accepts `RuntimeDefault`, `Unconfined` or `Localhost`. |
| `controller.nodeSelector`, `.tolerations`, `.affinity`, `.podAnnotations`, `.strategy`, `.topologySpreadConstraints` | Scheduling and rollout. | Empty. | - |

- With `controller.leaderElection` off, the chart's default Deployment strategy is `Recreate`.
- With `controller.hostNetwork`, the chart adds required hostname anti-affinity between the replicas, unless `controller.affinity` is set.
- With `controller.hostNetwork` and leader election on, the chart's default strategy is a rolling update with `maxSurge` `0`.
- The chart's notes say a NetworkPolicy does not cover the ports of a `hostNetwork` pod.
- With `controller.dnsPolicy` empty and `controller.hostNetwork` on, the chart renders `ClusterFirstWithHostNet`.
- The controller's shutdown first drains in-flight RPCs for 10 seconds.
- While a planned promote is in flight, the controller's shutdown then waits up to 75 seconds more.
- The default `controller.terminationGracePeriodSeconds` of `90` covers both waits.
- On OpenShift, the chart drops `runAsUser` and `runAsGroup` from `controller.securityContext` when `openshift.assignControllerUID` is `true`.
- On OpenShift, the chart also drops them when `openshift.assignControllerUID` is `auto` and `openshift.controllerSCC` starts with `restricted` or `hostnetwork`.
- The chart renders `NO_PROXY` only when `controller.proxy.httpsProxy` or `controller.proxy.httpProxy` is set.
- When it renders `NO_PROXY`, the chart appends `.svc`, `.cluster.local` and `$(KUBERNETES_SERVICE_HOST)` to `controller.proxy.noProxy`.
- With `controller.inventory.enabled` off, ListVolumes and ControllerGetVolume return `FailedPrecondition`.
- With `controller.inventory.enabled` on, the controller reads the provisioner Secret of each StorageClass.
