---
title: 'Pod will not terminate'
description: Match a pod stuck in Terminating on a Qumulo volume to the node pod's unmount refusal or escalation, and apply the fix for a dead server, a shared superblock or files left on the node.
type: troubleshooting
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 28/41 found; 13 open
---

# Pod will not terminate

This page is for an on-call engineer whose pod stays in `Terminating` on a Qumulo volume.
It reads what the [node pod](../glossary.md#node-pod-driver-kubernetes) did when the [kubelet](../glossary.md#kubelet-kubernetes) asked it to unmount.
For a pod that never starts, see [Pod stuck in ContainerCreating](fx1-pod-stuck-in-containercreating.md).
For the chart values, see [Chart values for the node](../reference/chart-values-node.md).
The examples use the namespace `acme-apps`.

## Symptom

- The pod stays in `Terminating` after its deletion.
- Its node still lists the volume's mount.

## How to confirm

1. Find the pod's node.

   ```sh
   kubectl -n acme-apps get pod <pod> -o wide
   ```

2. Read the log of the node pod on that node for the unmount lines.

   ```sh
   kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
   kubectl -n qumulo-csi logs <node-pod> -c qumulo-csi-driver --tail=200
   ```

   You should now see lines that begin `nodeunpublishvolume:` for the pod's mount.

3. Check whether the Qumulo cluster answers from that node.
   verify: which command in the node image tests the Qumulo cluster's NFS port.

## How the node unmounts

- The node runs a plain `umount` first and waits `30s` for it by default.
- If that fails, the node runs `umount -f`, then `umount -l`, and stops at the first one after which the mount is gone from the mount table.
- It answers OK only when the mount is gone from the mount table, not when `umount` exits clean.
- The node opens that ladder only when the error says the server is gone, or when a statfs on the mount also fails.
- A `target is busy` error on a server that still answers is returned to the kubelet unchanged, and the node forces nothing.

## The Qumulo cluster is down or unreachable

- Log line: `nodeunpublishvolume: unmount did not clear the mount; escalating`.
- Cause: the plain `umount` blocks on a server that does not answer, so the node escalates.
- Log line: `nodeunpublishvolume: target unmounted only after escalating`, when the ladder cleared the mount.
- Fix: wait for the forced rungs to finish, or restore the Qumulo cluster.
- verify: whether a pod on a dead mount terminates within its grace period.

## The unmount is slow, not hung

- Message: `the server still answers a statfs on the mount, so the unmount is slow rather than hung and is not forced`.
- Cause: the plain `umount` outlasted its limit, but the server answered a statfs.
- The node does not force it, because `umount -f` would abort the in-flight writes.
- Fix: wait; the kubelet retries.
- To wait longer before the node forces, raise `node.unmountTimeout` to a Go duration.
- Keep it below the workload pod's `terminationGracePeriodSeconds`.
- verify: the grace period that the pod's spec sets.

## Other mounts share the superblock

- Log line: `skipping umount -f: other mounts share the target's NFS superblock`.
- Cause: the kernel shares one NFS superblock across mounts of one server, and `umount -f` would abort the other pods' I/O.
- The node then goes straight to `umount -l`, which detaches the target and aborts nothing.
- A mount that an administrator made outside the node pod's mount namespace is not protected by this check.

## The mount stays in the mount table

- Message: `is still in the mount table after umount, umount -f and umount -l`.
- Cause: every rung ran and the mount is still listed.
- Fix: read the first error that the message carries, and clear what it names.
- verify: what else on a node can hold a mount that a lazy unmount does not detach.

## Files landed on the node's own disk

- Message: `is not mounted but holds files`, with `nothing was deleted`.
- Cause: writes reached the node's disk after the NFS mount went away, and the node could not move them aside.
- Fix: copy what you need out of the target directory, then remove it; the unpublish completes.
- When the move succeeds, the node moves the files into a subfolder of a folder in the kubelet directory whose name ends in -orphaned.
- The node logs the new path under the key `movedTo`.
- verify: the folder's full name on a real node.

## A pod on a stale mount

- Message: `a running container keeps the dead mount: delete the pod to get a fresh one`.
- Cause: the server no longer honours the mount's handle, and the running container keeps its own bind of it.
- Fix: delete the pod so it is rescheduled onto a fresh mount.
