---
title: 'Volume mounted read-write when it should be read-only'
description: Match a pod that can write a volume it should only read, or a pod held back by the node's read-only refusal, to its cause, a missing readOnly flag or a kernel that left the mount writable, and fix it.
type: troubleshooting
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 20/33 found; 13 open
---

# Volume mounted read-write when it should be read-only

This page is for an on-call engineer whose pod writes a volume that it should only read, or whose read-only pod the node refuses to publish.
For the steps that make a volume read-only, see [Mount a volume read-only](../volumes/vo4-mount-a-volume-read-only.md).
For the mount options, see [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `acme-apps`.

## Symptom

- A pod writes to a volume that was meant to be read-only.
- Or the pod stays in `ContainerCreating` and its events carry a read-only refusal.

## How to confirm

1. Read the mount line in the pod.

   ```sh
   kubectl -n acme-apps exec <pod> -- grep nfs /proc/mounts
   ```

   You should now see `ro` or `rw` among the options.

2. Read the pod's events for a refusal.

   ```sh
   kubectl -n acme-apps describe pod <pod>
   ```

   verify: that the event text shows the node pod's message.

3. Read the log of the [node pod](../glossary.md#node-pod-driver-kubernetes) on the pod's node.

   ```sh
   kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
   kubectl -n qumulo-csi logs <node-pod> -c qumulo-csi-driver --tail=100
   ```

## Nothing asked for read-only

- Cause: the claim's access mode is `ReadOnlyMany`, and the pod and the PV set no `readOnly`.
- A `ReadOnlyMany` claim without that flag is published read-write.
- Fix: set `readOnly: true` on the pod's `persistentVolumeClaim` volume.
- You should now see `ro` in the pod's mount line after the pod restarts.

## The class sets `ro` and the pod sets nothing

- Cause: a class with `ro` in its `mountOptions` mounts read-only on the node, but the runtime does not bind the volume read-only into the pod.
- On a kernel that leaves the NFS superblock writable, the node refuses that publish.
- Fix: also set `readOnly: true` on the pod's `persistentVolumeClaim` volume.

## The kernel left the mount writable

- Message: `was requested read-only, but the kernel reports the mount at` followed by the path and `read-write`.
- Cause: the node's kernel or NFS client did not honour `ro`, for example by sharing a writable superblock of the same server.
- The node refuses with `FailedPrecondition`.
- The node also unmounts a mount that it just made.
- Fix: set `readOnly: true` on the pod's `persistentVolumeClaim` volume; the node then accepts a read-only mount over a writable superblock.
- verify: which kernels leave an NFS superblock writable, and the RHCOS release where it was seen.
- Record `uname -r` and the node's mountinfo for support, as the message says.

## The node could not read the mount state

- Message: `the read-only state of the mount at` and `could not be read`.
- The node refuses with `Unavailable`, because nothing says the mount is wrong.
- Fix: wait for the kubelet's retry.

## The old mount stays and every retry fails

- Message: `the mount could not be removed`, and `every retry is refused until it is`.
- Cause: the node's unmount of the refused mount failed.
- Fix: unmount the path on the node, or fix what holds it; see [Pod will not terminate](fx3-pod-will-not-terminate.md).

## A republish differs from the mount

- Message: `is already mounted with readonly=` followed by `but was requested with readonly=`.
- Cause: the path on the node holds a mount whose read-only state differs from the new request.
- The node returns `AlreadyExists` and leaves the mount in place.
- Fix: delete the pod so the kubelet unpublishes and publishes again.
- verify: that deleting the pod removes the old mount before the new publish.
