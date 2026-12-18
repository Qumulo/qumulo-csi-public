---
title: 'Watch replication health and the RPO'
description: Read the replication metrics, the recovery point age and the VolumeReplication grade to know each protected volume is copied inside your RPO, and set the alerts that fire when it is not.
type: howto
areas: [replication, metrics]
requires: ['../site-failure/dr6-confirm-protection-is-working.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 21/35 found; 2 link-only; 12 open
---

# Watch replication health and the RPO

This page is for an on-call SRE or platform administrator who runs volumes protected by [replication](../glossary.md#replication-qumulo-csi-addons).
It shows what to watch each day, what a healthy reading looks like, and which alerts to rely on.
For a first check after you protect a volume, see [Confirm protection is working](../site-failure/dr6-confirm-protection-is-working.md).
For every series and alert, see [Metrics](../reference/metrics.md).
For what the age means, see [Recovery point](../concepts/recovery-point.md).
For the terms, see the [glossary](../glossary.md).

## What a healthy pair looks like

| Signal | Healthy reading |
|---|---|
| `csi_qumulo_replication_recovery_point_age_seconds` | One series for each end that has a recovery point and that the controller has read, with an age inside your [RPO](../glossary.md#rpo-general) target (up to the schedule interval in the policy modes). |
| `csi_qumulo_volume_replication_protected` | 1 for each volume whose status the driver has read, and for each member of a covered group. |
| `csi_qumulo_replication_queued_snapshots` | 0, because a queue above 0 grades the relationship `DEGRADED`. |
| The grade on the `VolumeReplication` | `HEALTHY`, with the relationship's state at the start of the message. |
| The message while a job runs | The relationship's state, with the job's percentage complete added while the job is not idle. |
| The message's age note | "recovery point <age> old; scheduling interval not in the request, lag not graded" at the end of the message, once a recovery point exists and outside a blackout window. |
| `csi_qumulo_replication_state` | A description of the state, not an alarm; do not alert on it. |

## Steps

1. **Turn the metrics and the starter alerts on.**
   Set `metrics.enabled`, and `metrics.prometheusRule.enabled` for the alert rules.
   Without the Prometheus Operator API and without `metrics.forceEnable`, the chart installs no alert rules.
   The chart renders the alert rules only when the Kubernetes cluster serves the `monitoring.coreos.com/v1` API, or when `metrics.forceEnable` is set.
   For a Prometheus Operator, also set `metrics.serviceMonitor.enabled`, which has the same guard.
   For a Prometheus whose `serviceMonitorSelector` needs a label, set `metrics.serviceMonitor.labels`.
   For a Prometheus that discovers by annotation, set `metrics.service.annotations`, which the chart merges onto both metrics Services.
   The chart value reference is [Chart values: metrics](../reference/chart-values-metrics.md).
   You should now see the series in your Prometheus.
   verify: that your Prometheus scrapes the controller's metrics endpoint.

2. **Find the age series.**
   Query `csi_qumulo_replication_recovery_point_age_seconds`, which has the labels `relationship_id` and `role`.
   The series is absent until the relationship has completed one job.
   You should now see one series for each end of each relationship that the controller has read.
   If a series you expect is absent or does not move, see [Replication metrics are missing or frozen](../fix/fx21-replication-metrics-missing-or-frozen.md).

3. **Read the age as the achieved RPO.**
   The age is the seconds since the recovery point.
   The driver measures it on the Qumulo cluster's clock once a status request has read that clock, and on the controller's clock before that.
   The age is computed when Prometheus scrapes, not when the driver last read the relationship.
   Compare it with the RPO you chose; for what to expect in each mode, see [Choose a replication mode and the RPO it gives](../evaluate/ev9-choose-a-replication-mode-and-the.md).
   In a policy mode, a healthy age climbs to about the snapshot schedule interval before every step.
   You should now see an age that stays under your target, apart from that climb.

4. **Read the mode and the interval.**
   The series `csi_qumulo_replication_mode` carries the replication mode as a label and is reported by the source end only.
   The series `csi_qumulo_replication_policy_interval_seconds` carries the longest gap between two snapshots of the snapshot policy.
   It exists only for a relationship in mode `REPLICATION_SNAPSHOT_POLICY` with a linked policy.
   With several linked policies, it carries the shortest of their gaps, because the recovery point steps whenever any of them replicates.
   The driver reads the interval from the source end: on this controller's own Qumulo cluster when it holds the source, or on the peer when the driver could consult the peer.
   The driver reads the policy schedule only during a status request, and reuses what it read for 5 minutes.
   When the driver cannot read one of the linked policies, it reports no new interval and logs that only at debug level.
   With no interval series, the alert falls back to the fixed thresholds in step 8.
   Join them to the age on `relationship_id` to scope your own alert by mode.
   You should now see a mode for each relationship that this controller has read from its source end.

5. **Watch the queue.**
   The series `csi_qumulo_replication_queued_snapshots` counts policy snapshots waiting to replicate.
   A number that climbs and does not fall means the source cannot keep up.
   You should now see a value of 0 for a relationship that keeps up.

6. **Watch the protected series.**
   The series `csi_qumulo_volume_replication_protected` is 1 when the driver last found a relationship covering the volume and 0 when it found none.
   A relationship whose local end is `ENDED`, because the other Qumulo cluster deleted its half, counts as none: the series reads 0.
   The grade for that volume is `ERROR` with "state ENDED".
   The starter alert `QumuloCSIVolumeUnprotected` fires on a value of 0.
   A controller pod drops this series for a volume that no status request has refreshed for 30 minutes, so the alert can resolve without anything being fixed.
   You should now see a 1 for each protected volume whose status the driver has read.
   The `VolumeReplication` object can still report healthy when the series is 0, so trust the series for this.

7. **Cross-check the grade on the VolumeReplication.**
   `DEGRADED` with the message "initial sync: no recovery point yet" is normal until the first job completes.
   When the driver can read the peer's end, a grade of `ERROR` includes two writable copies, which the driver calls split brain.
   From the source end, the driver reads the peer only when the request's secrets hold a token for the peer's address.
   From the target end, the driver cannot identify the peer, so it skips the split-brain check.
   A skipped check shows only in a debug log, so two writable copies can still grade `HEALTHY`.
   `DEGRADED` also covers a state of `RECONNECTING`, `REESTABLISHING` or `DISCONNECTING`.
   `DEGRADED` also covers an error from the last job on an `ESTABLISHED` relationship.
   From the source end, while the peer is not promoted, `DEGRADED` also covers drift in the peer's replica exports and quota.
   That drift is a replica export that is missing or mismatched, or one that is read-write and not this driver's, or one the driver could not set read-only.
   It is also peer exports that cannot be read, and a missing replica quota on the peer.
   `DEGRADED` also covers a peer that cannot be reached, with "peer <address> unreachable".
   `DEGRADED` also covers a source end that reads `DISCONNECTED` while the peer's target end is `ESTABLISHED`, as the ends catch up after a reconnect.
   When the Qumulo cluster cannot be reached while the driver resolves the volume, the grade is `UNKNOWN` and the message is the error.
   When the Qumulo cluster's clock cannot be read later in the same request, the status request fails with an error and carries no grade.
   When the driver finds no relationship for the volume, the status request fails with `FailedPrecondition` and carries no grade.
   The status request carries no class parameters, so its grade does not depend on the age, and the message notes the age instead.
   From the source end, while the peer is not promoted, a status request can change the peer: it sets a read-write replica export that this driver made there to read-only.
   For a group, the same status request also stages quotas on the peer for members added late.
   You should now see `HEALTHY` and a message that starts with the relationship's state.
   verify: where the csi-addons controller shows the grade and message on the `VolumeReplication`.

8. **Rely on the age alert.**
   The starter alert `QumuloCSIReplicationRecoveryPointStale` fires when the age stays above its threshold for 10 minutes.
   The threshold for a continuous relationship is `metrics.prometheusRule.recoveryPointAgeSeconds`, which is 900 seconds by default.
   The threshold for a policy-mode relationship is `metrics.prometheusRule.policyModeRecoveryPointAgeSeconds`, which is 5400 seconds by default.
   When the controller has read the policy's schedule interval, the threshold is the interval times `metrics.prometheusRule.policyIntervalFactor`, never below the first value.
   `metrics.prometheusRule.policyIntervalFactor` is 1.5 by default.
   The chart's notes say to set `metrics.prometheusRule.policyModeRecoveryPointAgeSeconds` to about 1.5 times the longest `snapshotSchedule` interval among your policy-mode classes.
   The chart's notes say the 5400-second default suits an hourly schedule and a daily schedule needs about 129600.
   Without the interval series, a policy-mode relationship on a longer schedule can fire the alert while healthy.
   A controller that reads a relationship only from its target end, and cannot consult the peer, has no mode or interval for it.
   For such a relationship the threshold is `metrics.prometheusRule.unknownModeRecoveryPointAgeSeconds`, which defaults to the policy-mode value.
   The chart's notes say to set it to `metrics.prometheusRule.recoveryPointAgeSeconds` when all your relationships are continuous.
   You should now see the alert in your Alertmanager when an age passes its threshold and stays there.
   verify: that the alert fires on a real pair when replication is stopped on the source Qumulo cluster.

## What the readings cannot tell you

- The driver refreshes the replication series whenever it reads relationship status on a Qumulo cluster, not on a timer.
- A status request for a volume looks up that volume's relationship.
- A volume delete, a volume expansion and a snapshot also read it, to check whether the volume is replicated.
- `ListVolumes` reads it too, but answers only with `controller.inventory.enabled`, which is off by default.
- Only the age is recomputed at each scrape.
- A controller pod drops an age reading that no status request has refreshed for 30 minutes, in a pass that runs every 10 minutes.
- A pass that cannot list the PersistentVolumes drops nothing, and the next pass tries again.
- The 30-minute window is fixed in the driver, and no chart value changes it.
- If the csi-addons controller asks for status less often than every 30 minutes, a series can disappear between two requests.
- The chart installs two controller replicas by default, so expect this case on defaults.
- A pod that stops serving a relationship goes on exporting the recovery point it last read until the 30-minute drop, and its age grows at every scrape.
- The csi-addons sidecar elects its own leader, so a leadership change leaves the previous leader's copy in that state.
- On a continuous relationship, that frozen copy can pass 900 seconds and fire `QumuloCSIReplicationRecoveryPointStale` before it is dropped.
- That frozen copy clears itself within the drop window, so a stale alert on one relationship from a single pod can be a leftover copy.
- An age that is absent matches no alert, so a missing series needs its own check; see step 2.
- A volume with no `VolumeReplication` is not replicated by design, and no rule alerts on its absent series.
- verify: that your Prometheus keeps the series of each controller pod apart, so you can tell a leftover copy from a real lag.

## Where to go next

- [Replication metrics are missing or frozen](../fix/fx21-replication-metrics-missing-or-frozen.md)
- [Know what a forced failover loses](../site-failure/dr12-know-what-a-forced-failover-loses.md)
