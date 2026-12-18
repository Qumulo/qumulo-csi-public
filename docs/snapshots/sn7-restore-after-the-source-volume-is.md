---
title: 'Restore after the source volume is gone'
description: Restore a claim from a snapshot of a volume that has been deleted, by naming the snapshot as the new claim's data source, and know which snapshots restore without extra consent.
type: howto
areas: [provisioning, chart]
requires: ['sn5-restore-into-a-new-volume-and.md', '../volumes/vo8-delete-a-volume-and-know-what.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 19/31 found; 4 link-only; 8 open
---

# Restore after the source volume is gone

This page is for an application team, with a platform administrator, that must get data back after its claim and the volume behind it were deleted.
A [snapshot](../glossary.md#snapshot-qumulo-kubernetes) outlives the directory it was taken of, so the data can still come back.
The restore into a new claim is the one in [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md), and this page covers what is different when the source is gone.
For the terms, see the [glossary](../glossary.md).
The examples use the deleted claim `acme-data`, the snapshot `acme-data-before-upgrade`, the new claim `acme-data-restored`, the class `acme-shared` and the namespace `acme-apps`.

## What to know first

- The driver reads the snapshot by the file ID of its source directory and not by a path, so a deleted source does not stop the restore.
- The driver has no code that deletes a snapshot when it deletes a volume, so the snapshot of a deleted volume is still on the Qumulo cluster.
- A `VolumeSnapshot` whose class has `deletionPolicy: Delete` deletes the snapshot on the Qumulo cluster when you delete the `VolumeSnapshot`.
- A snapshot that the driver took restores without extra consent, because its name has the driver's form `<id>_<prefix>-<uid>`.
- When the source is gone, the driver judges a snapshot by that name, since it has no source left to inspect.
- A snapshot with any other name, such as one an administrator or a backup tool took, is refused with `FailedPrecondition` unless the restoring class sets `allowForeignSnapshotRestore`.
- A scheduled snapshot of a deleted volume cannot be a `dataSource`, as [Restore from a scheduled snapshot](sn8-restore-from-a-scheduled-snapshot.md) explains.
- The driver restores a snapshot only through a class that reaches the same Qumulo cluster, through the same `server` and the same REST endpoint.
- The new claim must ask for at least the size of the data in the snapshot, and the driver refuses a smaller one with `OutOfRange`.
- The driver refuses a restore of more than 50,000 entries or 2 TiB.
- The new volume is a new directory with its own quota, and it takes everything else from the class of the new claim.
- A restore never overwrites a volume, and the new claim needs a name that no existing claim has.

## Steps

1. **Find the snapshot.** If its `VolumeSnapshot` still exists, read its state.

   ```sh
   kubectl -n acme-apps get volumesnapshot acme-data-before-upgrade \
     -o custom-columns=READY:.status.readyToUse,SIZE:.status.restoreSize,CLASS:.spec.volumeSnapshotClassName
   ```

   You should now see `READY` as `true` and the size of the data when the snapshot was taken.
   verify: that `READY` stays `true` after the source volume is deleted.

2. **If the `VolumeSnapshot` is gone, find out whether the snapshot is.** A class with `deletionPolicy: Delete` removed it with the object, and a class with `Retain` left it.
   Ask your Qumulo storage administrator whether the snapshot is still on the Qumulo cluster, and for its number.
   If it is, you need a `VolumeSnapshotContent` that names it; build one as [Use a backup tool such as Velero](sn9-use-a-backup-tool-such-as.md) describes.
   verify: whether deleting a namespace deletes the `VolumeSnapshot` objects in it, and so the snapshots of a `Delete` class.

3. **Pick a class on the same Qumulo cluster.** Read the `server` of the class you want and compare it with the class of the old claim.

   ```sh
   kubectl get storageclass acme-shared -o jsonpath='{.parameters.server}{"\n"}'
   ```

   You should now see the `server` value of the old class, with the same `apiUrl` if the old class set one.
   When the snapshot is not one the driver took, ask your platform administrator for a class that sets `allowForeignSnapshotRestore`.

4. **Create the new claim from the snapshot.** Ask for at least the size in `restoreSize`.

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: acme-data-restored
     namespace: acme-apps
   spec:
     storageClassName: acme-shared
     accessModes: [ReadWriteMany]
     resources:
       requests:
         storage: 20Gi
     dataSource:
       name: acme-data-before-upgrade
       kind: VolumeSnapshot
       apiGroup: snapshot.storage.k8s.io
   ```

   ```sh
   kubectl -n acme-apps get pvc acme-data-restored -w
   ```

   You should now see the claim `Bound` once the copy finishes.
   A large restore can stay `Pending` through several attempts, and each attempt resumes where the last stopped.
   verify: how long the restore of your data takes.

5. **Check the data, then reconnect the workload.** Follow [Check the restored data](sn6-check-the-restored-data.md), and then [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md) from the step that points the workload at the new claim.

## If the restore is refused

- A message that the snapshot is named otherwise than the driver names its snapshots, and that its source is gone, means the snapshot is foreign; use a class that sets `allowForeignSnapshotRestore`.
- A message that a snapshot can only be restored on its own cluster means the new class reaches a different Qumulo cluster.
- A message that the snapshot was taken through one endpoint and the class reaches the cluster through another means the class's `apiUrl` differs from the one in the snapshot's handle.
- A message that the snapshot no longer exists means the Qumulo cluster has no snapshot with that number.
- A message that the snapshot holds more than the requested bytes means the claim is too small; delete the claim and ask for the size in the message.
- A message that the snapshot is too large to restore means it is over the entry or byte limit, and the driver does not retry it.

## Where to go next

- [Check the restored data](sn6-check-the-restored-data.md)
- [Delete a volume and know what is kept](../volumes/vo8-delete-a-volume-and-know-what.md)
- [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md)
- [Pick the right recovery for a given loss](sn10-pick-the-right-recovery-for-a.md)
