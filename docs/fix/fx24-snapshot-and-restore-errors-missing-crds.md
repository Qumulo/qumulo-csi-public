---
title: 'Snapshot and restore errors: missing CRDs, `OutOfRange`, `ResourceExhausted`'
description: Match a snapshot or restore symptom, a controller pod that is not ready, a refused render, a claim that stays Pending with `OutOfRange` or `ResourceExhausted`, to its cause and its fix.
type: troubleshooting
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 29/44 found; 15 open
---

# Snapshot and restore errors: missing CRDs, `OutOfRange`, `ResourceExhausted`

This page is for a platform administrator whose Kubernetes snapshots do not work, or whose restore into a new claim does not bind.
To take a snapshot, see [Take a snapshot](../snapshots/sn2-take-a-snapshot.md).
To restore, see [Restore into a new volume and reconnect the workload](../snapshots/sn5-restore-into-a-new-volume-and.md).
For a source that was deleted, see [Restore after the source volume is gone](../snapshots/sn7-restore-after-the-source-volume-is.md).
For the CRDs, see [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `qumulo-csi` for the driver and `acme-apps` for the workload.

## Symptom

- The controller pod is not ready after you turned snapshots on.
- A `helm install` or `helm upgrade` is refused.
- A restored claim stays `Pending`.

## How to confirm

- Check the snapshot CRDs: `kubectl get crd | grep snapshot`.
- Check the snapshot controller: `kubectl get pods -A | grep snapshot-controller`.
- Check the controller pod: `kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=controller`.
- Read the claim's events: `kubectl -n acme-apps describe pvc acme-data-restored`.
- Read the driver's own message: `kubectl -n qumulo-csi logs -l app.kubernetes.io/component=controller -c qumulo-csi-driver | tail -n 200`.
- verify: that the event on the claim carries the driver's message, as it comes from the provisioner sidecar.

## The snapshot CRDs or the snapshot controller are missing

- Cause: the snapshot sidecar cannot start without the VolumeSnapshot CRDs and the snapshot controller.
- Cause: a controller pod that lacks them is not ready, which stops provisioning too.
- Fix: install the CRDs and the snapshot controller once for the Kubernetes cluster, as in [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md).
- You should now see the controller pod become ready.

## The chart refuses the render

- Message: `install the external-snapshotter CRDs first, or remove volumeSnapshotClasses`.
- Cause: `volumeSnapshotClasses` is set, but the Kubernetes cluster does not serve the `VolumeSnapshotClass` kind at version `v1`.
- Message: `set sidecars.snapshotter.enabled=true, or nothing will act on these objects`.
- Cause: `volumeSnapshotClasses` is set while the snapshot sidecar is off.
- Fix for the first message: install the CRDs, or remove `volumeSnapshotClasses` from the values.
- Fix for the second message: set `sidecars.snapshotter.enabled` to `true`, or remove `volumeSnapshotClasses`.

## `OutOfRange`: the claim is smaller than the snapshot

- Message: `snapshot` and its name, `holds` a number of bytes, `more than the` requested bytes, and `request at least` a number of bytes.
- Cause: the restored data does not fit the size the claim asks for.
- Fix: delete the `Pending` claim, then create it again with a request of at least the bytes the message names.

## `ResourceExhausted`: the snapshot is too large to restore

- Message: `snapshot is too large to restore`, followed by the entries or the bytes found, or by `its files hold at least` and the bytes.
- Cause: a restore refuses a snapshot of more than 50,000 files and directories.
- Cause: a restore refuses a snapshot of more than 2 TiB.
- The driver sets both limits in code, and no StorageClass parameter moves them.
- The driver does not retry this error: the claim stays `Pending`.
- Fix: delete the `Pending` claim, then restore from a snapshot of a smaller tree.
- verify: that deleting the claim clears the partial staged restore on a real Qumulo cluster.

## A restore that is still running is not an error

- Message: `is still in progress` and the number of files copied so far, with `retrying will continue`.
- Cause: a large tree takes several attempts, and the claim stays `Pending` until the last one.
- Message: `restores are already running on this controller; this one starts on the CO's retry`.
- Cause: one controller runs at most four restores at once.
- Fix: wait; each retry resumes where the last stopped.
- You should now see the claim become `Bound`.

## The source snapshot is gone or foreign

- Message: `source snapshot` and its name, `no longer exists`.
- Cause: the Qumulo snapshot was deleted before the restore ran.
- Message: `nothing was restored. To restore it anyway, use a StorageClass that`, and `sets allowForeignSnapshotRestore: "true"`.
- Cause: the snapshot is not one this driver took, and its source directory is gone.
- Fix: use a StorageClass that sets `allowForeignSnapshotRestore` to `"true"`, or restore a snapshot the driver took. A class's parameters cannot change, so this means a new class.
- Message: `outside this class's store root`.
- Cause: the snapshot is of a directory outside the StorageClass's own root.
- Fix: restore through a StorageClass whose root contains the snapshot's source directory; `allowForeignSnapshotRestore` does not lift this refusal.
