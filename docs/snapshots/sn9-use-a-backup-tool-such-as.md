---
title: 'Use a backup tool such as Velero'
description: Know what a backup tool that works through Kubernetes snapshots can and cannot do with this driver, how to build the snapshot handle for a pre-provisioned VolumeSnapshotContent, and what the driver refuses.
type: howto
areas: [provisioning, chart]
requires: ['sn2-take-a-snapshot.md', 'sn5-restore-into-a-new-volume-and.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 22/47 found; 4 link-only; 21 open
---

# Use a backup tool such as Velero

This page is for a platform administrator who wants a backup tool to protect the claims of this driver through Kubernetes snapshots.
It states what the driver does when such a tool takes, imports, restores and deletes a [snapshot](../glossary.md#snapshot-qumulo-kubernetes), and it makes no claim about how a tool works inside.
For the tool's own behaviour, read the tool's documentation; Velero's is at [[R6]](https://velero.io/docs/v1.19/csi/ "Velero: Csi").
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the snapshot class `acme-snapshots`, the Secret `qumulo-api-token`, the namespace `acme-apps` and the content `imported-nightly-0930`.

## What to know first

- The driver supports the CSI calls to create, delete and list snapshots, and it does not support the call to clone a volume.
- A tool that takes a snapshot by creating a `VolumeSnapshot` gets the snapshot that [Take a snapshot](sn2-take-a-snapshot.md) describes.
- A tool that restores by creating a claim with a `VolumeSnapshot` as its `dataSource` gets the restore that [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md) describes.
- A tool that restores by creating a pre-provisioned `VolumeSnapshotContent` with an existing `snapshotHandle` also works, as long as the handle names a snapshot on the Qumulo cluster that the class's `server` names, subject to the rules for a foreign snapshot below.
- The driver restores a snapshot by its number on the Qumulo cluster, whoever took it, subject to the rules for a foreign snapshot below.
- The snapshot stays on the Qumulo cluster that took it, so a backup of the Kubernetes objects alone does not hold the data.
- A snapshot can be restored only on the Qumulo cluster it was taken on.
- The chart's snapshot support is off by default, and [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md) turns it on.
- The chart renders a snapshot class with `deletionPolicy: Delete` unless the class sets `Retain`.
- A class sets `isDefault: true` to carry the annotation `snapshot.storage.kubernetes.io/is-default-class: "true"`.
- Velero's CSI plugins choose a snapshot class by a default annotation or by a label [[R6]](https://velero.io/docs/v1.19/csi/ "Velero: Csi").
- verify: how your tool picks the snapshot class, and that it picks one whose driver is `csi.qumulo.com`.
- A tool that restores a claim whose snapshot was deleted, or whose `Retain` class kept the snapshot, needs the content built by hand, as the steps below describe.

## The handle

- The driver writes the snapshot's handle as `<server>#<apiUrl>#<id>`, where `<id>` is the snapshot's number on the Qumulo cluster.
- The `<apiUrl>` field is empty when the REST address is the default for the server, so a handle such as `qumulo.acme.example.com##35372` is common.
- The driver also reads the older form `<server>/<id>`, as `<server>##<id>`.
- The driver refuses a handle whose `<apiUrl>` starts with `http://`.
- A restore answers `NotFound` for a handle that does not parse, and for one whose number is not a decimal.
- The server of the handle must be the `server` of the class of the restoring claim, ignoring case.
- The endpoint of the handle must be the class's `apiUrl`, or `https://<server>:8000` when the class has none.
- A handle with no endpoint means `https://<server>:8000`, so a class with another `apiUrl` refuses it with `InvalidArgument`, and the message names the handle to use.

## Steps

1. **Check that the snapshot support and a snapshot class are in place.**

   ```sh
   kubectl get volumesnapshotclass
   ```

   You should now see a class whose driver is `csi.qumulo.com`, such as `acme-snapshots`.

2. **Find the snapshot's number on the Qumulo cluster.** Ask your Qumulo storage administrator for it, or read it from a `VolumeSnapshotContent` the driver made.

   ```sh
   kubectl get volumesnapshotcontent \
     -o custom-columns=NAME:.metadata.name,HANDLE:.status.snapshotHandle
   ```

   You should now see handles of the form `<server>#<apiUrl>#<id>`.

3. **Build the content.** Name the handle, the driver, and the Secret that the driver may use to delete the snapshot.

   ```yaml
   apiVersion: snapshot.storage.k8s.io/v1
   kind: VolumeSnapshotContent
   metadata:
     name: imported-nightly-0930
     annotations:
       snapshot.storage.kubernetes.io/deletion-secret-name: qumulo-api-token
       snapshot.storage.kubernetes.io/deletion-secret-namespace: qumulo-csi
   spec:
     deletionPolicy: Retain
     driver: csi.qumulo.com
     source:
       snapshotHandle: "qumulo.acme.example.com##35372"
     volumeSnapshotRef:
       name: imported-nightly-0930
       namespace: acme-apps
   ```

   You should now have a `VolumeSnapshotContent` that names the snapshot.
   The prefix of the two annotations must be `snapshot.storage.kubernetes.io/`.
   The driver keeps no fallback token, so a delete that carries no Secret is refused with `InvalidArgument`.
   verify: that your tool creates the content and the `VolumeSnapshot` that names it, and sets the annotations itself.

4. **Create or let the tool create the `VolumeSnapshot`, then wait until it is ready.**

   ```sh
   kubectl -n acme-apps get volumesnapshot imported-nightly-0930
   ```

   You should now see `READYTOUSE` as `true`.
   verify: that the content becomes ready for a snapshot that was taken on the Qumulo cluster outside Kubernetes.

5. **Restore with a claim.** Create the claim as [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md) describes, with the class on the same Qumulo cluster.
   You should now see the claim `Bound` once the copy finishes.

6. **Choose the deletion policy on purpose.** With `Delete`, deleting the `VolumeSnapshot` deletes the snapshot on the Qumulo cluster; with `Retain`, the snapshot stays.
   Velero's documentation says that a `Retain` class keeps the snapshot in the storage system for the lifetime of the backup [[R6]](https://velero.io/docs/v1.19/csi/ "Velero: Csi").
   verify: what your tool does to the deletion policy of the contents it creates.

## What the driver refuses

- The driver refuses to delete a snapshot that is foreign to it, which is one whose name is not `<id>_<prefix>-<uid>` or whose source directory is not one of the driver's volumes, unless the deletion Secret sets `allowForeignSnapshotDelete`.
- A snapshot that the driver did not take, such as one a tool took on the Qumulo cluster, is foreign in that sense.
- The driver also treats a snapshot as foreign when its source is a directory that is not one of the driver's volumes.
- A restore refuses a foreign snapshot whose source directory is gone, unless the restoring class sets `allowForeignSnapshotRestore`.
- A restore refuses a snapshot of a directory that is not one of the driver's volumes, unless the directory lies under the restoring class's `basePath`.
- A scheduled snapshot cannot be imported, because the driver reports nothing for it by number, and the content never becomes ready.
- The driver refuses a restore of more than 50,000 entries or 2 TiB, and a claim smaller than the data in the snapshot.
- The driver runs at most four restores at once on a controller, and a restore beyond that waits for the tool's or Kubernetes' retry.
- A tool that restores every claim of a namespace in parallel therefore sees some claims `Pending` for a while.
- A claim that names a volume as its `dataSource` is refused with `Unimplemented`, so a tool must not restore by cloning.
- A tool's backup of the volume's data through a mount is outside the driver and is not covered by this page.

## Where to go next

- [Restore after the source volume is gone](sn7-restore-after-the-source-volume-is.md)
- [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md)
- [Delete a snapshot](sn4-delete-a-snapshot.md)
- [Pick the right recovery for a given loss](sn10-pick-the-right-recovery-for-a.md)
