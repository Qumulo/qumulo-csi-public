---
title: 'Uninstall the driver'
description: Remove the Qumulo CSI driver from a Kubernetes cluster in the order that lets it delete the volumes you no longer want, and see what the chart keeps on the Kubernetes cluster and what stays on the Qumulo cluster.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 15/48 found; 3 link-only; 30 open
---

# Uninstall the driver

This page is for a platform administrator who removes the driver from a [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes).
It orders the work so that the driver can still delete the volumes you want deleted, and it lists what is left behind.
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`, the workload namespace `acme-apps` and the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`.

## When to use this page

- You retire the driver, or you rebuild the namespace or the node pool.
- You want a clean reinstall under the same release name.
- To change a value, use [Upgrade the driver on Kubernetes](ma1-upgrade-the-driver-on-kubernetes.md) instead.

## What to know first

- The chart renders the controller Deployment, the node DaemonSet, the CSIDriver object, RBAC and the node PriorityClass.
- The chart's only Helm hooks are its two test pods, so an uninstall runs no cleanup of its own.
- verify: that `helm uninstall` removes the objects above and runs no other step.
- Each [StorageClass](../glossary.md#storageclass-kubernetes) carries `helm.sh/resource-policy: keep`, so Helm leaves it.
- The chart marks each VolumeSnapshotClass and VolumeReplicationClass the same way.
- The Secret that a class names is yours, not the chart's.
- The chart renders no [PV](../glossary.md#pv-kubernetes), so an uninstall leaves each PV.
- verify: that `helm uninstall` leaves the PVs and the claims.
- A class renders `reclaimPolicy: Delete` unless it sets another value.
- A VolumeSnapshotClass renders `deletionPolicy: Delete` unless it sets another value.
- The driver removes a volume's quota and directory tree in its delete call, which the controller pod serves.
- With the controller gone, nothing deletes a directory, so a claim that you delete after the uninstall leaves the directory on the Qumulo cluster.
- verify: that a PV with `Delete` stays `Released` while no controller runs, and that the delete resumes when the driver is installed again.
- The node pods unmount the volumes, so delete the workloads before the uninstall.
- verify: that a pod that mounts a volume cannot finish terminating after the node pods are gone.
- Replication is off by default.
- When it is on, the driver disables a replication from the finalizer of the VolumeReplication.

## Steps

1. **List what uses the driver.**

   ```sh
   kubectl get pv -o custom-columns=NAME:.metadata.name,CLAIM:.spec.claimRef.name,DRIVER:.spec.csi.driver,RECLAIM:.spec.persistentVolumeReclaimPolicy
   ```

   You should now see each PV of the driver with its reclaim policy.
   The driver name is `csi.qumulo.com` unless the release set another `driverName`.

2. **Decide which data to keep.** A volume whose PV has `Delete` loses its directory when you delete the claim.
   To keep a volume's data, set its PV to `Retain` first.

   ```sh
   kubectl patch pv <pv> -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'
   ```

   You should now see `Retain` for each volume you keep.
   For what a delete removes, see [Delete a volume and know what happens](../volumes/vo8-delete-a-volume-and-know-what.md).

3. **Turn replication off, if it is on.** Follow [Turn replication off](../site-failure/dr20-turn-replication-off.md), before any chart change.
   You should now see no `VolumeReplication` in `acme-apps`.

4. **Delete the workloads, then the snapshots and claims.**

   ```sh
   kubectl -n acme-apps delete deployment acme-orders
   kubectl -n acme-apps delete volumesnapshot acme-data-snap
   kubectl -n acme-apps delete pvc acme-data
   ```

   You should now see the pods gone, and the PVs of the deleted claims gone or `Released`.
   A snapshot on the Qumulo cluster stays when its VolumeSnapshotClass has `deletionPolicy: Retain`.

5. **Uninstall the release.**

   ```sh
   helm uninstall qumulo-csi -n qumulo-csi
   ```

   You should now see Helm print that the release was uninstalled.

6. **Delete the classes that remain.** Delete only the classes that nothing uses.

   ```sh
   kubectl delete storageclass qumulo-nfs
   kubectl delete volumesnapshotclass qumulo-snapshots
   kubectl delete volumereplicationclass qumulo-dr-to-b
   ```

   You should now see no class of the driver.
   A reinstall under the same release name takes the classes back over, and under another name it is refused until you delete them.
   verify: that Helm refuses a class it did not create under another release name.

7. **Delete the namespace and retire the token.**

   ```sh
   kubectl delete namespace qumulo-csi
   ```

   You should now see the namespace gone, with the Secret that held the token.
   Keep the token if you plan to reinstall, and otherwise delete it on the Qumulo cluster [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
   verify: that deleting the namespace deletes the token Secret.

8. **Check each node before you clean it by hand.** The driver moves files that landed on a node's own disk to a directory named for the driver.
   The directory sits beside the plugin directory, in the kubelet directory.
   The kubelet directory is `/var/lib/kubelet` by default.

   ```sh
   ls /var/lib/kubelet/csi.qumulo.com-orphaned/
   ```

   You should now see an empty directory, or none.
   A file in it may be the only copy of a pod's data, so copy it out before you remove anything.
   The driver has no code that removes this directory.

## What stays on the Qumulo cluster

- The directory, quota and export of every volume whose claim you did not delete, and of every volume you set to `Retain`.
- The snapshots of every volume, because the driver has no code that deletes a snapshot when it deletes a volume; see [Delete a volume and know what happens](../volumes/vo8-delete-a-volume-and-know-what.md).
- The replica and its export on the peer Qumulo cluster, because Disable deletes no data; see [Turn replication off](../site-failure/dr20-turn-replication-off.md).
- The user, role and token that you made for the driver.
- To list the objects that carry the driver's names, see [List what the driver created on each Qumulo cluster](../monitor/mo8-list-what-the-driver-created-on.md).

## If something goes wrong

- A PV stays `Released` after you delete its claim, because the driver is gone; install the driver again with the same classes, and the delete resumes.
- A VolumeReplication that will not delete holds a finalizer that the driver served; see [Turn replication off](../site-failure/dr20-turn-replication-off.md).
- verify: what Helm does on `helm uninstall` when the csi-addons CRD was removed before the release.
- A reinstall under a new release name is refused while the old classes exist; delete them as in step 6.
- For limits that are known and not fixed, see [Known issues and boundaries](../known-issues.md).

## Where to go next

- [Install with Helm](../install/in2-install-with-helm.md)
- [Install on OpenShift](../install/in5-install-on-openshift.md)
