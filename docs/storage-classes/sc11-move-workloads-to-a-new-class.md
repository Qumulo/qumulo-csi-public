---
title: 'Move workloads to a new class'
description: Move a workload's data from a volume on an old StorageClass to a new volume on a new class by restoring a Kubernetes snapshot, switch the workload over, and know the limits of the restore.
type: howto
areas: [chart, provisioning]
requires: ['sc10-change-a-class-safely-knowing-what.md', '../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 17/37 found; 4 link-only; 4 open; 12 unchecked
---

# Move workloads to a new class

This page is for a platform administrator, with an application team, who must move a workload from a volume on one [StorageClass](../glossary.md#storageclass-kubernetes) to a volume on another.
You have already added the new class, as in [Change a class safely](sc10-change-a-class-safely-knowing-what.md).
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the old class `acme-dedicated`, the new class `acme-dedicated-v2`, the claim `acme-data` and the namespace `acme-apps`.

## What to know first

- The driver has no operation that changes the class of an existing volume.
- Moving a workload therefore means creating a new [PVC](../glossary.md#pvc-kubernetes) on the new class, filling it with the old data and pointing the workload at it.
- Editing the old class changes nothing for volumes that already exist, because the volume keeps what it was created with.
- The driver can fill the new volume from a Kubernetes [snapshot](../glossary.md#snapshot-qumulo-kubernetes) of the old one.
- The driver cannot clone a live volume, and it answers a clone request with `Unimplemented`.
- The restore applies the new class to the new volume: its export, its quota, its owner and mode, and its `snapshotSchedule`.
- A snapshot can be restored only on the Qumulo cluster it was taken on.
- Both classes must therefore reach the same Qumulo cluster through the same `server` and `apiUrl`.
- The chart's snapshot support is off by default; [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md) turns it on.
- A restore copies the tree file by file, and the driver refuses one over 50,000 entries or 2 TiB.
- The restore skips symlinks and device nodes.
- The restore rebuilds hard links as hard links.
- A new claim must ask for at least the size of the data in the snapshot.

## Steps

1. **List the claims to move.** Note the class, size and namespace of each.

   ```sh
   kubectl get pvc -A -o custom-columns=NS:.metadata.namespace,NAME:.metadata.name,CLASS:.spec.storageClassName,SIZE:.spec.resources.requests.storage
   ```

   You should now know which claims use `acme-dedicated`.

2. **Check that the move can work.** Confirm that the snapshot sidecar is enabled, and that the new class is on the same Qumulo cluster.
   Count the files in the volume, and compare the count and the size with the limits above.
   verify: how you count the entries and bytes of a mounted volume, and that the tree is under 50,000 entries and 2 TiB.

3. **Stop writes to the old volume.** Scale the workload to zero, so that no write lands after the snapshot.

   ```sh
   kubectl -n acme-apps scale deployment acme-web --replicas=0
   ```

   You should now see no pod that mounts `acme-data`.

4. **Snapshot the old claim.** Use a VolumeSnapshotClass from the chart.

   ```yaml
   apiVersion: snapshot.storage.k8s.io/v1
   kind: VolumeSnapshot
   metadata:
     name: acme-data-move
     namespace: acme-apps
   spec:
     volumeSnapshotClassName: acme-snapshots
     source:
       persistentVolumeClaimName: acme-data
   ```

   ```sh
   kubectl -n acme-apps get volumesnapshot acme-data-move -w
   ```

   You should now see `READYTOUSE` become `true`.

5. **Create the new claim from the snapshot.** Name the new class and ask for at least the size of the data.

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: acme-data-v2
     namespace: acme-apps
   spec:
     storageClassName: acme-dedicated-v2
     accessModes: [ReadWriteMany]
     resources:
       requests:
         storage: 20Gi
     dataSource:
       name: acme-data-move
       kind: VolumeSnapshot
       apiGroup: snapshot.storage.k8s.io
   ```

   ```sh
   kubectl -n acme-apps get pvc acme-data-v2 -w
   ```

   You should now see the claim `Bound` once the copy finishes.
   A large restore can stay `Pending` through several provisioning attempts, and each attempt resumes where the last stopped.
   verify: how long the restore of your data takes.

6. **Compare the data.** Mount the new claim in a throwaway pod and compare it with the old one.
   The restore skips symlinks, so check for them in the old volume.
   verify: that the restored tree matches the old tree on a real Qumulo cluster, including owners, modes and the entries you rely on.

7. **Point the workload at the new claim and start it.** Change the `claimName` in the workload, then scale it back up.

   ```sh
   kubectl -n acme-apps scale deployment acme-web --replicas=2
   ```

   You should now see pods running with `acme-data-v2` mounted.
   A StatefulSet cannot change its `volumeClaimTemplates` on a live object; see [Request a volume](../volumes/vo1-request-a-volume.md) for how a StatefulSet's claims are named.
   verify: the steps to move a StatefulSet's claims onto a new class without losing a replica's data.

8. **Retire the old claim when you are sure.** Deleting a claim whose class has `reclaimPolicy: Delete` removes the volume's quota and directory tree on the Qumulo cluster.
   Keep the old claim until the new one has run correctly.
   Then follow [Change a class safely](sc10-change-a-class-safely-knowing-what.md) to retire the old class.

   ```sh
   kubectl -n acme-apps delete pvc acme-data
   ```

## If the restore does not finish

- A message that the snapshot holds more than the requested bytes means the claim is too small; delete the claim and ask for the size in the message.
- A message that the snapshot is too large to restore means it is over the entry or byte limit; the driver does not retry it.
- A message that the snapshot is on another cluster means the new class reaches a different Qumulo cluster; use a class on the same one.
- A message that a restore of this volume is already in progress means another call is already restoring this claim; the claim retries by itself.
- A message that restores are already running on this controller means the controller is at its limit of four restores; the claim retries by itself.
- A claim that stays `Pending` with `Unimplemented` asked to clone a PVC, and the driver restores only from snapshots.

## Where to go next

- [Change a class safely](sc10-change-a-class-safely-knowing-what.md)
- [Allow volume expansion](sc8-allow-volume-expansion.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
- [Known issues and boundaries](../known-issues.md)
