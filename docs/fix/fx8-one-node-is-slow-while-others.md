---
title: 'One node is slow while others are fine'
description: Compare the mount of a slow node with the mount of a fast node to find the cause, a shared NFS connection, a different Qumulo address or NFS version, or a stale mount, and apply the fix.
type: troubleshooting
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 19/26 found; 7 open
---

# One node is slow while others are fine

This page is for an on-call engineer whose pods on one node read and write a Qumulo volume slowly, while pods on other nodes are fine.
The driver mounts the volume and is not on the data path after that, so the causes below are about the mount that each node holds.
For the mount options, see [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md).
For the addresses, see [Separate storage and management addresses](../prepare-qumulo/qp5-separate-storage-and-management-addresses-set.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `acme-apps`.

## Symptom

- Pods on one node are slow on a volume, and pods on other nodes on the same volume are not.

## How to confirm

1. Find the node of a slow pod and of a fast pod.

   ```sh
   kubectl -n acme-apps get pods -o wide
   ```

2. Read the mount line of each pod and compare the address, the version and the options.

   ```sh
   kubectl -n acme-apps exec <pod> -- grep nfs /proc/mounts
   ```

3. Read the log of the [node pod](../glossary.md#node-pod-driver-kubernetes) on the slow node.

   ```sh
   kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
   kubectl -n qumulo-csi logs <node-pod> -c qumulo-csi-driver --tail=100
   ```

## The two nodes mount from different Qumulo addresses

- The node mounts from the `server` of the volume and the export path, written as given.
- When `server` is a [DNS name](../glossary.md#dns-name-dns), each node resolves it on its own.
- verify: that the kernel resolves the name at mount time, and which address each node got.
- Cause: the nodes reached different Qumulo nodes, one of them busier or farther away.
- Fix: compare the address in the mount line of each node and make the slow node reach the same address as the fast ones.

## The nodes mount a different NFS version

- The driver adds a version option only when the class sets `protocol`.
- With no `protocol`, the kernel of each node chooses the version.
- Cause: nodes on different kernels can land on different versions.
- Fix: set `protocol` on the class so every node mounts the same version.
- A class parameter cannot be changed on an existing class, so add a new class and move the workload; see [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md).

## The pods on one node share one connection

- The driver adds no `nconnect` option of its own.
- The Linux NFS client keeps one connection for each server address, NFS version and transport, so pods on a node that use one address share it.
- Cause: one heavy writer on the slow node delays the metadata calls of every other pod on that node.
- Fix: put `nconnect` in `mountOptions` of every class that mounts from that address, or give classes different Qumulo addresses.
- verify: the effect of `nconnect` on a node, because only the first mount to an address sets it.

## The node holds a stale mount

- Log: `nodepublishvolume: target holds a stale mount; unmounting it and remounting`.
- Cause: the Qumulo cluster rebooted, failed over or lost an export, and the mount on that node no longer works.
- The node pod mounts a fresh one, but a running pod keeps its own bind of the dead mount and does not recover.
- Fix: delete the pod so that it starts on the fresh mount.
- verify: that a pod on a dead hard mount waits rather than fails, and for how long.

## Nothing differs between the nodes

- verify: the network path, the CPU and the NFS client settings of the slow node, which the driver does not read.
