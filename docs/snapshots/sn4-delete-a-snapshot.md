---
title: 'Delete a snapshot'
description: Delete a Kubernetes snapshot and, with the right class, its Qumulo snapshot, and know why the driver refuses a scheduled or foreign snapshot.
type: howto
areas: [provisioning, chart]
requires: ['../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 20/31 found; 4 link-only; 7 open
---

# Delete a snapshot

This page is for an application team that no longer needs a snapshot of a claim.
You delete the `VolumeSnapshot`, and the snapshot class decides whether the [snapshot](../glossary.md#snapshot-qumulo-kubernetes) on the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) goes too.
For the terms, see the [glossary](../glossary.md).
The examples use the snapshot `acme-data-before-upgrade` and the namespace `acme-apps`.

## What to know first

- The snapshot class's `deletionPolicy` decides what happens on the Qumulo cluster.
- The chart renders `deletionPolicy: Delete` on a class that does not set another value.
- With `Delete`, deleting the `VolumeSnapshot` makes the driver delete the snapshot on the Qumulo cluster.
- With `Retain`, the snapshot stays on the Qumulo cluster, and someone must remove it there by hand.
- A snapshot that is already gone on the Qumulo cluster counts as deleted, so a repeated delete succeeds.
- Deleting a snapshot does not touch the volume or its data.
- Snapshot calls carry their own credential, and the driver has no fallback token, so the Secret that the snapshot class names must still exist.
- The driver refuses to delete a scheduled snapshot, with `FailedPrecondition`, because it goes by the policy ID that the Qumulo cluster records on the snapshot.
- The driver refuses to delete a snapshot that is foreign to it, unless the deletion Secret sets `allowForeignSnapshotDelete`.
- A snapshot is foreign when its name is not `<id>_<prefix>-<uid>`, with the `<prefix>` of `sidecars.snapshotter.snapshotNamePrefix`.
- A snapshot is also foreign when its source is a directory that is not one of the driver's volumes.
- The refusal leaves the snapshot in place.
- For the kinds of snapshot, see [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md).

## Steps

1. **Find the snapshot and its class.**

   ```sh
   kubectl -n acme-apps get volumesnapshot acme-data-before-upgrade \
     -o jsonpath='{.spec.volumeSnapshotClassName}{"\n"}{.status.boundVolumeSnapshotContentName}{"\n"}'
   kubectl get volumesnapshotclass -o custom-columns=NAME:.metadata.name,POLICY:.deletionPolicy
   ```

   You should now see the class name, the content name, and whether the class deletes or retains.

2. **Check that nothing still needs it.** A claim restored from the snapshot is independent of it, but a restore in progress reads it.
   verify: that a claim restored from a snapshot stays readable after the snapshot is deleted.

3. **Delete the `VolumeSnapshot`.**

   ```sh
   kubectl -n acme-apps delete volumesnapshot acme-data-before-upgrade
   ```

   You should now see the object gone.
   verify: how long the object takes to disappear, and that the snapshot disappears from the Qumulo cluster with a `Delete` class.

4. **For a `Retain` class, remove the snapshot on the Qumulo cluster.** Use the number in the content's `snapshotHandle`, the last field of `<server>#<apiURL>#<id>`.
   Ask your Qumulo storage administrator to delete the snapshot with that number.
   verify: where the Qumulo web interface or API deletes a snapshot by number.

## If the delete does not finish

- Read the events of the `VolumeSnapshotContent`.

  ```sh
  kubectl describe volumesnapshotcontent <content>
  ```

- A message that the snapshot was taken by a snapshot policy means it is a scheduled snapshot; remove it on the Qumulo cluster.
- A message that the snapshot is named otherwise than the driver names its snapshots means it is foreign.
- To delete a foreign snapshot through Kubernetes, set `allowForeignSnapshotDelete: "true"` in the Secret that the content's deletion annotations name.
- To delete a foreign snapshot without Kubernetes, use `deletionPolicy: Retain` and delete it on the Qumulo cluster.
- A message that the endpoint answered 404 without a snapshot not-found means the REST address may not be the Qumulo cluster's; nothing was deleted, and the driver retries.
- A message that the snapshot ID is in the driver's form but not one this build reads means another build made it; nothing was deleted.
- A message that the Qumulo cluster cannot be reached is retried, and the delete completes when it answers.

## Where to go next

- [Take a snapshot](sn2-take-a-snapshot.md)
- [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md)
- [Copy a volume](../volumes/vo7-copy-a-volume.md)
