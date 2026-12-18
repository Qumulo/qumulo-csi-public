---
title: 'Make a volume bigger'
description: Grow a bound claim by raising its request, check the new size, and know that the driver never shrinks a volume and that a Helm upgrade can switch expansion on or off for a class.
type: howto
areas: [provisioning, chart]
requires: ['vo1-request-a-volume.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 12/29 found; 3 link-only; 14 open
---

# Make a volume bigger

This page is for an application team whose volume is nearly full.
It raises the request on a bound claim and checks the new size.
For the class setting that allows this, see [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md).
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data` and the namespace `acme-apps`.

## What to know first

- Growing a volume raises the [quota](../glossary.md#quota-qumulo) on the volume's directory on the Qumulo cluster.
- The driver reports that the node has nothing to do, so the pod keeps its mount and does not restart.
- The class must allow expansion, and the chart renders `allowVolumeExpansion: true` on a class that does not set it.
- A platform administrator can set `allowVolumeExpansion: false` on a class in the Helm values.
- The chart's guard against changing an existing class covers `provisioner`, `reclaimPolicy`, `volumeBindingMode` and `parameters`, and `allowVolumeExpansion` is not among them.
- A Helm upgrade can therefore turn expansion on or off for a class that exists.
- The driver does not shrink a volume.
- A request at or below the volume's current quota succeeds and changes nothing.
- A quota is a limit and not a reservation, so growing a volume reserves no space on the Qumulo cluster.
- Two grow requests for one volume run one after the other.

## Steps

1. **Check that the class allows expansion.**

   ```sh
   kubectl -n acme-apps get pvc acme-data -o jsonpath='{.spec.storageClassName}'
   kubectl get storageclass <class> -o jsonpath='{.allowVolumeExpansion}'
   ```

   You should now see `true`.
   When you see `false`, ask your platform administrator to allow expansion, as in [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md).

2. **Raise the request on the claim.**

   ```sh
   kubectl -n acme-apps patch pvc acme-data \
     -p '{"spec":{"resources":{"requests":{"storage":"100Gi"}}}}'
   ```

   You should now see the claim accept the edit.

3. **Wait for the capacity to change.**

   ```sh
   kubectl -n acme-apps get pvc acme-data \
     -o custom-columns='WANTED:.spec.resources.requests.storage,ACTUAL:.status.capacity.storage'
   ```

   You should now see `100Gi` under both headings.
   verify: how long the capacity takes to change on your Kubernetes cluster.

4. **Check that the pod saw the change.**

   ```sh
   kubectl -n acme-apps exec <pod> -- df -h /data
   ```

   You should now see the new size.
   verify: what `df` reports for an NFS mount of a Qumulo directory with a quota, and that the pod was not restarted.

## What the driver does with a smaller request

- A request that is smaller than the current quota is not a shrink: the driver answers with the current size.
- The Kubernetes API server may refuse the edit before the driver sees it.
  verify: whether your Kubernetes version rejects a smaller request on a bound claim.

## If the claim does not grow

- Read the events of the claim.

  ```sh
  kubectl -n acme-apps describe pvc acme-data
  ```

- An edit that the API server rejects means the class has `allowVolumeExpansion` set to false.
- An `Unavailable` error means the Qumulo cluster did not answer, and the request is retried.
- A message that the volume is gone means the directory named by the volume handle no longer exists.
- Other messages, such as those about a replicated volume or the token's privileges, are covered in [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md).

## Where to go next

- [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md)
- [Use volumes in a StatefulSet](vo3-use-volumes-in-a-statefulset.md)
- [Plan capacity and scale](../evaluate/ev10-plan-capacity-and-scale.md)
