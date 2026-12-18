---
title: 'Watch capacity'
description: Turn on the capacity sidecar to get one CSIStorageCapacity object for each StorageClass and the cluster capacity series, read what the number means, and see which panels and alerts watch free space and quota.
type: howto
areas: [metrics, chart, provisioning]
requires: ['mo2-turn-on-the-driver-s-metrics.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 27/43 found; 3 link-only; 13 open
---

# Watch capacity

This page is for an on-call SRE or platform administrator who wants to see how much space each [StorageClass](../glossary.md#storageclass-kubernetes) can still provision.
It shows how to turn on capacity reporting and read the result with `kubectl` and Prometheus.
For every series, see [Metrics](../reference/metrics.md).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`.

## What to know first

- Capacity reporting is off, because `sidecars.capacity.enabled` is `false` by default.
- With it on, the provisioner [sidecar](../glossary.md#sidecar-kubernetes) asks the driver for the capacity of each StorageClass, and publishes one `CSIStorageCapacity` object for each.
- The driver answers each request from the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) that the StorageClass names, so each Qumulo cluster is reported on its own.
- The driver reads the StorageClass's provisioner Secret from the Kubernetes API to do this.
- The number is the lesser of two figures: the free space of the Qumulo cluster, and the room left under the [quota](../glossary.md#quota-qumulo) on the class's `basePath`.
- The room under a quota is its limit minus its usage, and a full quota reports 0.
- When the Qumulo cluster reports no usage for that quota, the driver uses the limit instead, which is a loose upper bound.
- A class whose `basePath` has no quota reports the free space of its Qumulo cluster, so classes on one Qumulo cluster then report the same number.
- The driver rounds the number down to a whole gibibyte, and leaves a figure below one gibibyte exact.
- The chart sets `volumeBindingMode: Immediate` on its classes, so Kubernetes does not use the objects to place pods.
- A StorageClass made outside the chart with `volumeBindingMode: WaitForFirstConsumer` is a different case.
- The chart sets `storageCapacity` on the CSIDriver object from `sidecars.capacity.enabled`.
- verify: that the scheduler then holds back a pod on such a class whose object reports 0 or does not exist yet.
- The driver reports a full quota as 0 and not as unbounded.

## Steps

1. **Turn capacity reporting on, then upgrade the release.** Put this in your values file.

   ```yaml
   sidecars:
     capacity:
       enabled: true
   ```


   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   The chart gives the provisioner the flags that publish the objects for classes with `Immediate` binding, and it sets `storageCapacity` on the CSIDriver object.
   The chart also grants the controller the right to manage `CSIStorageCapacity` objects, only when this value is on.
   You should now see the controller pod roll.
   verify: that the controller pod is Ready after the upgrade, with `kubectl -n qumulo-csi get pods`.

2. **Read the `CSIStorageCapacity` objects with `kubectl`.**

   ```sh
   kubectl get csistoragecapacity --all-namespaces
   ```

   You should now see an object for each StorageClass of the driver that reports capacity.
   verify: the namespace in which your Kubernetes cluster lists the objects, and that the figures match what the Qumulo web interface shows.

3. **Read the series, if the metrics are on.**
   With `metrics.enabled` set as in [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md), the controller serves `csi_qumulo_cluster_capacity_bytes` and `csi_qumulo_cluster_free_bytes`.
   Both carry the label `cluster`, which is the host of the Qumulo cluster's REST address.
   For example, query the free fraction.

   ```text
   csi_qumulo_cluster_free_bytes / csi_qumulo_cluster_capacity_bytes
   ```

   You should now see one value for each Qumulo cluster that a class has asked about.
   The series have no `class` label, because they describe the Qumulo cluster and not the class.

4. **Read the dashboard panel.**
   The row `Capacity and quotas` of [the dashboard](mo3-install-the-dashboard.md) has the panel `Array free space`, which plots both series.
   You should now see the free and the total space of each Qumulo cluster.

5. **Watch the volumes nearest their quota.**
   The panel `Volumes nearest their quota` shows the ratio of `csi_qumulo_volume_used_bytes` to `csi_qumulo_volume_quota_bytes`.
   The starter alert `QumuloCSIVolumeNearQuota` fires when that ratio is above `metrics.prometheusRule.volumeNearQuotaRatio`, which is `0.9` by default.
   To render the alert, see [Set up alerts](mo4-set-up-alerts.md).
   You should now see the volumes that are closest to their limit.
   This watches each volume, and the capacity series watch the Qumulo cluster.

## How fresh the figures are

- The two cluster series are set when the driver reads the free space of a Qumulo cluster, and nothing else sets them.
- That read happens only when the sidecar asks, so without `sidecars.capacity.enabled` the series stay absent.
- The driver reuses a free-space read of the same Qumulo cluster and token for half a minute.
- The driver remembers that a `basePath` has no quota for five minutes, so a quota you add there can take that long to show.
- verify: how often the provisioner polls, in the sidecar's flags on your Kubernetes cluster.

## When a class reports no capacity

- A class whose provisioner Secret reference contains a template such as `${pvc.namespace}` cannot report capacity, because there is no claim to fill the template.
- Every other class keeps reporting.
- A class that names a Secret that does not exist fails with a message that names the Secret.
- A class that names a Secret the controller may not read fails with a message that points to `rbac.extraSecrets` and `rbac.clusterWideSecrets`.
- A Qumulo cluster that does not answer makes that class's request fail with the code `Unavailable`.
- A StorageClass `server`, `apiUrl` or CA bundle that cannot reach the REST API, such as a name that does not resolve, makes the request fail with `InvalidArgument`.
- A class with no provisioner Secret name or namespace fails with a message that names both settings.
- A class whose Secret holds no token for its Qumulo cluster fails with a message that says so.
- A class whose parameters fail the parser that `CreateVolume` uses fails with `InvalidArgument`.
- The driver returns each of these as the reply to the provisioner's request, so the class has no `CSIStorageCapacity` object.
- verify: that the message shows in the log of the `csi-provisioner` container of the controller pod.
- A request that carries no parameters is answered with 0.

## Where to go next

- [Set up alerts](mo4-set-up-alerts.md)
- [Metrics](../reference/metrics.md)
- [Install the dashboard](mo3-install-the-dashboard.md)
