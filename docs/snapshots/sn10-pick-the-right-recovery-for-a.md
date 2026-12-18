---
title: 'Pick the right recovery for a given loss'
description: Match what was lost, a file, a claim, a snapshot, a Qumulo cluster or a site, to the recovery the driver supports and the page that carries it out.
type: decision
areas: [provisioning, replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 21/39 found; 4 link-only; 14 open
---

# Pick the right recovery for a given loss

This page is for a platform administrator or an application team that has lost data and must choose the recovery before acting.
It picks by what was lost, and the pages it names carry the steps out.
Two recoveries exist: a [snapshot](../glossary.md#snapshot-qumulo-kubernetes) on the same Qumulo cluster, and [replication](../glossary.md#replication-qumulo-csi-addons) to a peer Qumulo cluster.
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data` and the namespace `acme-apps`.

## What decides it

- A snapshot lives on the Qumulo cluster that holds the volume, so it protects against a change, a deletion or a lost claim, and not against the loss of that Qumulo cluster.
- The driver restores a snapshot only through a class that reaches the Qumulo cluster the snapshot was taken on.
- A restore always makes a new volume, and the driver has no way to restore over the volume you have.
- A Kubernetes snapshot is one a `VolumeSnapshot` asked for, and a claim can be restored from it with a `dataSource`.
- A scheduled snapshot is one a snapshot policy took, and a claim cannot be restored from it.
- Replication protects a volume only when you set it up for that volume before the loss; see [Protect selected volumes](../site-failure/dr4-protect-selected-volumes.md).
- A failover to the peer can lose the writes made after the last recovery point; see [Recovery point](../concepts/recovery-point.md).
- Which recovery you have depends on what you set up earlier, so check that first.

## The decision

| What was lost | Recover with | Page |
|---|---|---|
| A file or folder in a volume that still exists, and a Kubernetes snapshot of it exists | Restore the snapshot into a new claim, mount it read-only beside the old one and copy the files back | [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md) |
| A file or folder in a volume that still exists, and only scheduled snapshots exist | Copy from the volume's `.snapshot` folder, or ask the storage administrator to copy it out | [Restore from a scheduled snapshot](sn8-restore-from-a-scheduled-snapshot.md) |
| The whole volume's data went bad, and a Kubernetes snapshot exists | Restore it into a new claim and point the workload at it | [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md) |
| The claim was deleted, its class has `reclaimPolicy: Delete`, and a snapshot exists | Restore the snapshot into a new claim; the driver deletes no snapshot with the volume | [Restore after the source volume is gone](sn7-restore-after-the-source-volume-is.md) |
| The claim was deleted, its class has `reclaimPolicy: Retain` | The driver does not delete the directory, so present it again as a volume | [Adopt an existing Qumulo folder as a volume](../storage-classes/sc9-adopt-an-existing-qumulo-folder-as.md) |
| The `VolumeSnapshot` was deleted | The snapshot is gone from the Qumulo cluster with a `Delete` class, and still there with `Retain`; rebuild the content from its handle | [Use a backup tool such as Velero](sn9-use-a-backup-tool-such-as.md) |
| The volume and its Kubernetes snapshots are gone, and only a scheduled snapshot is left | The storage administrator copies the data out on the Qumulo cluster | [Restore from a scheduled snapshot](sn8-restore-from-a-scheduled-snapshot.md) |
| A restore is refused as too large, over 50,000 entries or 2 TiB | The driver does not retry it; ask the storage administrator to copy the data on the Qumulo cluster, which the driver does not do for you | [Restore from a scheduled snapshot](sn8-restore-from-a-scheduled-snapshot.md) |
| A backup tool's restore is needed | Use the handle form and the consents the driver requires | [Use a backup tool such as Velero](sn9-use-a-backup-tool-such-as.md) |
| The Qumulo cluster or its site is lost, and the volume was replicated | Fail over to the peer Qumulo cluster | [Which failover applies to you](../decisions/which-failover-applies.md) |
| The same loss, and you want to know first what a failover can lose | Read how much a forced failover loses | [Know what a forced failover loses](../site-failure/dr12-know-what-a-forced-failover-loses.md) |
| Writes were discarded by a promote or a resync | Copy them back from the revert snapshot | [Recover writes a resync discarded: the revert snapshot](../site-failure/dr18-recover-writes-a-resync-discarded-revert.md) |
| The Qumulo cluster or its site is lost, and the volume was not replicated | The driver holds nothing to recover from, because its snapshots were on the lost Qumulo cluster | [Check features and limits](../evaluate/ev2-check-features-and-limits.md) |

## Steps

1. **Say what was lost.** Name the thing: a file, a claim, a snapshot, or a whole Qumulo cluster.
   You should now have one row of the table.

2. **Check what exists.** List the Kubernetes snapshots, and ask the storage administrator for the volume's policy and snapshots.

   ```sh
   kubectl -n acme-apps get volumesnapshot
   kubectl get volumesnapshotclass -o custom-columns=NAME:.metadata.name,POLICY:.deletionPolicy
   ```

   You should now see the Kubernetes snapshots and whether each class deletes or retains.

3. **Check whether the volume is replicated.** List the replication objects of the claim.

   ```sh
   kubectl -n acme-apps get volumereplication
   ```

   You should now see the `VolumeReplication` objects that protect your claims, or none.
   verify: the replication objects and their state on your Kubernetes cluster after the loss.

4. **Take the row and follow its page.** Where two rows fit, take the cheaper one: a snapshot restore before a failover.
   verify: that the snapshot restore finishes within the time your application can wait.

5. **Check the data before a workload uses it.** The restore pages end with [Check the restored data](sn6-check-the-restored-data.md).

## What a snapshot does not cover

- A snapshot is not a copy on another Qumulo cluster.
- A Kubernetes snapshot taken on the original Qumulo cluster is not replicated by the driver to the peer.
- verify: that a `VolumeSnapshot` taken on the original Qumulo cluster does not appear on the peer.
- Whether a scheduled snapshot reaches the peer depends on `linkSnapshotPolicy` in the replication class; see [Use snapshots during and after a failover](../site-failure/dr17-use-snapshots-during-and-after-a.md).
- Replication is not a history of versions, so a bad change on the source can reach the peer.
- verify: that a deletion on the source appears on the peer at the next replication.

## Where to go next

- [Take a snapshot](sn2-take-a-snapshot.md)
- [Schedule snapshots](sn3-schedule-snapshots.md)
- [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md)
- [Check features and limits](../evaluate/ev2-check-features-and-limits.md)
