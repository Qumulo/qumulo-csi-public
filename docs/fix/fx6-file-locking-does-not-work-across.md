---
title: 'File locking does not work across nodes'
description: Match two pods on different nodes that each hold the same file lock on a Qumulo volume to its cause, an NFSv3 class that mounts with nolock, and apply the fix, a class that uses NFSv4.1.
type: troubleshooting
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 18/24 found; 6 open
---

# File locking does not work across nodes

This page is for a platform administrator whose workload takes a file lock on a volume shared by pods on different nodes, and finds that both pods hold it.
For the class parameter, see [StorageClass parameters](../reference/storageclass-parameters.md).
For the known limit, see [Known issues and boundaries](../known-issues.md#access-and-locking).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `acme-apps`.

## Symptom

- Two pods on different nodes each get a lock on the same file, and no error is raised.
- A database such as SQLite can instead fail on its first statement from the second node with `disk I/O error`.

## How to confirm

1. Read the protocol the class sets.

   ```sh
   kubectl get storageclass <class> -o jsonpath='{.parameters.protocol}'
   ```

   The answer `nfs3` is the cause on this page.
   An empty answer is the last section.

2. Read the controller log for the warning the driver wrote when it provisioned the volume.

   ```sh
   kubectl -n qumulo-csi logs -l app.kubernetes.io/component=controller -c qumulo-csi-driver | grep 'node-local locking'
   ```

   You should now see `createvolume: multi-node volume on an NFSv3 class has node-local locking only`.

3. Read the log of the [node pod](../glossary.md#node-pod-driver-kubernetes) on each node for the mount option the driver added.

   ```sh
   kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
   kubectl -n qumulo-csi logs <node-pod> -c qumulo-csi-driver | grep nolock
   ```

   You should now see `nodepublish: adding nolock for an NFSv3 mount`.

## The class uses NFSv3

- The node adds the mount option `nolock` to a mount of a class with `protocol: nfs3`.
- The reason in the code is that the node image runs no `rpc.statd`.
- With `nolock`, locks are local to one node, so two pods on different nodes can each hold the same file lock.
- Cause: the class has `protocol: nfs3`.
- The driver provisions such a multi-node volume and logs a warning; it does not refuse it.
- Fix: use a class with `protocol: nfs4.1` for a workload that shares file locks.
- A class parameter cannot be changed on an existing class, so add a new class and move the workload; see [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md).
- The Qumulo cluster must have NFSv4 on; see [Turn on NFSv4 for dedicated exports](../prepare-qumulo/qp4-turn-on-nfsv4-for-dedicated-exports.md).

## The class asks for the lock option

- Message: `server-side NFSv3 locking cannot work here`, when the class is `nfs3` and its `mountOptions` has `lock`.
- Cause: the node cannot serve server-side NFSv3 locking, so it refuses the mount rather than rewrite `lock` to `nolock`.
- Fix: remove `lock` from the class's `mountOptions` and use `protocol: nfs4.1` where locking is in-protocol.

## The class sets no protocol

- The node adds neither a version option nor `nolock` to a class with no `protocol` and no version in its `mountOptions`.
- Cause: the kernel negotiates the version, and the driver cannot say which one a node lands on.
- Fix: set `protocol: nfs4.1` on the class.
- verify: the NFS version and the `local_lock` option in the mount line of a pod, from `kubectl -n acme-apps exec <pod> -- grep nfs /proc/mounts`.
