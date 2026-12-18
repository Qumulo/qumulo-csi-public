---
title: 'Restore into a new volume and reconnect the workload'
description: Restore a Kubernetes snapshot into a new claim, point the workload at the new claim, and retire the old one, with the restore mechanics left to the pages that own them.
type: howto
areas: [provisioning, chart]
requires: ['sn2-take-a-snapshot.md', '../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 13/32 found; 4 link-only; 15 open
---

# Restore into a new volume and reconnect the workload

This page is for an application team that must go back to the data of a [snapshot](../glossary.md#snapshot-qumulo-kubernetes) after a bad change or a deletion.
It puts the restore in order with the steps around it: stop the workload, restore into a new claim, reconnect the workload, and retire the old claim.
The restore itself, with its limits and its messages, is described in [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md) and [Copy a volume](../volumes/vo7-copy-a-volume.md), and this page does not repeat them.
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data`, the snapshot `acme-data-before-upgrade`, the new claim `acme-data-restored`, the Deployment `acme-web` and the namespace `acme-apps`.

## What to know first

- A restore always makes a new volume, and the driver has no way to restore over the volume you have.
- The driver restores only when a new claim names a `VolumeSnapshot` as its `dataSource`.
- The new volume is independent of the old one, and it has its own directory and its own [quota](../glossary.md#quota-qumulo).
- The new claim has a new name, so a workload that names the old claim keeps using the old volume until you change it.
- The old volume keeps its current data, including the bad change, until you delete its claim.
- You need a snapshot first; see [Take a snapshot](sn2-take-a-snapshot.md), and for the kinds see [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md).
- A scheduled snapshot cannot be a `dataSource`: the driver never lists it, not even when asked for it by ID, so Kubernetes cannot import it.
- A snapshot can be restored only on the Qumulo cluster it was taken on.
- The limits are 50,000 entries and 2 TiB, and a claim must ask for at least the size of the data in the snapshot.
- The chart's snapshot support is off by default, as [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md) describes.

## Steps

1. **Stop the workload that uses the old claim.** This keeps further writes from reaching the old volume.

   ```sh
   kubectl -n acme-apps scale deployment acme-web --replicas=0
   ```

   You should now see no pod that mounts `acme-data`.

2. **Check the snapshot is ready, and note its size.**

   ```sh
   kubectl -n acme-apps get volumesnapshot acme-data-before-upgrade \
     -o custom-columns=READY:.status.readyToUse,SIZE:.status.restoreSize
   ```

   You should now see `READY` as `true`.
   An empty `SIZE` means the driver did not report one; see [Take a snapshot](sn2-take-a-snapshot.md).

3. **Create the new claim from the snapshot.** The claim is made as in [Copy a volume](../volumes/vo7-copy-a-volume.md), with the new name and the class you want.
   Request at least the `SIZE` from step 2; a smaller request is refused with `OutOfRange`, and the message names the size needed.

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
   A large restore can stay `Pending` through several attempts, as [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md) explains.
   verify: how long the restore of your data takes.

4. **Check the restored data before you reconnect.** Mount the new claim in a throwaway pod and compare it with what you expect.
   The restore skips symlinks and device nodes.
   verify: that the restored tree matches the snapshot on a real Qumulo cluster, including owners, modes and the entries you rely on.

5. **Point the workload at the new claim.** Change the `claimName` of the volume in the Deployment.

   ```yaml
   volumes:
     - name: data
       persistentVolumeClaim:
         claimName: acme-data-restored
   ```

   You should now have a Deployment that names `acme-data-restored`.

6. **Start the workload.**

   ```sh
   kubectl -n acme-apps scale deployment acme-web --replicas=2
   ```

   You should now see pods running with `acme-data-restored` mounted.

7. **Retire the old claim when you are sure.** Keep it until the workload has run correctly on the new one.
   Deleting a claim whose class has `reclaimPolicy: Delete` removes the volume's directory tree on the Qumulo cluster; see [Delete a volume and know what happens to its data](../volumes/vo8-delete-a-volume-and-know-what.md).

   ```sh
   kubectl -n acme-apps delete pvc acme-data
   ```

## A StatefulSet

- A StatefulSet's `volumeClaimTemplates` names its claims `<template>-<statefulset>-<ordinal>`, as [Request a volume](../volumes/vo1-request-a-volume.md) describes.
- Kubernetes does not let you change `volumeClaimTemplates` on a live StatefulSet.
- verify: the steps to restore a snapshot into the claim of one replica of a StatefulSet, such as `data-acme-0`.

## If the restore does not finish

- The messages and their causes are in [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md) under the restore that does not finish.
- A claim that stays `Pending` with `Unimplemented` asked to clone a volume, and the driver restores only from snapshots.

## Where to go next

- [Take a snapshot](sn2-take-a-snapshot.md)
- [Delete a snapshot](sn4-delete-a-snapshot.md)
- [Copy a volume](../volumes/vo7-copy-a-volume.md)
- [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md)
