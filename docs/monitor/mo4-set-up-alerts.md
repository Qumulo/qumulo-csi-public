---
title: 'Set up alerts'
description: Turn on the chart's starter Prometheus alert rules, route them to your Alertmanager, tune their thresholds, and learn what each of the eight alerts means and what to do when it fires.
type: howto
areas: [metrics, chart]
requires: ['mo2-turn-on-the-driver-s-metrics.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 24/34 found; 2 link-only; 8 open
---

# Set up alerts

This page is for an on-call SRE whose Prometheus already scrapes the driver, as set up in [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md).
It turns on the chart's starter alert rules and tunes them.
It then lists what the chart's rules say to do for each alert.
For the replication alerts in depth, see [Watch replication health and the RPO](mo5-watch-replication-health-and-the-rpo.md).
For every series and chart value, see [Metrics](../reference/metrics.md) and [Chart values: metrics](../reference/chart-values-metrics.md).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`.

## What to know first

- The rules are a PrometheusRule object, which needs the Prometheus Operator.
- The group is named `qumulo-csi-driver`, and it holds eight alerts.
- Every alert expression names a series that the driver exports.
- A gauge from a Qumulo cluster is the last value a call produced, and nothing polls the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes).
- The driver's liveness probe never contacts a Qumulo cluster, so a ready pod does not replace these alerts.

## Steps

1. **Turn the rules on.** Put this in your values file, with `metrics.enabled` set to `true`.

   ```yaml
   metrics:
     enabled: true
     prometheusRule:
       enabled: true
   ```

   `metrics.prometheusRule.enabled` is `false` by default.
   The chart renders the PrometheusRule only when the `monitoring.coreos.com/v1` CRD exists, or when `metrics.forceEnable` is `true`.
   Set `metrics.forceEnable` for `helm template` into a GitOps repository, because the render sees no Kubernetes cluster.
   Then run `helm upgrade` as in [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md).
   You should now see the object in the release namespace.

   ```sh
   kubectl -n qumulo-csi get prometheusrule qumulo-csi-qumulo-csi-driver-metrics
   ```

2. **Let your Prometheus select the rules.**
   If your Prometheus selects rules by label, add that label under `metrics.prometheusRule.labels`.
   The chart creates the PrometheusRule in the release namespace.
   verify: that your Prometheus Operator's rule namespace selector includes the release namespace, because the Operator does the selecting.
   You should now see the group `qumulo-csi-driver` on the rules page of your Prometheus.
   verify: that the group is listed, and that its eight alerts are `inactive` on a healthy install.

3. **Route the alerts.**
   The alerts carry the label `severity`, which is `critical` for `QumuloCSIArrayUnreachable` and `QumuloCSICredentialRejected`, and `warning` for the other six.
   Route on that label in your Alertmanager configuration.
   You should now see a test alert reach the receiver that you chose for each severity.
   verify: with a test alert in your Alertmanager, because the chart sets no routing.

4. **Know what each alert means.**
   The table gives the condition, how long it must hold, and what to do.
   Each alert's own description carries similar text.
   The three Qumulo cluster alerts carry the `cluster` label.
   `QumuloCSIProvisioningFailing` is summed by `code` only, so it names no Qumulo cluster or class.
   For a provisioning alert, find the failing class and Qumulo cluster in the controller log.
   The two volume alerts carry `volume_name`, and `QumuloCSIInventoryClassSkipped` carries `class` and `reason`.

   | Alert | Fires when | For | What to do |
   |---|---|---|---|
   | `QumuloCSIArrayUnreachable` | `csi_qumulo_api_reachable` is 0 | 5m | The last call failed in DNS, TCP, TLS or a timeout. Check the Qumulo cluster, the network path and the certificate chain. |
   | `QumuloCSICredentialRejected` | Any call was answered 401 in the last 10m | 5m | A token in a Secret that names the Qumulo cluster expired or was revoked. Replace the token in the Secret. |
   | `QumuloCSIPrivilegeMissing` | A call other than a file ID resolve or a file aggregates read was answered 403 in the last 10m | 10m | A token lacks a privilege. The error of the operation names it. |
   | `QumuloCSIProvisioningFailing` | A `CreateVolume` call ended in a code other than `OK` | 10m | PVCs stay Pending. The `code` label says what kind of failure it is. |
   | `QumuloCSIReplicationRecoveryPointStale` | The recovery point age is above its threshold | 10m | A failover now would lose the data written since the recovery point. |
   | `QumuloCSIVolumeNearQuota` | Used bytes over quota bytes is above `volumeNearQuotaRatio` | 15m | Expand the PVC. |
   | `QumuloCSIVolumeUnprotected` | `csi_qumulo_volume_replication_protected` is 0 | 10m | No replication relationship covers the volume. |
   | `QumuloCSIInventoryClassSkipped` | `csi_qumulo_inventory_class_credential_usable` is 0 | 10m | The `reason` label says why the class is left out of `ListVolumes`: `forbidden` is a Secret the release does not name (add it to `rbac.extraSecrets` or set `rbac.clusterWideSecrets`), `missing` is a Secret that does not exist, `unusable` is a class with no Secret or a Secret with no token key. |

5. **Read the 401 and 403 alerts as a pair.**
   A 401 or a 403 proves that the Qumulo cluster answered, so neither one turns `csi_qumulo_api_reachable` to 0.
   `QumuloCSIPrivilegeMissing` leaves out two calls: resolving file IDs and reading a file's aggregates.
   For the privilege list, see [Prepare the Qumulo cluster](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
   You should now see the `path_template` label on a firing `QumuloCSIPrivilegeMissing` alert name the call that was refused.

6. **Read the provisioning alert by its code.**
   The `code` label of `QumuloCSIProvisioningFailing` is the gRPC code of the failed `CreateVolume`.
   `InvalidArgument` is a bad StorageClass parameter or volume name, as the alert's own description says.
   `Unavailable` is a Qumulo cluster that did not answer, which the provisioner retries.
   `FailedPrecondition` is a managed path that does not exist on the Qumulo cluster, or a store root that must be created first, which needs an operator action and not a retry.
   `ResourceExhausted` is a restore over the cap of 50,000 entries (files plus directories) or 2 TiB.
   `OutOfRange` is a restore into a PVC smaller than the snapshot's data, and the message names the size to request.
   `Aborted` is a restore that ran out of budget and resumes on retry, and is a problem only if it never stops.
   `Internal` is anything the driver did not expect, and its cause is written only in the controller log.
   You should now be able to choose between the controller log and the Qumulo cluster as the next place to look.

7. **Tune the thresholds you need.**
   `metrics.prometheusRule.volumeNearQuotaRatio` is `0.9` by default.
   The three recovery point thresholds and their factor are in [Watch replication health and the RPO](mo5-watch-replication-health-and-the-rpo.md).
   Change the values in your values file and run `helm upgrade`.
   You should now see the new number in the expression of the rule on your Prometheus.

## What the alerts cannot tell you

- The driver retires the reading behind `QumuloCSIArrayUnreachable` after an hour with no call to that Qumulo cluster.
- The same retirement deletes the request counters, so the 401 and 403 alerts clear too.
- A cleared alert does not show that the Qumulo cluster recovered.
- The alert is not a monitor of the Qumulo cluster itself, so use Qumulo's own monitoring for that.
- An age that is absent matches no recovery point alert, so a missing series needs its own check.
- `QumuloCSIVolumeUnprotected` fires only on a series that reads 0, so a volume with no series raises no alert.
- A volume whose quota the Qumulo cluster reports without `capacity_usage` has no `csi_qumulo_volume_used_bytes` series, so `QumuloCSIVolumeNearQuota` cannot fire for it.
- `QumuloCSIVolumeNearQuota` is as fresh as the last call that read the quota, and is not a sample.
- The chart deploys no caller of `ListVolumes`, so `QumuloCSIInventoryClassSkipped` can fire only if something calls it and `controller.inventory.enabled` is `true`.
- verify: that `QumuloCSIArrayUnreachable` fires on a Qumulo cluster that you make unreachable, and `QumuloCSICredentialRejected` on a token that you revoke, in a test Kubernetes cluster.

## Where to go next

- [Install the dashboard](mo3-install-the-dashboard.md)
- [Watch replication health and the RPO](mo5-watch-replication-health-and-the-rpo.md)
