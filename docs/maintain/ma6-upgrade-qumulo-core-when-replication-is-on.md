---
title: 'Upgrade Qumulo Core when replication is on'
description: Plan a Qumulo Core upgrade of one or both Qumulo clusters of a replicated pair, know what the driver and the csi-addons sidecar do while a Qumulo cluster is upgrading, and check that protection is back afterwards.
type: howto
areas: [replication, metrics]
requires: ['../site-failure/dr6-confirm-protection-is-working.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 14/50 found; 6 link-only; 30 open
---

# Upgrade Qumulo Core when replication is on

This page is for a Qumulo storage administrator who upgrades Qumulo Core on a [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) that takes part in a [replication](../glossary.md#replication-qumulo-csi-addons) pair that the driver manages.
It says what the driver and the [csi-addons](../glossary.md#csi-addons-csi-addons) sidecar do while one side does not answer, and what to check before and after.
It adds to [Do planned maintenance on a Qumulo cluster](ma5-do-planned-maintenance-on-a-qumulo-cluster.md), which covers retries, mounts and alerts.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo clusters `qumulo-a.acme.example.com` and `qumulo-b.acme.example.com`, the release `qumulo-csi` in the namespace `qumulo-csi` and the workload namespace `acme-apps`.
The rules for replication between Qumulo Core versions are Qumulo's, in [[Q32]](https://docs.qumulo.com/administrator-guide/upgrading-qumulo-core/replication-version-requirements-upgrade-recommendations.html "Qumulo: Replication version requirements upgrade recommendations").

## When to use this page

- You upgrade Qumulo Core on the Qumulo cluster that holds the source volumes, on the one that holds the replicas, or on both.
- Protection with a `VolumeReplication` is on for at least one volume, as in [Protect selected volumes](../site-failure/dr4-protect-selected-volumes.md).
- If replication is off, use [Do planned maintenance on a Qumulo cluster](ma5-do-planned-maintenance-on-a-qumulo-cluster.md) alone.

## What happens during the upgrade

### Version rules

- The rules for which Qumulo Core versions may replicate to each other during an upgrade are Qumulo's.
- Read them before you choose the order of the two upgrades: [[Q32]](https://docs.qumulo.com/administrator-guide/upgrading-qumulo-core/replication-version-requirements-upgrade-recommendations.html "Qumulo: Replication version requirements upgrade recommendations").
- verify: whether your pair of Qumulo Core versions may keep replicating while one side is upgraded, in Qumulo's guide.
- verify: that the replication REST calls that the driver uses are still served after the upgrade, because the driver calls the `/v2/replication/` paths.

### What the driver reports

- The driver grades a replication as `HEALTHY` when no check degrades or fails it; the checks cover the relationship state, the last job's error, the recovery point age and whether the peer answers.
- The driver reports the grade `UNKNOWN`, with the error as the message, when the Qumulo cluster that it must read for the volume does not answer.
- When the other Qumulo cluster does not answer, the driver reports `DEGRADED` and the message names that peer as unreachable. On a `VolumeReplication`, only the source side's grade shows this; the target side's status poll does not consult the peer.
- A recovery point older than the class interval grades `DEGRADED`, and one older than three intervals grades `ERROR`.
- The age is not graded inside a blackout window, or when the request does not carry the class interval; the message then only notes the age. Before the first recovery point, the grade is `DEGRADED` for the initial sync.
- The status poll behind a `VolumeReplication` carries no class parameters, so its grade never reflects the recovery point age: a `VolumeReplication` can read `HEALTHY` with an old recovery point. Watch the metric `csi_qumulo_replication_recovery_point_age_seconds` for the age instead; it exists only when `metrics.enabled` is on.
- Any relationship state other than established, reconnecting, re-establishing or disconnecting grades `ERROR`, so `ERROR` can show while one side is down; the one exception is a source end that says disconnected while the peer's target end is established and read-only, which grades `DEGRADED`.
- The starter alert `QumuloCSIReplicationRecoveryPointStale` fires when the recovery point age is above its threshold, so a long window can trigger it.
- verify: whether replication jobs pause, resume or restart on your Qumulo Core versions while the other side is upgraded.

### What the sidecar can and cannot do

- When the peer does not answer and this side is already a target, the driver's Enable answers success, because there is nothing to enable from here.
- When the peer does not answer and this side is a target, Disable removes this side's end only, and the peer's end reads `ENDED` when the peer returns.
- When this side is the source and the peer does not answer, Disable stays `Unavailable`, because removing the source end would orphan a replica that nobody can reach.
- A promote asks an unanswering peer again twice before it treats the peer as unreachable.
- A planned promote with no answer from the source is refused with `FailedPrecondition`, and the advice is to retry with force. The csi-addons controller answers that refusal by calling promote again at once with force, so setting a `VolumeReplication` to primary while the source is down becomes a forced promote.
- A forced promote skips the final sync only when the source does not answer, and the recovery point is then the achieved RPO; when the source answers, the driver freezes and drains it first.
- A failover is therefore not a way to ride out an upgrade; see [Know what a forced failover loses](../site-failure/dr12-know-what-a-forced-failover-loses.md).
- verify: what the csi-addons controller does with a `VolumeReplication` whose grade is `UNKNOWN` or `DEGRADED` during the window.

## Before you start

- Agree the order of the upgrades and the window with the owners of the workloads, and with the person who runs failovers.
- Make sure that nothing is mid-failover, and that no `VolumeReplication` is being created or deleted.
- Know your RPO target; see [Watch replication health and the RPO](../monitor/mo5-watch-replication-health-and-the-rpo.md).

## Steps

1. **Confirm that protection is healthy before you start.**
   Follow [Confirm protection is working](../site-failure/dr6-confirm-protection-is-working.md).

   ```sh
   kubectl -n acme-apps get volumereplication
   ```

   You should now see each `VolumeReplication` healthy.
   Read the age of each recovery point from the metric `csi_qumulo_replication_recovery_point_age_seconds`, check that it is inside your target, and write it down as your baseline.

2. **Read Qumulo's version rules for your pair, and fix the order.**
   Use [[Q32]](https://docs.qumulo.com/administrator-guide/upgrading-qumulo-core/replication-version-requirements-upgrade-recommendations.html "Qumulo: Replication version requirements upgrade recommendations").
   You should now have a written order, for example `qumulo-b.acme.example.com` first and `qumulo-a.acme.example.com` second.
   verify: the order in Qumulo's guide for your two versions.

3. **Silence the alerts for the window.**
   Silence `QumuloCSIArrayUnreachable` for the Qumulo cluster that is upgrading.
   If the window is longer than your recovery point threshold, silence `QumuloCSIReplicationRecoveryPointStale` too.
   For the alerts, see [Set up alerts](../monitor/mo4-set-up-alerts.md).
   verify: that your silences match the alert labels in your Alertmanager.

4. **Hold changes to replication for the window.**
   Do not enable or disable replication, create or delete a protected volume, or run a failover or a drill.
   You should now have no replication change in flight.

5. **Upgrade the first Qumulo cluster.**
   Follow Qumulo's own guide.
   verify: that the Qumulo cluster is healthy and answers on its REST API again before you go on.

6. **Confirm protection again.**
   Repeat step 1.
   The recovery point age should fall back once replication runs again.

   ```text
   csi_qumulo_replication_recovery_point_age_seconds
   ```

   You should now see the age fall below your target, for each relationship.
   verify: how long that takes on your pair, after the upgrade.

7. **Upgrade the second Qumulo cluster.**
   Repeat steps 5 and 6 for it.

8. **Remove the silences, and run the final check.**
   Remove the silences from step 3.
   Then follow [Confirm protection is working](../site-failure/dr6-confirm-protection-is-working.md) once more, and read [Watch replication health and the RPO](../monitor/mo5-watch-replication-health-and-the-rpo.md).
   You should now see no alert firing.

## How to confirm it worked

- Each `VolumeReplication` is healthy again, and its recovery point is inside your target.
- `csi_qumulo_volume_replication_protected` is 1 for each protected volume.
- No replication alert fires after the silences end.
- Each Qumulo cluster answers the driver, as in [Do planned maintenance on a Qumulo cluster](ma5-do-planned-maintenance-on-a-qumulo-cluster.md).

## What can go wrong

- A recovery point age that does not fall after both sides are upgraded: see [Replication metrics are missing or frozen](../fix/fx21-replication-metrics-missing-or-frozen.md).
- A `VolumeReplication` that was disabled or deleted during the window: see [Re-protect after a plain Disable](../site-failure/dr19-re-protect-after-a-plain-disable.md).
- A failover that was started during the window: see [Recover from a half-done failover](../site-failure/dr14-recover-from-a-half-done-failover.md).
- verify: that the privileges of the API token still cover the replication calls after the upgrade; see [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).
- For limits that are known and not fixed, see [Known issues and boundaries](../known-issues.md).

## Where to go next

- [Confirm protection is working](../site-failure/dr6-confirm-protection-is-working.md)
- [Watch replication health and the RPO](../monitor/mo5-watch-replication-health-and-the-rpo.md)
- [Do planned maintenance on a Qumulo cluster](ma5-do-planned-maintenance-on-a-qumulo-cluster.md)
