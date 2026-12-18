---
title: Plan capacity and scale
description: Find the limits in the Qumulo CSI driver that matter for capacity and scale, what each volume costs on the Qumulo cluster and in the controller pod, and what you must measure yourself.
type: howto
areas: [provisioning, chart, metrics]
requires: []
---

# Plan capacity and scale

This page is for the architect or on-call SRE who sizes an install before the first volume.
It collects the limits and costs the driver's code and chart settle, and it marks what only a measurement on your own clusters can settle.
This page does not repeat the hard limits on sizes and names.

[Volume size and name limits](../reference/supported-features-and-limits.md#volume-size-and-name)

[Glossary](../glossary.md)

## Steps

1. **Count your volumes by layout.** Write down how many volumes each [StorageClass](../glossary.md#storageclass-kubernetes) will hold and which layout it uses.
   A [shared subdirectory](../glossary.md#shared-subdirectory-driver) volume is a directory with a quota under one export that you create once.
   A [dedicated export](../glossary.md#dedicated-export-driver) volume also gets its own NFS export, which is one more entry in the export table of the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) for each volume.
   You should now see one number of volumes per class, and one number of exports per dedicated class.

2. **Set each volume's size and plan the sum.** The volume's quota is set to the size the claim requests.
   A request at or below the current size changes nothing, so a volume cannot shrink.

3. **Plan restores.** A restore from a snapshot refuses more than 50,000 entries, where files and directories both count.
   It also refuses more than 2 TiB.
   Each controller runs at most 4 restores at once.
   A restore beyond that returns `Aborted`, so the provisioner retries it later.
   You should now see which of your snapshots a restore would refuse.

4. **Size the controller sidecars.** `csi-provisioner` and `csi-resizer` keep every claim and PersistentVolume of the Kubernetes cluster in memory, so their memory grows with the number of volumes.
   The chart README measured about 25 MiB of growth in `csi-provisioner` for every 1,000 volumes on OpenShift 4.22.
   The chart README says the defaults leave room for about 15,000 volumes.
   The memory limit defaults are 512 MiB for `csi-provisioner` and 256 MiB for `csi-resizer`.
   The values are `controller.provisionerResources` and `controller.resizerResources`.
   You should now see the memory of each container with `kubectl top pod --containers`.

5. **Decide the controller replica count.** The chart runs two controller replicas by default.
   The replicas use leader election, so one of them works at a time.

6. **Leave the volume inventory off unless you need it.** `ListVolumes` and `ControllerGetVolume` stay off until `controller.inventory.enabled` is set.
   With it on, each call lists the StorageClasses through the Kubernetes API.
   It lists the base directory of every class, and then reads one quota for each entry on the page it returns.
   If the base directory of a class cannot be listed, the whole listing fails.

7. **Decide on capacity reporting.** The chart leaves it off (`sidecars.capacity.enabled`).
   With it on, the answer for a class is the tighter of the Qumulo cluster's free space and the room left under the quota on the class's base folder.

8. **Decide on metrics.** The chart leaves metrics off.
   Each volume adds up to three per-volume series on the controller, for quota, used bytes and replication protection.
   The driver compares them with the existing PersistentVolumes every 10 minutes.
   For the series and the dashboard, see [Metrics](../reference/metrics.md).

## Costs the driver does not hide

- Some calls read a whole table on the Qumulo cluster, so their cost grows with the table.
  See [Known issues and boundaries](../known-issues.md#the-driver-reads-whole-tables-where-the-qumulo-api-has-no-lookup).
- Deleting a volume waits for the tree delete for up to 10 seconds, and then asks Kubernetes to retry.
- The chart sets `fsGroupPolicy` to `None`.
- The chart README says that with `File` the kubelet makes two NFS `SETATTR` calls for every file at every pod start.

## Where to go next

- [Supported features and limits](../reference/supported-features-and-limits.md)
- [Choose a volume layout](ev6-choose-a-volume-layout-shared-subdirectory.md)
- [Chart values: controller](../reference/chart-values-controller.md)
