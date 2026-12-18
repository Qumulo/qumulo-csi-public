---
title: 'Mount a volume read-only'
description: Make a pod see a volume read-only with the readOnly flag on its claim reference, know what a read-only class does instead, and read the refusal the node gives when the kernel leaves the mount writable.
type: howto
areas: [provisioning, chart]
requires: ['vo2-share-one-volume-between-many-pods.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 12/26 found; 3 link-only; 11 open
---

# Mount a volume read-only

This page is for an application team whose pod must read a volume and never write it, such as a reader of a shared data set.
It sets `readOnly: true` on the pod's claim reference and says what the driver does with it.
You need a claim made as in [Request a volume](vo1-request-a-volume.md) and shared as in [Share one volume between many pods](vo2-share-one-volume-between-many-pods.md).
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-shared-data` and the namespace `acme-apps`.

## What to know first

- A pod's or a PV's `readOnly` flag is passed to the driver when the node mounts the volume.
- When that flag is set, the driver adds `ro` to the mount options.
- The access mode `ReadOnlyMany` alone does not set that flag, so such a claim is published read-write unless the pod or the PV sets `readOnly`.
- A class with `ro` in its `mountOptions` is mounted read-only on every node that uses it.
- A class that sets `mountOptions` has them rendered as written, so a class that sets only `ro` loses the default `hard` and `timeo=600`.
- After a read-only mount, the node reads the node's mount information to check that the kernel made the mount read-only.
- When the kernel left the mount writable, the node refuses the publish with `FailedPrecondition`.
- A read-only mount over a writable NFS superblock is accepted only when the request itself is `readOnly`.
- That exception exists because the runtime then binds the volume read-only into the container.
- A volume that is read-only only through the class's `ro` has no such bind, so the node refuses it in that case.

## Steps

1. **Set `readOnly` on the claim reference in the pod.**

   ```yaml
   volumes:
     - name: data
       persistentVolumeClaim:
         claimName: acme-shared-data
         readOnly: true
   ```

   You should now have a pod spec whose volume is marked read-only.

2. **Apply the pod and wait for it to start.**

   ```sh
   kubectl -n acme-apps get pod <pod>
   ```

   You should now see the pod `Running`.

3. **Check that the mount is read-only.** Read the mount line on the node that runs the pod.

   ```sh
   grep <volume> /proc/mounts
   ```

   You should now see `ro` among the options.
   verify: the mount line on your node, and that a write from the pod fails with a read-only file system error.

4. **Make every pod read-only through the class, if the whole class is read-only.** Ask your platform administrator to add `ro` to the class's `mountOptions`, together with the options the class already uses.
   Changing a class is covered in [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).
   You should now see `ro` on every mount of that class.
   Also set `readOnly: true` in the pod, so the runtime binds the volume read-only too.

## If the pod does not start

- Read the events of the pod.

  ```sh
  kubectl -n acme-apps describe pod <pod>
  ```

- A message that the kernel reports the mount read-write means the node's kernel or NFS client did not honour `ro`.
- The message says that `readOnly: true` on the pod's claim volume makes the runtime bind the volume read-only and lets the publish through.
- Record the output of `uname -r` and the node's mountinfo for support when it persists.
- A message that the read-only state could not be read is retried, because the node could not confirm the mount and did not find it wrong.

## Where to go next

- [Share one volume between many pods](vo2-share-one-volume-between-many-pods.md)
- [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md)
- [Run as non-root and get file permissions right](vo5-run-as-non-root-and-get.md)
