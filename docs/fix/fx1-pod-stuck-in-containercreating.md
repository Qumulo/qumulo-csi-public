---
title: 'Pod stuck in ContainerCreating'
description: Match a pod stuck in ContainerCreating on a Qumulo volume to the refusal the node pod gave when it mounted the volume, and apply the fix for that cause.
type: troubleshooting
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 26/38 found; 12 open
---

# Pod stuck in ContainerCreating

This page is for an on-call engineer whose pod stays in `ContainerCreating` on a volume that the driver provisioned.
It reads the refusal that the [node pod](../glossary.md#node-pod-driver-kubernetes) gave when the [kubelet](../glossary.md#kubelet-kubernetes) asked it to mount the volume.
For a mount that times out, see [Mount timeout](fx2-mount-timeout.md).
For a read-only refusal, see [Volume mounted read-write when it should be read-only](fx4-volume-mounted-read-write-when-it.md).
For the mount options, see [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md).
The examples use the namespace `acme-apps`.

## Symptom

- The pod stays in `ContainerCreating` and does not start.
- verify: that a pod waiting on a mount shows `ContainerCreating` rather than `Pending`.

## How to confirm

1. Read the pod's events for the mount error.

   ```sh
   kubectl -n acme-apps describe pod <pod>
   ```

   verify: that the kubelet event for the failed mount carries the node pod's message.

2. Find the node that runs the pod.

   ```sh
   kubectl -n acme-apps get pod <pod> -o wide
   ```

3. Read the log of the node pod on that node.

   ```sh
   kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
   kubectl -n qumulo-csi logs <node-pod> -c qumulo-csi-driver --tail=100
   ```

   verify: that the driver logs every refusal that the event shows.

## The volume lacks a server or an export path

- Message: `volume context is missing required key(s):` followed by `server`, `exportPath` or both.
- Cause: the PV's volume context lacks a key that the node needs to build the mount source.
- Fix: set both keys in the PV's volume context.
- verify: which source writes these keys for a PV the driver made, and for a static PV.

## The class pins the NFS version twice

- Message: `set the version in one place, not both`, after `volume requests protocol=` and the version.
- Cause: the class sets `protocol` and its `mountOptions` pin a different NFS version.
- Fix: set the version in `protocol` or in `mountOptions`, not both.
- The mount options of a PV cannot be edited, so create the volume again from a corrected class.

## An NFSv3 volume asks for locking

- Message: `the node image runs no rpc.statd, so server-side NFSv3 locking cannot work here`.
- Cause: the volume's `protocol` is `nfs3` and its `mountOptions` ask for `lock`.
- Fix: remove `lock` to mount with `nolock`, or use `protocol: nfs4.1`.

## The class and the mount options name different security flavours

- Message: `Set the flavour in one place, not both`, after `its mount options request`.
- Cause: the class's `securityFlavor` differs from a `sec=` option in its `mountOptions`.
- Fix: keep the flavour in `securityFlavor` only.

## The node has no Kerberos keytab

- Message: `this node has no Kerberos keytab at` or `this node's Kerberos keytab at` and `is empty`.
- Cause: the volume's `securityFlavor` is a Kerberos flavour, and the pod landed on a node that is not joined to the domain.
- Fix: schedule the pod onto a node that is joined to the domain.
- The chart's keytab path is `node.kerberos.keytabPath`; see [Chart values for the node](../reference/chart-values-node.md).

## The target path holds something other than a directory

- Message: `is a symbolic link; the kubelet creates a directory` or `exists and is not a directory, so nothing can be mounted on it`.
- Cause: something other than the kubelet made a link or a file at the volume's publish path on the node.
- Fix: remove it on the node, and the kubelet's next attempt mounts.
- verify: the kubelet's retry interval for a failed mount.

## Another device holds the target

- Message: `already has` and `mounted; cannot publish`.
- Cause: the publish path on the node holds a mount from a different source.
- Fix: unmount that path on the node.
- verify: whether deleting the pod gives the kubelet a new publish path.

## The replica is read-only

- Message: `replica is read-only; promote before publishing`.
- Cause: the volume is a replica that has not been promoted, or its export is read-only on the Qumulo cluster.
- Fix: promote it, or publish the volume read-only; see [Mount a volume read-only](../volumes/vo4-mount-a-volume-read-only.md).
- The retry succeeds once the promote lands.
