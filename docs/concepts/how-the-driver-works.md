---
title: How the driver works
description: What runs in the controller pods and the node pods of the Qumulo CSI driver, and what happens to a volume from creation to deletion, including how the controller reaches the Qumulo cluster.
type: concept
areas: [chart, provisioning, replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 61/92 found; 5 link-only; 26 open
---

# How the driver works

This page tells a platform administrator or on-call SRE what runs where and what happens in a volume's life.
For the terms, see the [glossary](../glossary.md).

## Two images, two kinds of pod

- The driver ships as two images, one for the controller and one for the node.
- Both images hold the same driver binary.
- A mode setting decides which services the binary serves: the controller image serves the controller service and the node image serves the node service.
- The Helm chart runs the controller image in a Deployment and the node image in a DaemonSet.
- The controller image is built on Red Hat UBI micro and runs as a non-root user.
- The node image adds an NFS client userland to UBI micro, because mounting runs the system `mount` command.
- The node image uses `tini` as its first process, so that mount helpers left behind by a forced unmount are cleaned up.

## What runs in the controller pods

- The chart runs two controller replicas by default.
- The replicas use leader election by default, so one of them works at a time.
- The controller pod holds the driver container and the CSI sidecars.
- `csi-provisioner` turns a PVC into create and delete requests to the driver.
- `csi-resizer` turns a PVC size change into an expand request.
- `liveness-probe` checks that the driver container is alive.
- `csi-snapshotter` handles the Kubernetes VolumeSnapshot objects, and it is off by default (`sidecars.snapshotter.enabled`).
- The snapshot sidecar needs the cluster-wide snapshot CRDs, and without them the whole controller pod fails to start.
- The `csi-external-health-monitor-controller` sidecar is off by default (`sidecars.healthMonitor.enabled`).
- The capacity reporting of `csi-provisioner` is off by default (`sidecars.capacity.enabled`).
- The `csi-addons` sidecar is off by default (`sidecars.csiAddons.enabled`).
- The `csi-addons` sidecar turns `VolumeReplication` objects into replication requests to the driver.
- The `csi-addons` sidecar cannot start without the csi-addons CRDs.
- The chart does not run `csi-attacher`.
- The reason is that the driver declares that no attach step is needed, so Kubernetes creates no VolumeAttachment objects.

## What runs in the node pods

- The node pod runs on every node, as a DaemonSet.
- It holds the driver container and two sidecars: `node-driver-registrar` and `liveness-probe`.
- `node-driver-registrar` registers the driver with the kubelet.
- The driver container is privileged, because it mounts NFS in the host's namespace.
- The node service never calls the Qumulo REST API, so a Qumulo API token does not reach a worker node.
- The `csi-addons` sidecar does not run in the node pod.

## How the controller reaches the Qumulo cluster

- Every call the controller makes to a Qumulo cluster is a REST call over HTTPS.
- The call carries a bearer token.
- The token comes from the Kubernetes Secret that the StorageClass names for that request.
- The address comes from the StorageClass parameters `server` and `apiUrl`, or from the volume handle for a later request on an existing volume.
- The controller builds a new client for each request.
- A rotated Secret applies on the next request, with no restart, except that capacity reports may use the previous contents for up to 10 seconds.
- It holds no Qumulo cluster address of its own.
- A request with no token fails, and the driver has no fallback credential.
- Because the address and token come with each request, one controller can serve more than one Qumulo cluster.
- The controller keeps short-lived lookup hints, such as the ID of an export it found, and it reads each one back from the Qumulo cluster before use.
- The driver container opens no watch on the Kubernetes API; the sidecars do the watching.
- Listing volumes and reading one volume's state are the exceptions, and they stay off until `controller.inventory.enabled` is set.
- The liveness check reports only that the driver is alive, and it does not contact a Qumulo cluster.

## Create a volume

- A volume is a directory on the Qumulo cluster with a [quota](../glossary.md#quota-qumulo).
- `csi-provisioner` sends a create request when a PVC names a StorageClass.
- The controller creates the directory first.
- It then sets the directory's mode and owner.
- It sets the quota next, before the export and the snapshot policy, so the directory is never reachable without its size limit.
- If the quota cannot be set, the controller deletes the directory it just made.
- In the [shared subdirectory](../glossary.md#shared-subdirectory-driver) layout, the directory sits under `basePath`.
- In that layout, the controller does not create an export; it checks that an export an administrator created covers the directory.
- It refuses the create if no export covers the directory.
- In the [dedicated export](../glossary.md#dedicated-export-driver) layout, the controller also creates one NFS export for the volume.
- For the choice between the layouts, see [Choose a volume layout](../evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md).
- If a `snapshotSchedule` is set, the controller creates a snapshot policy named `csi-<volume>` last.
- The controller answers with a volume handle of the form `<server>#<apiURL>#<realPath>`.
- The handle is how a later delete, expand or snapshot request finds the Qumulo cluster and the directory, because those requests carry no StorageClass parameters.
- A retry of an interrupted create adopts the directory the first attempt made.
- Kubernetes then creates the PV and binds the PVC.

## Publish a volume to a pod

- When a pod that uses the PV is scheduled, the kubelet asks the node service to publish the volume.
- The node service takes the server and export path from the volume context stored in the PV.
- It mounts `<server>:<export path>` with the system `mount` command.
- For an NFSv3 mount that does not set locking itself, it adds the `nolock` option.
- The node image runs no `rpc.statd`, which is why `nolock` is added.
- The driver does not stage the volume on the node first.
- The driver does not run an attach step.
- Unpublishing unmounts the target, and it tries a forced unmount when a plain one fails.

## Expand a volume

- When you raise the size of the PVC, `csi-resizer` sends an expand request.
- The controller raises the directory's quota.
- No node-side step follows, because the quota is the capacity.
- If the volume is a replication source, the controller raises the quota on the peer first.
- A volume cannot shrink.
- verify: that a pod using the volume sees the new size without a restart.

## Snapshot and restore

- A Kubernetes VolumeSnapshot makes `csi-snapshotter` ask the driver for a snapshot.
- The controller takes a Qumulo snapshot of the volume's directory.
- A VolumeSnapshot object works only when `csi-snapshotter` is on.
- A StorageClass `snapshotSchedule` creates a snapshot policy without `csi-snapshotter`.
- A restore is a create request whose source is a snapshot.
- The driver copies the snapshot's files into a staging directory on the Qumulo cluster and renames it into place when the copy is complete.
- A large restore can take several retries before the PVC binds.
- A scheduled snapshot comes from a snapshot policy and not from the VolumeSnapshot sidecar.

## Delete a volume

- When the PV is reclaimed, `csi-provisioner` sends a delete request.
- If the volume has its own export, the controller removes the export first.
- It then deletes the quota.
- It then starts a tree delete of the directory and waits briefly for it.
- If the tree delete takes longer than the wait, the request is retried and the PV stays until it finishes.
- In the shared subdirectory layout, the shared export stays.

## Where replication fits

- Replication is a separate feature, and the `csi-addons` sidecar and the driver's replication service carry it.
- The replication service runs in the controller pod.
- For the layers and what the driver does and does not do, see [Replication](replication.md).

## Where to look next

- The StorageClass settings are in [StorageClass parameters](../reference/storageclass-parameters.md).
- The chart settings are in [Chart values](../reference/chart-values.md).
- The supported features and their limits are in [Supported features and limits](../reference/supported-features-and-limits.md).
