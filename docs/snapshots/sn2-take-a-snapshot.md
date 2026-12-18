---
title: 'Take a snapshot'
description: Take a point-in-time Qumulo snapshot of a claim with a Kubernetes VolumeSnapshot, read its size and handle, and know what the driver refuses.
type: howto
areas: [provisioning, chart]
requires: ['../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 22/35 found; 4 link-only; 9 open
---

# Take a snapshot

This page is for an application team that wants a point-in-time copy of a claim, to restore from later.
You ask for the copy with a `VolumeSnapshot`, and the driver takes a [snapshot](../glossary.md#snapshot-qumulo-kubernetes) of the volume's directory on the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes).
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data`, the namespace `acme-apps` and the snapshot class `acme-snapshots`.

## What to know first

- Your platform administrator must have turned on snapshots, as [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md) describes.
- The chart's snapshot support is off by default.
- A snapshot class must exist, and it must name the Secret that holds the API token.
- The driver has no fallback token, so a class without that Secret cannot take a snapshot.
- The snapshot is of the whole directory of the volume, at the moment the Qumulo cluster takes it.
- A restore through the driver is limited to 50,000 files and directories and to 2 TiB; a larger volume can still be snapshotted, but the driver cannot restore it.
- The driver reports the snapshot ready as soon as the Qumulo cluster has created it.
- The driver does not pause or flush your application before it takes the snapshot.
- A snapshot that Kubernetes asks for twice under one name is taken once, because the driver finds the first one and returns it.
- The driver asks for no expiry, so the Qumulo cluster does not delete the snapshot by itself.
  verify: that a snapshot taken through a `VolumeSnapshot` has no expiry time on the Qumulo cluster.
- The driver refuses to snapshot a read-only replica, with `FailedPrecondition`.
- A scheduled snapshot is another kind; see [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md).

## Steps

1. **Check that a snapshot class exists.**

   ```sh
   kubectl get volumesnapshotclass
   ```

   You should now see a class whose driver is `csi.qumulo.com`, such as `acme-snapshots`.
   If there is none, ask your platform administrator to add one.

2. **Quiet the application if the copy must be consistent.** The snapshot holds the files as they are at that moment.
   verify: how your application reaches a consistent point, such as scaling it down or flushing its writes.

3. **Ask for the snapshot.**

   ```yaml
   apiVersion: snapshot.storage.k8s.io/v1
   kind: VolumeSnapshot
   metadata:
     name: acme-data-before-upgrade
     namespace: acme-apps
   spec:
     volumeSnapshotClassName: acme-snapshots
     source:
       persistentVolumeClaimName: acme-data
   ```

   You should now have a `VolumeSnapshot` object in `acme-apps`.

4. **Wait until it is ready.**

   ```sh
   kubectl -n acme-apps get volumesnapshot acme-data-before-upgrade -w
   ```

   You should now see `READYTOUSE` become `true`.
   verify: how long a snapshot takes to become ready on your Qumulo cluster.

5. **Read the size the driver reported.**

   ```sh
   kubectl -n acme-apps get volumesnapshot acme-data-before-upgrade \
     -o jsonpath='{.status.restoreSize}'
   ```

   You should now see the data in the volume when the snapshot was taken, taken from the volume's quota usage.
   The driver leaves the size out when it cannot read the usage, so an empty answer does not mean an empty volume.
   A claim that you restore from the snapshot must ask for at least that size.

6. **Read the snapshot's handle, if you need to find it on the Qumulo cluster.**

   ```sh
   kubectl get volumesnapshotcontent \
     -o custom-columns=NAME:.metadata.name,HANDLE:.status.snapshotHandle
   ```

   You should now see a handle of the form `<server>#<apiURL>#<id>`, such as `qumulo.acme.example.com##35372`.
   The last field is the snapshot's number on the Qumulo cluster.
   The Qumulo cluster stores the snapshot as `<id>_<prefix>-<uid>`, where `<prefix>` is `snapshot` unless the chart value `sidecars.snapshotter.snapshotNamePrefix` says otherwise.
   verify: that the Qumulo cluster lists the snapshot under that name.

## If the snapshot does not become ready

- Read the events of the `VolumeSnapshot`.

  ```sh
  kubectl -n acme-apps describe volumesnapshot acme-data-before-upgrade
  ```

- A message about a missing credential means the snapshot class lacks its Secret parameters, or that its Secret holds neither the key `token` nor a key named for the host the driver dials.
- A message that a parameter of the class is unknown means the class carries a key the driver does not read.
- The only key the driver reads in a snapshot class is `apiurl`, spelled exactly so.
- A message that the volume is a read-only replica means the claim's data is behind the live copy; the volume must be re-pointed to the promoted Qumulo cluster before you snapshot it.
- A message that the snapshot name exists for a different source volume means the name is in use by another volume's snapshot; use a new name.
- A server error from the Qumulo cluster is reported as a retryable error, and the snapshot is retried.

## Where to go next

- [Delete a snapshot](sn4-delete-a-snapshot.md)
- [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md)
- [Schedule snapshots](sn3-schedule-snapshots.md)
- [Copy a volume](../volumes/vo7-copy-a-volume.md)
