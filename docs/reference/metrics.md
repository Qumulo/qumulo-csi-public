---
title: Metrics
description: Every Prometheus series the driver exports, with type, labels and meaning, how to turn the metrics endpoint on, the chart values that control it, and the ServiceMonitor, alert rules and dashboard the chart can render.
type: reference
areas: [metrics, chart]
requires: []
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 84/88 found; 2 open; 2 unchecked
---

# Metrics

This page lists the Prometheus series the driver exports, and the chart values that turn them on. It is for the platform
administrator or on-call SRE who builds the scrape and the alerts.

## Turning metrics on

- The driver starts no HTTP listener and registers no collectors unless `-metrics-address` (env `METRICS_ADDRESS`) is set.
- The chart leaves `metrics.enabled` off.
- With `metrics.enabled`, the controller pod listens on all interfaces at the controller port.
- The node pod binds the pod IP, which is the node's own address, at the node port.
- The listener serves `/metrics`.
- It also serves `/healthz`, a process-liveness check.
- A listener that fails to start is logged and does not stop the driver's other services.
- Qumulo cluster figures such as reachability and quota usage are the last value an RPC produced; nothing polls the [Qumulo clusters](../glossary.md#cluster-qumulo-kubernetes).
- The replication [recovery point](../glossary.md#recovery-point-qumulo-driver) age is the exception: it is computed at each scrape.
- A timer in the driver retires some series on its own, as the retirement list below describes.
- The chart runs two controller pods by default, set by `controller.replicaCount`.
- Each controller pod has its own registry, so one volume can have series on both pods with different values.
- A target therefore may hold only some of the readings for a volume or a relationship.
- Alerts and dashboard queries need to allow for the same volume appearing once per controller pod.

## Series the driver exports

Every series the driver defines itself starts with `csi_qumulo_`; the table omits the prefix.
The Go and process series keep their own `go_` and `process_` names.
"Controller" means the series is produced by the controller's work. The node binary builds the same registry, but its
comment says the node never calls the REST API.
The replication series appear once the controller has read replication status from a Qumulo cluster.
A volume delete reads that status, so the series do not need replication to be enabled.

| Series | Type | Labels | Measures | Served by |
|---|---|---|---|---|
| `build_info` | gauge | `driver_name`, `version`, `commit`, `build_date`, `go_version` | Always 1; the labels say which build is running. | Both |
| `rpc_total` | counter | `method`, `code` | CSI and csi-addons RPCs served, by gRPC method and status code. | Both |
| `rpc_duration_seconds` | histogram | `method` | Time spent serving an RPC. Not labelled by status code. | Both |
| `rpc_panics_total` | counter | `method` | RPC handlers that panicked and were answered Internal. Any increase is a driver bug. | Both |
| `api_requests_total` | counter | `cluster`, `method`, `path_template`, `status` | Qumulo REST calls. `status="transport"` means the Qumulo cluster never answered. | Controller |
| `api_duration_seconds` | histogram | `cluster`, `method`, `path_template` | Time of one REST round trip. | Controller |
| `api_reachable` | gauge | `cluster` | 1 when the last REST call got an HTTP answer, 0 when it failed at the transport. | Controller |
| `array_info` | gauge | `cluster` | Always 1, one per Qumulo cluster a [StorageClass](../glossary.md#storageclass-kubernetes) of this driver names. | Controller |
| `inventory_class_credential_usable` | gauge | `class`, `cluster`, `reason` | 1 when the last ListVolumes built a credential for the class, 0 when it skipped it. Only ListVolumes sets it, and only with `controller.inventory.enabled`, which is off by default. `reason` is empty at 1, and `forbidden`, `missing` or `unusable` at 0. | Controller |
| `volume_quota_bytes` | gauge | `volume_id`, `volume_name` | Directory quota limit, as of the last RPC that read or wrote it. | Controller |
| `volume_used_bytes` | gauge | `volume_id`, `volume_name` | Bytes used under the quota, as of the last RPC that read it. Absent for a volume whose quota the Qumulo cluster reported without `capacity_usage`. | Controller |
| `volume_replication_protected` | gauge | `volume_id`, `volume_name` | 1 when a replication relationship covers the volume, 0 when none was found. | Controller |
| `cluster_capacity_bytes` | gauge | `cluster` | Total filesystem capacity of a Qumulo cluster, as of the last capacity read the driver made to it. | Controller |
| `cluster_free_bytes` | gauge | `cluster` | Free filesystem capacity of a Qumulo cluster, as of the last capacity read the driver made to it. | Controller |
| `restore_staging_directories_total` | counter | `cluster`, `state` | Restore staging directories left by a restore whose claim was deleted mid-copy; `state` is `abandoned` or `removed`. | Controller |
| `replication_recovery_point_age_seconds` | gauge | `relationship_id`, `role` | Seconds since the recovery point, on the Qumulo cluster's clock once a status request has read that clock, and on the controller's clock before that. This is the [RPO](../glossary.md#rpo-general). Absent until a relationship has completed one job. | Controller |
| `replication_state` | gauge | `relationship_id`, `state` | Always 1, with the reported state as a label. Do not alert on it. | Controller |
| `replication_queued_snapshots` | gauge | `relationship_id` | Policy snapshots waiting to replicate. | Controller |
| `replication_mode` | gauge | `relationship_id`, `mode` | Always 1, with the replication mode as a label: `REPLICATION_CONTINUOUS`, `REPLICATION_SNAPSHOT_POLICY` or `REPLICATION_SNAPSHOT_POLICY_WITH_CONTINUOUS`. Reported by the source end only, so absent for a relationship the controller read only from its target end. | Controller |
| `replication_policy_interval_seconds` | gauge | `relationship_id` | Longest gap between two snapshots of the policy that drives a policy-mode relationship (`REPLICATION_SNAPSHOT_POLICY`); the shortest of those gaps when several policies are linked. Absent for any other mode, and until the controller has read the policy. | Controller |
| Go runtime and process series | various | standard | The standard Go and process collectors, with their usual names. | Both |

Some series are retired when their subject goes quiet:

- Series for one Qumulo cluster are retired after an endpoint has had no call for an hour.
- Replication relationship series for that Qumulo cluster are retired with them.
- Per-volume series are compared with the existing PersistentVolumes every 10 minutes.
- A volume's series are retired only after two passes in a row find no PersistentVolume for it, so up to 20 minutes.
- A pass that cannot list the PersistentVolumes retires nothing.
- A live volume's `volume_replication_protected` reading is dropped once the pod has gone 30 minutes without refreshing it.
- A live volume's `volume_quota_bytes` and `volume_used_bytes` readings are dropped after 30 minutes without a refresh, but only when the PersistentVolume's capacity is larger than the quota the pod last recorded.
- A replication relationship end the pod has not refreshed for 30 minutes is dropped at the same pass.
- `array_info` is refreshed from the StorageClasses at startup and every 5 minutes.

## Chart values

| Value | Default | Effect |
|---|---|---|
| `metrics.enabled` | `false` | Turns the endpoint and the two metrics Services on. |
| `metrics.port.controller` | `29654` | The driver's `/metrics` port in the controller pod. |
| `metrics.port.node` | `29655` | The node's port. It is a host port, because the node pod uses host networking. |
| `metrics.port.provisioner` | `29656` | The provisioner sidecar's own metrics. |
| `metrics.port.resizer` | `29657` | The resizer sidecar's own metrics. |
| `metrics.port.snapshotter` | `29658` | Bound only when `sidecars.snapshotter.enabled` is also true. |
| `metrics.service.annotations` | `{}` | Merged onto both metrics Services, for a Prometheus that discovers by annotation. |
| `metrics.networkPolicy.enabled` | `false` | Renders a NetworkPolicy that admits the controller's metrics ports only from the peers in `metrics.networkPolicy.from`. A second rule admits port `29652` and, with csi-addons enabled, the csi-addons controller port from anywhere. |
| `metrics.networkPolicy.from` | a namespace selector for `monitoring` | NetworkPolicy ingress peers allowed to scrape. The default admits pods in the namespace named `monitoring`. On OpenShift, while the value is still that default, the chart uses the `openshift-user-workload-monitoring` and `openshift-monitoring` namespaces instead. |
| `metrics.forceEnable` | `false` | Renders the ServiceMonitor and PrometheusRule without checking that the `monitoring.coreos.com/v1` CRD exists. |
| `metrics.serviceMonitor.enabled` | `false` | Renders a ServiceMonitor, when the CRD exists or `forceEnable` is set. |
| `metrics.serviceMonitor.interval` | `30s` | Scrape interval. |
| `metrics.serviceMonitor.scrapeTimeout` | `10s` | Scrape timeout. |
| `metrics.serviceMonitor.labels` | `{}` | Extra labels on the ServiceMonitor, for a Prometheus whose `serviceMonitorSelector` needs one. |
| `metrics.prometheusRule.labels` | `{}` | Extra labels on the PrometheusRule. |
| `metrics.prometheusRule.enabled` | `false` | Renders the starter alert rules, with the same CRD guard. |
| `metrics.prometheusRule.recoveryPointAgeSeconds` | `900` | Recovery-point age that counts as too far behind. |
| `metrics.prometheusRule.policyModeRecoveryPointAgeSeconds` | `5400` | The same threshold for policy-mode relationships. |
| `metrics.prometheusRule.unknownModeRecoveryPointAgeSeconds` | `null` | The same threshold for a relationship the controller reads only from its target end. Unset, it uses the `policyModeRecoveryPointAgeSeconds` value. |
| `metrics.prometheusRule.policyIntervalFactor` | `1.5` | When the policy interval is known, the alert threshold is this many intervals, never below `recoveryPointAgeSeconds`. |
| `metrics.prometheusRule.volumeNearQuotaRatio` | `0.9` | Fraction of a volume's quota that counts as nearly full. |
| `metrics.dashboard.enabled` | `false` | Renders the Grafana dashboard as a ConfigMap; needs `metrics.enabled`. |
| `metrics.dashboard.namespace` | `""` | Namespace of the ConfigMap. Empty means the release namespace. |
| `metrics.dashboard.labels` | `grafana_dashboard: "1"` | Labels on the ConfigMap. |
| `metrics.dashboard.annotations` | `{}` | Extra annotations on the ConfigMap. |

What the chart renders when `metrics.enabled` is true:

- A `-controller-metrics` Service for the controller, with a port per scraped container.
- A headless `-node-metrics` Service, so Prometheus gets one target per node.
- A ServiceMonitor that scrapes `/metrics` on those ports, only when `metrics.serviceMonitor.enabled` is also true and the CRD exists or `metrics.forceEnable` is set.

The comments in the chart's `values.yaml` say a NetworkPolicy does not cover the controller's ports when `controller.hostNetwork` is on.
The same comments say it does not cover the node pods, which use host networking.

## Alerts in the starter PrometheusRule

The rule group has these alerts, each on a series above:

| Alert | Fires on | For |
|---|---|---|
| `QumuloCSIArrayUnreachable` | `csi_qumulo_api_reachable == 0` | 5m |
| `QumuloCSICredentialRejected` | any HTTP 401 on `csi_qumulo_api_requests_total` in 10 minutes | 5m |
| `QumuloCSIPrivilegeMissing` | any HTTP 403 on `csi_qumulo_api_requests_total` in 10 minutes, except two path templates | 10m |
| `QumuloCSIProvisioningFailing` | a non-OK `CreateVolume` in `csi_qumulo_rpc_total` | 10m |
| `QumuloCSIReplicationRecoveryPointStale` | recovery-point age above the thresholds, scoped by mode and policy interval | 10m |
| `QumuloCSIVolumeNearQuota` | used bytes over quota bytes above `volumeNearQuotaRatio` | 15m |
| `QumuloCSIVolumeUnprotected` | `csi_qumulo_volume_replication_protected == 0` | 10m |
| `QumuloCSIInventoryClassSkipped` | `csi_qumulo_inventory_class_credential_usable == 0` | 10m |

The recovery-point alert picks its threshold from the mode series, joined on `relationship_id`.
A relationship with a known policy interval uses the interval times `policyIntervalFactor`, never below `recoveryPointAgeSeconds`.
A relationship with a mode other than `REPLICATION_SNAPSHOT_POLICY` uses `recoveryPointAgeSeconds`.
A `REPLICATION_SNAPSHOT_POLICY` relationship uses `policyModeRecoveryPointAgeSeconds`.
A relationship with no mode series uses `unknownModeRecoveryPointAgeSeconds`, which falls back to `policyModeRecoveryPointAgeSeconds`.
A relationship with no age series is not evaluated, so one whose first job has not completed cannot fire this alert.

## Dashboard

A Grafana dashboard file ships in the repository at `docs/assets/qumulo-csi-dashboard.json`.
With `metrics.dashboard.enabled`, the chart loads its own file, `dashboards/qumulo-csi.json`, into a ConfigMap.
The ConfigMap carries the label `grafana_dashboard: "1"` by default.
