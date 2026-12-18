---
title: Confirm protection is working
description: Check that each protected volume has a recovery point, a healthy VolumeReplication status, a recovery point age within your target and no unprotected alert.
type: howto
areas: [replication, metrics]
requires: ['dr4-protect-selected-volumes.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 26/39 found; 2 link-only; 11 open
---

# Confirm protection is working

This page is for a platform administrator or on-call SRE who has [protected volumes](dr4-protect-selected-volumes.md).
It shows what to read to know that each volume is being copied to the peer Qumulo cluster.
For what the numbers mean, see [Recovery point](../concepts/recovery-point.md).
For every series and alert, see [Metrics](../reference/metrics.md).
For the terms, see the [glossary](../glossary.md).

## What the driver reports

- The csi-addons controller asks the driver for each [VolumeReplication](../glossary.md#volumereplication-csi-addons)'s status.
- The driver answers with a grade, a message, the last sync time, the duration of the last job and the bytes it moved.
- The last sync time is the [recovery point](../glossary.md#recovery-point-qumulo-driver), and it is left unset when the relationship has none.
- With no recovery point yet and nothing failed, the grade is `DEGRADED` with the message "initial sync: no recovery point yet".
- When the driver also finds a failure, the grade is `ERROR`, and the message lists the failures before the degraded findings.
- A healthy grade carries the relationship's state as its message, with the job's percentage complete added while a job runs.
- The message also carries "recovery point <age> old; scheduling interval not in the request, lag not graded", whatever the grade, except while the relationship is inside a blackout window or has no recovery point.
- The status request carries no class parameters, so the driver reports the recovery point age and does not grade it.
- When the driver can read the peer's end, a grade of `ERROR` includes two writable copies, which the driver calls split brain.
- From the source end, the driver reads the peer only when the request's secrets hold a token for the peer's address.
- From the target end, the driver cannot identify the peer, so it skips the split-brain check and says so only in a debug log.
- A peer that cannot be reached makes the grade `DEGRADED` with "peer <address> unreachable".
- When the Qumulo cluster cannot be reached while the driver resolves the volume, the grade is `UNKNOWN` and the message is the error; retry once the Qumulo cluster answers.
- From the source end, while the peer is not promoted, a status request can change the peer: it sets a read-write replica export that this driver made there to read-only.
- For a group, the same status request also stages quotas on the peer for members added late.
- When the driver finds no relationship for the volume, the status request fails with `FailedPrecondition`.

## Steps

1. **List the VolumeReplication objects.** For Acme, the namespace is `acme-apps`.

   ```sh
   kubectl -n acme-apps get volumereplication
   ```

   You should now see `orders-db-vr` and `orders-files-vr`, one for each protected claim.
   verify: the columns that `kubectl` prints for a `VolumeReplication`, and the state each shows on a healthy pair.

2. **Read the last sync time.**

   ```sh
   kubectl -n acme-apps get volumereplication orders-db-vr -o jsonpath='{.status.lastSyncTime}'
   ```

   You should now see a time once the first job has completed, and a later time on each check.
   Until then the driver reports no last sync time.
   Enable does not wait for the first copy.
   verify: that the csi-addons controller copies the driver's last sync time, duration and bytes into `.status` of the `VolumeReplication`, and the field names it uses.

3. **Read the grade and its message.**
   You should now see a healthy grade, or the message that names what is wrong.
   Treat `DEGRADED` with "initial sync: no recovery point yet" as normal until the first job completes.
   verify: where the controller shows the grade and message on the `VolumeReplication`.

4. **Turn on the metrics if they are off.**
   Set the chart value `metrics.enabled`, and `metrics.prometheusRule.enabled` for the starter alerts; see [Metrics](../reference/metrics.md).
   You should now see the series in your Prometheus.
   verify: that your Prometheus scrapes the controller's metrics endpoint.

5. **Check the recovery point age.**
   The series is `csi_qumulo_replication_recovery_point_age_seconds`, with the labels `relationship_id` and `role`.
   It is the seconds since the recovery point.
   The driver measures it on the Qumulo cluster's clock once it has read that clock, and on the controller's clock before that.
   It is absent until the relationship has completed one job.
   You should now see one series for each relationship and role, not one for each volume, and an age that stays below your RPO target.
   Volumes in one group share the group's relationship, so they share its series.
   To map a `relationship_id` to a volume, read the controller log line "relationship assessed", which names both.
   For what age to expect in each replication mode, see [Choose a replication mode and the RPO it gives](../evaluate/ev9-choose-a-replication-mode-and-the.md).

6. **Check the protected series.**
   The series is `csi_qumulo_volume_replication_protected`, with the labels `volume_id` and `volume_name`.
   It is 1 when the driver last found a relationship covering the volume, and 0 when it looked and found none.
   A relationship whose local end is `ENDED`, because the other Qumulo cluster deleted its half, counts as none: the series reads 0.
   The grade for that volume is `ERROR` with "state ENDED".
   You should now see a 1 for each volume you protected.
   The starter alert `QumuloCSIVolumeUnprotected` fires on a value of 0.
   Its description says the `VolumeReplication` object may still report healthy, so do not trust the object for this.

7. **Confirm the alert will fire.**
   A volume that no status request covers has no protected series, and the chart carries no rule for an absent series.
   A member of a protected group gets the series from its group's status request.
   You should now see that an unprotected volume you never named raises no alert, which is by design.
   An age that is absent matches no alert either, so check step 5 by hand.

8. **Spot-check the replica on the peer.**
   The replica is read-only until a promote.
   verify: whether an administrator can mount the replica read-only on the peer Qumulo cluster to read a file, and how.

## If a series is absent or stops moving

- The driver refreshes the replication series whenever it reads relationship status on a Qumulo cluster, not on a timer.
- For a protected volume, each status request from the csi-addons controller reads its relationship's status, so it refreshes that relationship's series. For a volume with no relationship, the driver remembers that for a short time, and a poll in that time reads nothing.
- A volume delete, a volume expansion and a snapshot also read it, to check whether the volume is replicated.
- `ListVolumes` reads it too, but answers only with `controller.inventory.enabled`, which is off by default.
- The chart deploys no caller of `ListVolumes`.
- A protected reading that nothing has refreshed for 30 minutes is dropped from that controller pod.
- A recovery point age that nothing has refreshed for 30 minutes is dropped too, and both starter alerts then go silent for it.
- verify: how often the csi-addons controller asks for status, and whether a class without `schedulingInterval` makes it ask only once; see [Create one replication class per direction](dr3-create-one-replication-class-per-direction.md).
- Without the Qumulo privilege `PRIVILEGE_TIME_READ`, a status request that finds a relationship fails with an error, because the driver reads the Qumulo cluster's clock before it grades.
- verify: which controller pods export the replication series: the pod that answers a csi-addons status request, and the pod that serves a delete, an expansion or a snapshot.

## Where to go next

- [Pre-create the DR objects with `mirror`](dr5-pre-create-the-dr-objects-with.md)
- [Rehearse a failover](dr7-rehearse-a-failover-dr-drill.md)
