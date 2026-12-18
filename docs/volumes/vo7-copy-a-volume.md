---
title: 'Copy a volume'
description: Make a new volume with the data of an existing one by taking a Kubernetes snapshot and restoring it into a new claim, and know that the driver refuses to clone a live volume.
type: howto
areas: [provisioning, chart]
requires: ['vo1-request-a-volume.md', '../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 20/30 found; 5 link-only; 5 open
---

# Copy a volume

This page is for an application team that needs a second volume holding the data of a first, for a test, a migration or a rehearsal.
The route is a [snapshot](../glossary.md#snapshot-qumulo-kubernetes) of the first claim, restored into a new claim.
The steps for the restore are in [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md), and this page does not repeat them.
You need a bound claim, made as in [Request a volume](vo1-request-a-volume.md).
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data`, the new claim `acme-data-copy` and the namespace `acme-apps`.

## What to know first

- The driver cannot clone a live volume, and it answers a request that names a volume as the source of a new one with `Unimplemented`.
- The driver accepts a snapshot as the source of a new volume.
- A Kubernetes snapshot fixes the data at one moment, so the copy does not follow later writes to the first volume.
- The chart's snapshot support is off by default, and [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md) turns it on.
- A snapshot class from the chart names the Secret that holds the API token, because snapshot calls carry their own credential and the driver has no fallback token.
- The restore creates a new directory and copies the tree into it file by file, on the Qumulo cluster.
- The new volume is independent of the first: it has its own directory and its own [quota](../glossary.md#quota-qumulo).
- The restore applies the new claim's class to the new volume, as described in [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md).
- A snapshot can be restored only on the Qumulo cluster it was taken on.
- The driver refuses a restore of more than 50,000 entries or 2 TiB.
- A new claim must ask for at least the size of the data in the snapshot, or the driver refuses it with `OutOfRange`.
- The restore skips symlinks and device nodes.
- The volume is never visible half-restored.

## Steps

1. **Quiet the first volume.** The snapshot holds the data as it is when the snapshot is taken, so stop writes first if the copy must be consistent.
   verify: how your application reaches a consistent point, such as scaling it down or flushing its writes.

2. **Take a snapshot of the claim.** Name a snapshot class that your platform administrator offers.

   ```yaml
   apiVersion: snapshot.storage.k8s.io/v1
   kind: VolumeSnapshot
   metadata:
     name: acme-data-copy-src
     namespace: acme-apps
   spec:
     volumeSnapshotClassName: acme-snapshots
     source:
       persistentVolumeClaimName: acme-data
   ```

   ```sh
   kubectl -n acme-apps get volumesnapshot acme-data-copy-src -w
   ```

   You should now see `READYTOUSE` become `true`.

3. **Create the new claim from the snapshot.** Name the class, ask for at least the size of the data, and name the snapshot as the `dataSource`.

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: acme-data-copy
     namespace: acme-apps
   spec:
     storageClassName: acme-shared
     accessModes: [ReadWriteMany]
     resources:
       requests:
         storage: 20Gi
     dataSource:
       name: acme-data-copy-src
       kind: VolumeSnapshot
       apiGroup: snapshot.storage.k8s.io
   ```

   ```sh
   kubectl -n acme-apps get pvc acme-data-copy -w
   ```

   You should now see the claim `Bound` once the copy finishes.
   A large restore can stay `Pending` through several provisioning attempts, and each attempt resumes where the last stopped.
   verify: how long the restore of your data takes.

4. **Check the copy.** Mount the new claim in a pod and compare it with the first.
   The restore skips symlinks, so check for them in the first volume.
   verify: that the restored tree matches the first on a real Qumulo cluster, including owners, modes and the entries you rely on.

5. **Delete the snapshot when you no longer need it.** The new volume does not depend on it.

   ```sh
   kubectl -n acme-apps delete volumesnapshot acme-data-copy-src
   ```

   You should now see the snapshot gone.
   verify: that the copy stays readable after the snapshot is deleted, with a snapshot class whose `deletionPolicy` is `Delete`.

## If the copy does not appear

- A claim that stays `Pending` with `Unimplemented` named a volume and not a snapshot as its source, and the driver restores only from snapshots.
- A message that the snapshot holds more than the requested bytes means the claim is too small; delete the claim and ask for the size in the message.
- A message that the snapshot is too large to restore means it is over the entry or byte limit, and the driver does not retry it.
- Other restore messages are covered in [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md).

## Where to go next

- [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md)
- [Request a volume](vo1-request-a-volume.md)
- [Make a volume bigger](vo6-make-a-volume-bigger.md)
- [Known issues and boundaries](../known-issues.md)
