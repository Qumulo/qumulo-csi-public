---
title: 'Chart values: metrics'
description: The values of the qumulo-csi-driver Helm chart that configure the driver's metrics ports, ServiceMonitor, PrometheusRule and dashboard, with each key's meaning, default and limits.
type: reference
areas: [chart]
requires: []
---

# Chart values: metrics

The release-wide values, images and Qumulo connection are in [Chart values](chart-values.md).

## Metrics

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `metrics.enabled` | Serves `/metrics` on the driver and creates the metrics Services. | `false` | - |
| `metrics.forceEnable` | Renders the ServiceMonitor and PrometheusRule without checking for the CRD. | `false` | - |
| `metrics.port.controller`, `.node`, `.provisioner`, `.resizer`, `.snapshotter` | Metrics ports. | `29654`, `29655`, `29656`, `29657`, `29658` | 1 to 65535. |
| `metrics.service.annotations` | Annotations on both Services. | `{}` | - |
| `metrics.networkPolicy.enabled`, `.from` | A NetworkPolicy for the controller pod's metrics ports. | `false`; peers: namespace `monitoring` | A list of objects. |
| `metrics.serviceMonitor.enabled`, `.interval`, `.scrapeTimeout`, `.labels` | A ServiceMonitor. | `false`, `30s`, `10s`, `{}` | One whole number followed by `ms`, `s`, `m` or `h`. |
| `metrics.prometheusRule.enabled`, `.labels` | A PrometheusRule. | `false`, `{}` | - |
| `metrics.prometheusRule.recoveryPointAgeSeconds` | [Recovery point](../glossary.md#recovery-point-qumulo-driver) age that raises the alert. | `900` | At least 1. |
| `metrics.prometheusRule.policyModeRecoveryPointAgeSeconds` | The same, for policy-mode relationships. | `5400` | At least 1. |
| `metrics.prometheusRule.unknownModeRecoveryPointAgeSeconds` | The same, when the mode is unknown. | `null` | Null or at least 1. |
| `metrics.prometheusRule.policyIntervalFactor` | Schedule intervals counted as the policy threshold. | `1.5` | Greater than 1. |
| `metrics.prometheusRule.volumeNearQuotaRatio` | Quota fraction that counts as nearly full. | `0.9` | Above 0, at most 1. |
| `metrics.dashboard.enabled`, `.namespace`, `.labels`, `.annotations` | A Grafana dashboard ConfigMap. | `false`, release namespace, `grafana_dashboard: "1"`, `{}` | `namespace` empty or a DNS label. |
| `metrics.dashboard.uid`, `.title` | The dashboard's uid and title. | `""`: `qcsi-<namespace>-<release>` (hashed past 40 characters) and `Qumulo CSI driver (<namespace>/<release>)` | Set per cluster when clusters share a Grafana and the namespace and release name. |

The ServiceMonitor, PrometheusRule, NetworkPolicy and dashboard ConfigMap are rendered only when `metrics.enabled` is true.

The chart renders the ServiceMonitor and the PrometheusRule only when the `monitoring.coreos.com/v1` CRD is present or `metrics.forceEnable` is set.

The chart's notes say `metrics.forceEnable` is meant for `helm template` into a GitOps repo, where the CRD exists on the target cluster but not on the machine that renders.

The node pod's metrics listener binds to the pod's own IP address.

The node pod runs on the host network, so `metrics.port.node` is a host port on every node.

The chart refuses the install when another DaemonSet already holds `metrics.port.node`, for example a second release of this chart.

A second release of this chart needs its own `metrics.port.node`.

The chart refuses a metrics port that equals the controller's liveness-probe port 29652, `node.healthPort` or `node.registrarHealthPort`.

The chart also refuses a metrics port that equals `sidecars.csiAddons.controllerPort`, when `controller.hostNetwork` and `sidecars.csiAddons.enabled` are on.

The chart refuses two equal metrics ports.

The chart checks the provisioner, resizer and snapshotter ports even when `metrics.enabled` is false.

The chart checks the controller and node ports only when `metrics.enabled` is true.

The `metrics.port.snapshotter` port is in the Service and the NetworkPolicy only when `sidecars.snapshotter.enabled` is true.

The NetworkPolicy selects only the controller pods.

The chart's notes say a NetworkPolicy does not cover the node pods, which run on the host network.

The NetworkPolicy leaves port 29652 open to every source.

The NetworkPolicy leaves `sidecars.csiAddons.controllerPort` open to every source when `sidecars.csiAddons.enabled` is true.

On OpenShift, when `metrics.networkPolicy.from` is left at the chart default, the chart replaces it with the `openshift-user-workload-monitoring` and `openshift-monitoring` namespaces.

When the controller has read a policy-mode relationship's schedule interval, the threshold is `policyIntervalFactor` times that interval, never below `recoveryPointAgeSeconds`.

That interval-based threshold replaces the two fixed policy and unknown-mode thresholds.

When `unknownModeRecoveryPointAgeSeconds` is null, the chart uses `policyModeRecoveryPointAgeSeconds` in its place.

