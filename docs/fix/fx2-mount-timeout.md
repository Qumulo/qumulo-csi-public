---
title: 'Mount timeout'
description: Match a pod that waits on a Qumulo volume to the node pod's mount timeout, read the fixed limit, and find the cause on the network, the name or the mount options.
type: troubleshooting
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 15/34 found; 18 open; 1 unchecked
---

# Mount timeout

This page is for an on-call engineer whose pod waits on a volume because the node pod's mount did not finish in time.
For other mount refusals, see [Pod stuck in ContainerCreating](fx1-pod-stuck-in-containercreating.md).
For the mount options, see [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `acme-apps`.

## Symptom

- The pod stays in `ContainerCreating`.
- The mount error in the pod's events names a timeout.
- verify: that the event text shows the node pod's message.

## How to confirm

1. Read the pod's events.

   ```sh
   kubectl -n acme-apps describe pod <pod>
   ```

2. Read the log of the [node pod](../glossary.md#node-pod-driver-kubernetes) on the pod's node.

   ```sh
   kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
   kubectl -n qumulo-csi logs <node-pod> -c qumulo-csi-driver --tail=100
   ```

3. Look for the message below.
   - Message: `mounting` the source and the target, then `did not complete within`.
   - The node answers the call with the gRPC code `DeadlineExceeded`.
   - The log line `nodeserver: mount operation timed out; it may still be retrying in the kernel` carries the same event, at error level.

## What the timeout means

- The node waits `90 * time.Second` for one mount before it answers.
- The message prints that wait as `1m30s`.
- No chart value or flag sets that wait.
- The timeout does not end the mount; the mount command keeps running on the node.
- The node keeps one mount in flight for each source and target, so the retry waits on it and starts no second one.
- The node records the target as unconfirmed, so a retry that finds the mount in place checks it again.
- The node's separate `node.unmountTimeout` bounds unmounts, not mounts; see [Pod will not terminate](fx3-pod-will-not-terminate.md).

## The node cannot reach the Qumulo cluster

- Cause: the node has no route to the Qumulo cluster's NFS address, or a firewall drops the traffic.
- Fix: restore the path from the node to the address in the PV's `server` value.
- verify: which command from the node tests the NFS path, such as `showmount` or a `mount` by hand in the node image.
- You should now see the kubelet's next retry mount the volume.
- verify: how long the kubelet waits before it retries a failed mount.

## The server name does not resolve on the node

- Cause: the PV's `server` is a DNS name that the node cannot resolve.
- Fix: correct the name in DNS, or in the class if the name is wrong; see [Choose addressing before provisioning](../evaluate/ev8-choose-addressing-before-provisioning-dns-name.md).
- A PV keeps its volume context, so create the volume again after a class change.
- verify: whether an unresolved name ends in a timeout or in an earlier error.

## The mount is slow, not dead

- Cause: NFS negotiation, DNS or a busy Qumulo cluster take longer than that limit.
- A slow mount may still succeed behind the timeout.
- Fix: wait; the retry waits on the mount in flight.
- verify: whether the pod starts once the first mount finishes.

## The class mounts with `hard`

- A class that sets no `mountOptions` gets `hard` and `timeo=600`.
- For `protocol` `nfs3`, that default also adds `nolock`.
- verify: whether `hard` makes the kernel retry a mount past that limit when the Qumulo cluster is down.
- Fix: keep `hard` for running volumes, and restore the Qumulo cluster; see [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md).
