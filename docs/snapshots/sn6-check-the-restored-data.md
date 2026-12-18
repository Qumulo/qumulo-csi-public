---
title: 'Check the restored data'
description: Check that a claim restored from a snapshot holds what you expect, by reading its size, the controller's restore warnings and a read-only view of its files, before a workload uses it.
type: howto
areas: [provisioning, chart]
requires: ['sn5-restore-into-a-new-volume-and.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 17/35 found; 3 link-only; 15 open
---

# Check the restored data

This page is for an application team that has restored a claim from a [snapshot](../glossary.md#snapshot-qumulo-kubernetes) and wants to trust the data before a workload uses it.
A claim that is `Bound` shows that the restore finished, and it does not show that every entry you rely on arrived.
The restore itself is in [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md), and this page does not repeat it.
For the terms, see the [glossary](../glossary.md).
The examples use the restored claim `acme-data-restored`, the check pod `acme-check` and the namespace `acme-apps`.

## What to know first

- The driver builds a restored volume under a hidden staging name and renames it into place as its last step, so a bound claim is a complete copy of what the driver walked.
- The driver copies regular files and directories.
- The driver skips every entry that is neither a regular file nor a directory, such as a symlink, a device node, a FIFO or a socket.
- Each restore attempt logs one warning with the count it skipped; a large restore can take several attempts, so you can see several warnings.
- The driver rebuilds a second name of a hard-linked file as a hard link.
- When the Qumulo cluster refuses the link, the driver copies the file instead, and the two names become independent files.
- The driver sets the mode, owner, group and modification time of each restored entry from the snapshot.
- The restore sets no other attribute, so check anything else that your application needs, such as ACLs.
- verify: whether ACLs, extended attributes and named streams of the source arrive on the restored files.
- When the Qumulo cluster refuses to set those four attributes, the restore still finishes, and the entry keeps the attributes its creation gave it.
- Each restore attempt logs one warning with the count of such entries.
- The restored volume's top directory gets the owner and mode of a new volume of its class, and the entries below it keep the snapshot's owners.
- The driver reads the size of the snapshot's data before it copies, and it refuses a claim that is too small with `OutOfRange`.
- The new volume's quota is the size you requested, and the driver sets it after the copy.
- A restored volume gets the class's snapshot policy, so a class with `snapshotSchedule` starts scheduled snapshots of it.

## Steps

1. **Check the claim and its size.**

   ```sh
   kubectl -n acme-apps get pvc acme-data-restored
   ```

   You should now see `Bound` and the capacity you asked for.

2. **Read the controller's restore warnings.**

   ```sh
   kubectl -n qumulo-csi logs deploy/qumulo-csi-driver-controller -c qumulo-csi-driver | grep 'restore'
   ```

   You should now see the line `restore complete`, and perhaps a warning about skipped entries or about refused attributes.
   A warning that entries are not regular files names the count and the first path, and those entries are not in the volume.
   A warning that the array refused to set attributes names the count and the first error.
   verify: the namespace and the controller's name on your release, which this command assumes to be `qumulo-csi` and `qumulo-csi-driver-controller`.

3. **Mount the claim read-only in a check pod.** A read-only mount cannot change what you are about to compare; see [Mount a volume read-only](../volumes/vo4-mount-a-volume-read-only.md).

   ```yaml
   apiVersion: v1
   kind: Pod
   metadata:
     name: acme-check
     namespace: acme-apps
   spec:
     restartPolicy: Never
     containers:
       - name: check
         image: busybox:1.36
         command: ["sleep", "3600"]
         volumeMounts:
           - name: data
             mountPath: /data
             readOnly: true
     volumes:
       - name: data
         persistentVolumeClaim:
           claimName: acme-data-restored
           readOnly: true
   ```

   ```sh
   kubectl -n acme-apps get pod acme-check -w
   ```

   You should now see the pod `Running`.

4. **Compare the files with what you expect.** Count the entries and list a few you rely on.

   ```sh
   kubectl -n acme-apps exec acme-check -- sh -c 'find /data -type f | wc -l'
   kubectl -n acme-apps exec acme-check -- ls -ln /data
   ```

   You should now see the count and the owners and modes you expect.
   verify: that the count matches the number of files the source held when the snapshot was taken.

5. **Look for what the restore skips.** If the old volume still exists, list its entries that are neither regular files nor directories; none of them is in the new volume.

   ```sh
   kubectl -n acme-apps exec <old-pod> -- find /data ! -type f ! -type d
   ```

   You should now see the entries that your workload must create again.
   When the old volume is gone, the controller log of the restore has a warning that gives the number of skipped entries, the path of the first one and its type.

6. **Remove the check pod.**

   ```sh
   kubectl -n acme-apps delete pod acme-check
   ```

   You should now see the pod gone, and the claim is ready for [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md) to continue.

## If the data is not what you expect

- A count of regular files that is lower than the source's does not come from skipped entries, because step 4 counts regular files only; check that you compare with the source as it was when the snapshot was taken.
- Owners that differ on the entries below the top directory mean the Qumulo cluster refused to set them; read the warning in step 2.
- Data that is older than you expected means the snapshot is, because a snapshot holds the data of the moment it was taken, as [Take a snapshot](sn2-take-a-snapshot.md) describes.
- Delete the new claim and restore from another snapshot when the data is wrong.
  Deleting a claim whose class has `reclaimPolicy: Delete` removes its directory tree, as [Delete a volume and know what is kept](../volumes/vo8-delete-a-volume-and-know-what.md) describes.

## Where to go next

- [Restore into a new volume and reconnect the workload](sn5-restore-into-a-new-volume-and.md)
- [Copy a volume](../volumes/vo7-copy-a-volume.md)
- [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md)
