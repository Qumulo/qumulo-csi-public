---
title: 'Tell the kinds of snapshot apart'
description: Tell a Kubernetes snapshot, a scheduled snapshot and an imported snapshot apart by who took them, whether Kubernetes lists them, and who may delete or restore them.
type: howto
areas: [provisioning, chart]
requires: ['../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md', '../storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 29/48 found; 4 link-only; 15 open
---

# Tell the kinds of snapshot apart

This page is for an application team and a platform administrator who see snapshots on a Qumulo cluster and need to know which kind each one is.
Every snapshot of a volume is a [Qumulo snapshot](../glossary.md#snapshot-qumulo-kubernetes) of its directory tree.
The kinds differ in who took the snapshot, whether Kubernetes can see it, and whether the driver deletes or restores it.
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data`, the namespace `acme-apps` and the Qumulo cluster `qumulo.acme.example.com`.

## The kinds

- A **Kubernetes snapshot** is one the driver takes when a `VolumeSnapshot` asks for it.
- A **scheduled snapshot** is one a [snapshot policy](../glossary.md#snapshot-policy-qumulo) takes, such as the policy the driver creates from a class's `snapshotSchedule`.
- An **imported snapshot** is one that an administrator or a backup tool took on the Qumulo cluster and that a `VolumeSnapshotContent` names.
- The snapshots that the Qumulo cluster or the driver take during replication are a fourth kind, and none of them is for restoring a volume; see [Revert snapshot](../glossary.md#revert-snapshot-qumulo-driver).
- A Kubernetes snapshot and a scheduled snapshot are independent, and both can exist on one volume.

## How the driver treats each kind

| | Kubernetes snapshot | Scheduled snapshot | Imported snapshot |
|---|---|---|---|
| Taken by | The driver, for a `VolumeSnapshot` | A snapshot policy on the Qumulo cluster | An administrator or a backup tool |
| Listed by the driver, so Kubernetes can see it | Yes | No | Yes, once a `VolumeSnapshotContent` names it |
| Restored by a claim's `dataSource` | Yes | No | Yes, with the conditions below |
| Deleted by the driver | Yes, with a class whose `deletionPolicy` is `Delete` | No, and the driver refuses with `FailedPrecondition` | Only when its name has the driver's form and its source is one of the driver's volumes, or the deletion Secret sets `allowForeignSnapshotDelete` |

## What to know first

- The driver tells a scheduled snapshot from any other by the policy ID that the Qumulo cluster records on it, and never by its name.
- A snapshot has a policy ID when it was taken by a snapshot policy, whether the policy came from a class or from an administrator.
- The driver lists no snapshot that has a policy ID, so a scheduled snapshot never appears as a `VolumeSnapshot`.
- That is why `kubectl delete volumesnapshot` cannot reach a scheduled snapshot.
- The policy for a volume is named `csi-<volume>`, and the `csi-` prefix marks the policy as the driver's.
- The driver names a Kubernetes snapshot on the Qumulo cluster `<id>_<prefix>-<uid>`, where `<id>` is the snapshot's number on the Qumulo cluster and `<uid>` is the `VolumeSnapshot`'s UID.
- The chart value `sidecars.snapshotter.snapshotNamePrefix` sets the `<prefix>`.
- That value is `snapshot` unless you change it.
- The Qumulo cluster records no other fact about who took a snapshot, so the driver goes by that name.
- A snapshot whose name does not have that form is foreign to the driver.
- Changing `sidecars.snapshotter.snapshotNamePrefix` on a release with snapshots makes the existing snapshots foreign.
- The driver also treats a snapshot as foreign when its source is a directory that is not one of the driver's volumes.
- A scheduled snapshot cannot be imported, because the driver reports nothing for it by ID and the content never becomes ready.
- A snapshot class names the Secret that holds the API token, because snapshot calls carry their own credential and the driver has no fallback token.
- The chart renders `deletionPolicy: Delete` on a snapshot class that does not set another value.
- A restore refuses a foreign snapshot whose source directory is gone, unless the restoring class sets `allowForeignSnapshotRestore`.
- A restore refuses a snapshot of a directory that is not one of the driver's volumes, unless the directory lies under the restoring class's `basePath`.

## Steps

1. **List the Kubernetes snapshots.** These are the objects Kubernetes knows.

   ```sh
   kubectl -n acme-apps get volumesnapshot
   ```

   You should now see only Kubernetes snapshots and imported snapshots that have a `VolumeSnapshot`.

2. **Read the snapshot's number on the Qumulo cluster.** The number is the last field of the content's handle.

   ```sh
   kubectl get volumesnapshotcontent \
     -o custom-columns=NAME:.metadata.name,HANDLE:.status.snapshotHandle
   ```

   You should now see handles of the form `<server>#<apiURL>#<id>`, such as `qumulo.acme.example.com##35372`.
   The `<apiURL>` field is empty when the REST address is the default for the server.

3. **Compare the number with the snapshot list on the Qumulo cluster.** Ask your Qumulo storage administrator for the snapshot with that number, its stored name and its policy.
   A Kubernetes snapshot has the name `<id>_<prefix>-<uid>` and no policy ID.
   A scheduled snapshot has a policy ID.
   An imported snapshot has the name its taker chose and no policy ID.
   verify: where the Qumulo web interface or API shows the policy ID and the stored name of a snapshot.

4. **Look for scheduled snapshots of a volume.** A scheduled snapshot has no Kubernetes object, so look for the policy on the Qumulo cluster.
   You should now see a policy named `csi-<volume>`, where `<volume>` is the PV's name, if the class set `snapshotSchedule`.
   verify: that the policy's snapshots appear on the Qumulo cluster with the schedule you set, and what name the Qumulo cluster gives them.

5. **For a scheduled snapshot, open the volume's `.snapshot` folder from a pod.**

   ```sh
   kubectl -n acme-apps exec <pod> -- ls /data/.snapshot
   ```

   You should now see one entry for each snapshot of the volume.
   verify: that the hidden `.snapshot` folder opens by name over your NFS version, and what it lists for each kind of snapshot.

## What happens to each kind when the claim is deleted

- A Kubernetes snapshot stays until you delete its `VolumeSnapshot`, and the driver has no code that deletes it with the volume.
- A scheduled snapshot stays on the Qumulo cluster, and the driver deletes the policy `csi-<volume>` when it deletes the volume.
- Whether the Qumulo cluster expires the snapshots of a deleted policy depends on the policy.
  verify: what the Qumulo cluster does with the snapshots a deleted policy took, and for how long they stay.
- An imported snapshot stays, because the driver does not delete a snapshot of a volume when it deletes the volume.

## If a snapshot cannot be deleted or restored

- A message that the snapshot was taken by a snapshot policy means it is a scheduled snapshot; remove it on the Qumulo cluster.
- A message that the snapshot is named otherwise than the driver names its snapshots means it is foreign.
- To delete a foreign snapshot through Kubernetes, set `allowForeignSnapshotDelete: "true"` in the Secret that the `VolumeSnapshotContent`'s deletion annotations name.
- To delete one without Kubernetes, use `deletionPolicy: Retain` and delete the snapshot on the Qumulo cluster.
- To restore a foreign snapshot whose source is gone, use a class that sets `allowForeignSnapshotRestore`.

## Where to go next

- [Take scheduled snapshots of every volume](../storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md)
- [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md)
- [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md)
- [Copy a volume](../volumes/vo7-copy-a-volume.md)
