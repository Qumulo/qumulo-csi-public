---
title: 'Replication metrics are missing or frozen'
description: Find why the replication series, above all the recovery point age, are absent or stop moving, and fix each cause from the Qumulo privilege to the class setting to a csi-addons leader change.
type: troubleshooting
areas: [replication, metrics]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 50/70 found; 20 open
---

# Replication metrics are missing or frozen

This page is for an on-call SRE or platform administrator whose replication series are not what they should be.
For what healthy looks like, see [Watch replication health and the RPO](../monitor/mo5-watch-replication-health-and-the-rpo.md).
For every series, see [Metrics](../reference/metrics.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- There is no replication series at all.
- The series `csi_qumulo_replication_state` is there, but the recovery point age series is not.
- A reading such as the queue or the state does not change, although the replication changed.
- The age grows without end for a relationship that is replicating, or a series that was there is gone.

## How the series are kept

- The driver refreshes the replication series whenever it reads relationship status on a Qumulo cluster, not on a timer.
- Each status request from the csi-addons controller reads relationship status.
- A volume delete, a volume expansion and a snapshot also read it, to check whether the volume is replicated.
- `ListVolumes` reads it too, but answers only with `controller.inventory.enabled`, which is off by default.
- The age is the exception: it is recomputed at each scrape from the stored recovery point.
- A reading that nothing has refreshed for 30 minutes is dropped from that controller pod, by a pass that runs every 10 minutes.
- A pass that cannot list the PersistentVolumes drops nothing, and the controller log says "metrics: could not list PersistentVolumes to retire gone volumes' series; retrying later".
- If the controller cannot reach the Kubernetes API when it starts, the pass never runs, and the readings stay until the pod restarts.
- The controller log then begins "cannot reach the Kubernetes API, so per-volume series of volumes removed without a DeleteVolume here".
- A reading that no call refreshes keeps its last recovery point, so its age keeps growing until that pass drops it.
- Before that pass drops it, the growing age can trip `QumuloCSIReplicationRecoveryPointStale`, whose default threshold for a relationship reported in a mode other than `REPLICATION_SNAPSHOT_POLICY` is 900 seconds held for 10 minutes.
- verify: with more than one controller pod, whether the csi-addons controller sends all status requests for a relationship to one pod or spreads them over the pods.

## Cause 1: the metrics or the replication service are off

- The chart leaves `metrics.enabled` off.
- The chart passes `-enable-replication` to the driver only when the csi-addons sidecar is enabled.
- Without the sidecar no status request arrives, so the series refresh only when another call reads relationship status; see above.
- `metrics.enabled` makes the driver serve the series, but Prometheus collects them only through a ServiceMonitor or scrape annotations.
- The chart leaves `metrics.serviceMonitor.enabled` off, and renders the ServiceMonitor only when the Kubernetes cluster serves the `monitoring.coreos.com/v1` API or `metrics.forceEnable` is set.
- For a Prometheus that discovers by annotation, set the annotations in `metrics.service.annotations`.
- The alert `QumuloCSIReplicationRecoveryPointStale` needs `metrics.prometheusRule.enabled`, which is off by default and has the same guard.
- Fix: turn on `metrics.enabled`, a way for Prometheus to scrape, `metrics.prometheusRule.enabled` and the csi-addons sidecar; see [Metrics](../reference/metrics.md) and [Install csi-addons for replication](../install/in11-install-csi-addons-for-replication.md).
- verify: that the replication series appear in a scrape of the controller pod after the first status request for a `VolumeReplication`, and the age series only after the first completed job.

## Cause 2: no recovery point yet

- The age series is absent until the relationship has completed one job.
- With no recovery point yet and nothing failed, the status grade is `DEGRADED` with the message "initial sync: no recovery point yet".
- When the driver also finds a failure, such as a state it does not accept, the grade is `ERROR`, and the message lists the failures before "initial sync: no recovery point yet".
- Fix: wait for the first job; the age appears at the next status request after it.
- You should now see the age series for the relationship.

## Cause 3: the token lacks `PRIVILEGE_TIME_READ`

- Reading the time from a Qumulo cluster needs the privilege `PRIVILEGE_TIME_READ`.
- Without it, every status request fails with an error that begins `getvolumereplicationinfo: reading the clock of` and names the Qumulo cluster.
- The relationship is listed before the time is read, so the series for it can still appear.
- If the driver has never read the clock of that Qumulo cluster, it measures the age on the controller's clock instead.
- The starter alert `QumuloCSIPrivilegeMissing` also fires on a 403 from this endpoint, because it leaves out only two other path templates.
- verify: that the recovery point age series appears, on the controller's clock, while the token lacks `PRIVILEGE_TIME_READ`.
- verify: that the `VolumeReplication` shows no fresh last sync time while every status request fails.
- Fix: add `PRIVILEGE_TIME_READ` to the role behind the token on each Qumulo cluster; see [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).
- You should now see status requests succeed and the age move.

## Cause 4: the class has no `schedulingInterval`

- The chart sets `schedulingInterval` on every class it renders, with the default `5m`.
- A class you write by hand needs it too.
- The csi-addons controller reads it to pace its status polls.
- A class without it is polled only at Enable.
- After that one status request, the series refresh only when another call reads the relationship, and the age is absent if the first job had not completed by then.
- The 30-minute window before a reading is dropped is fixed in the driver and does not follow `schedulingInterval`.
- If the csi-addons controller asks for status less often than every 30 minutes, the series can disappear between two requests and come back at the next one.
- Keep `schedulingInterval` well under 30 minutes.
- verify: with a hand-written class that has no `schedulingInterval`, that csi-addons asks for status once.
- Fix: set `schedulingInterval` on the class, as in [Create one replication class per direction](../site-failure/dr3-create-one-replication-class-per-direction.md).
- You should now see the series refresh at each interval.

## Cause 5: the csi-addons controller stopped calling

- When nothing refreshes a relationship for 30 minutes, the series for it are dropped from that pod; see above.
- The chart runs two controller replicas by default, set by `controller.replicaCount`, with `controller.leaderElection` on.
- With `controller.leaderElection` on, the chart passes `--leader-election` to `csi-provisioner`, `csi-resizer`, `csi-snapshotter` and `csi-external-health-monitor-controller`.
- The chart passes no leader-election argument to the `csi-addons` container.
- Each controller pod keeps its own series.
- verify: with several controller replicas, whether the csi-addons sidecar elects a leader, and which pod's sidecar receives the status requests for each `VolumeReplication`.
- verify: that the calls stop when the sidecar is down or the `VolumeReplication` is deleted.
- A controller pod that stops serving a relationship keeps exporting the recovery point it last read, and the age grows by itself until the series are dropped.
- That growth can trip the alert `QumuloCSIReplicationRecoveryPointStale` from that pod.
- Fix: query `csi_qumulo_replication_recovery_point_age_seconds` for the relationship from each controller pod, and read the lowest age as the current one.
- Fix: if a pod keeps a frozen copy because its drop pass does not run, restart that controller pod; readings it no longer refreshes are kept only until a restart.
- verify: that the frozen series of a pod that stops serving a relationship disappear within 40 minutes.
- You should now see the lowest age for the relationship, across the controller pods, stay under your threshold. A pod that no longer serves the relationship can still export a growing age until its series are dropped or the pod restarts.

## Cause 6: the Qumulo cluster does not answer

- When a status request cannot reach the Qumulo cluster, it refreshes no reading, so the readings keep their last values.
- After 30 minutes without a refresh, the drop pass removes them, so the age series disappears and `QumuloCSIReplicationRecoveryPointStale` stops firing while the outage goes on.
- A status request whose volume lookup fails with `Unavailable` is graded `UNKNOWN`, with the error as its message.
- The metric `csi_qumulo_api_reachable` is 0 when the last REST call failed at the transport.
- Fix: restore the network path to the Qumulo cluster; see [Metrics](../reference/metrics.md) for the alert `QumuloCSIArrayUnreachable`.
- You should now see `csi_qumulo_api_reachable` at 1, and the replication series back after the next status request.
