---
title: 'Restore from a scheduled snapshot'
description: Get data back from a scheduled snapshot, knowing that a claim cannot be restored from one, and choose between copying from the volume's .snapshot folder and asking the Qumulo storage administrator to copy it out.
type: howto
areas: [provisioning, chart]
requires: ['sn1-tell-the-kinds-of-snapshot-apart.md', '../storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 11/31 found; 3 link-only; 17 open
---

# Restore from a scheduled snapshot

This page is for an application team and a Qumulo storage administrator who must get data back from a scheduled [snapshot](../glossary.md#snapshot-qumulo-kubernetes).
A scheduled snapshot is one that a [snapshot policy](../glossary.md#snapshot-policy-qumulo) took, such as the policy a class's `snapshotSchedule` creates.
The driver cannot restore a claim from one, so the way back runs on the Qumulo cluster and through NFS, and the driver only supplies the new empty claim.
For the kinds of snapshot, see [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md).
For a restore that the driver does, see [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md).
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data`, the new claim `acme-data-recovered`, the Qumulo cluster `qumulo.acme.example.com` and the namespace `acme-apps`.

## What to know first

- A scheduled snapshot cannot be a `dataSource` of a claim, because the driver lists no snapshot that a policy took and so Kubernetes never sees one.
- A `VolumeSnapshotContent` that names a scheduled snapshot never becomes ready, because the driver reports nothing for it when it is asked by its number.
- verify: that a hand-built `VolumeSnapshotContent` that names a scheduled snapshot stays not ready on your release.
- The driver tells a scheduled snapshot from any other by the policy ID that the Qumulo cluster records on it, and never by its name.
- The policy for a volume is named `csi-<volume>`, where `<volume>` is the PV's name.
- A class that sets no `snapshotSchedule` gets no policy from the driver, so the driver itself takes no scheduled snapshot of its volumes.
- The driver does not set a name for the snapshots of a policy, so the Qumulo cluster gives them its default name.
- verify: the name that the Qumulo cluster gives a scheduled snapshot, and the retention that your `keep=` sets.
- The driver deletes the policy when it deletes the volume.
- verify: that the snapshots a policy already took stay on the Qumulo cluster after the policy is deleted, and for how long.
- A Qumulo cluster offers a hidden `.snapshot` directory over NFS and SMB, with one subdirectory for each snapshot, named by its ID [[Q25]](https://docs.qumulo.com/administrator-guide/snapshots/recovering-files.html "Qumulo: Recovering files").
- The `.snapshot` directory does not appear in a listing, so you must name it in the path [[Q25]](https://docs.qumulo.com/administrator-guide/snapshots/recovering-files.html "Qumulo: Recovering files").
- verify: that `.snapshot` opens inside the mount of a volume that the driver provisioned, over your NFS version, and what it lists.
- The driver ships no tool that copies data out of a scheduled snapshot of a deleted volume.

## Steps

1. **Find the volume's PV and decide which case you are in.** If the claim still exists, its PV is the volume.

   ```sh
   kubectl -n acme-apps get pvc acme-data -o jsonpath='{.spec.volumeName}{"\n"}'
   ```

   You should now see the PV name, such as `pvc-3f6c...`.
   If the claim is gone, go to step 5.

2. **Ask your Qumulo storage administrator to list the snapshots of the volume.** Ask for the snapshots whose policy is `csi-<pv>`, with their numbers and times.
   You should now have the number of the snapshot that holds the data you want.
   verify: where the Qumulo web interface or API shows the policy of a snapshot.

3. **Open the snapshot folder from a pod that mounts the volume.**

   ```sh
   kubectl -n acme-apps exec <pod> -- ls /data/.snapshot
   ```

   You should now see one entry for each snapshot of the volume.
   verify: the entry names, and which entry is the snapshot from step 2.

4. **Copy back what you need.** Copy from the entry into the live volume, or into a new claim.

   ```sh
   kubectl -n acme-apps exec <pod> -- cp -a /data/.snapshot/<entry>/reports /data/reports-recovered
   ```

   You should now see the files in the new place.
   verify: that `cp -a` keeps the owners of the files when it runs as your pod's user.

5. **If the volume is deleted, ask the storage administrator to copy out of the snapshot on the Qumulo cluster.** First create an empty claim to receive the data, as [Request a volume](../volumes/vo1-request-a-volume.md) describes, and let it bind.
   The Qumulo API copies a file from a snapshot into a file of the new directory, one chunk for each call, until the reply is null.
   The driver does this for a Kubernetes snapshot, and it has no tool for a scheduled one.
   The driver deletes the `csi-<pv>` policy before it deletes the directory, so no policy of that name is left to search by.
   Each snapshot still records the ID of the policy that took it, the file ID of the directory it was taken of, and its time; the administrator finds the snapshots by those.
   Before you delete a volume whose scheduled snapshots you may need, ask the administrator to write down its policy ID and the file ID of its directory.
   verify: the steps and the privileges your Qumulo storage administrator uses to copy a directory tree out of a scheduled snapshot of a deleted directory.

6. **Check the data before a workload uses it.** The checks in [Check the restored data](sn6-check-the-restored-data.md) apply, except that the log warnings come only from the driver's own restore.
   You should now see the files, owners and modes you expect.

7. **Take a Kubernetes snapshot as well, so the next restore is the driver's.** A Kubernetes snapshot survives the deletion of the volume and restores with a `dataSource`, as [Take a snapshot](sn2-take-a-snapshot.md) and [Restore after the source volume is gone](sn7-restore-after-the-source-volume-is.md) describe.

## If the snapshot is not there

- A schedule's `keep=` sets how long the Qumulo cluster keeps each snapshot, so an old one can be gone; see [Schedule snapshots](sn3-schedule-snapshots.md).
- A volume that was deleted has no policy any more, so no new scheduled snapshot of it is taken.
- verify: how long the snapshots of a deleted volume's policy stay on the Qumulo cluster.

## Where to go next

- [Take scheduled snapshots of every volume in a class](../storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md)
- [Schedule snapshots](sn3-schedule-snapshots.md)
- [Pick the right recovery for a given loss](sn10-pick-the-right-recovery-for-a.md)
