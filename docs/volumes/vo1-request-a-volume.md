---
title: 'Request a volume'
description: Ask for a volume with a PersistentVolumeClaim, confirm that it binds and that its quota exists on the Qumulo cluster, and know what to read when the claim stays Pending or a create is retried.
type: howto
areas: [provisioning]
requires: ['../install/in8-verify-the-install.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 30/40 found; 3 link-only; 7 open
---

# Request a volume

This page is for an application team that needs storage that outlives its pods.
You write a [PVC](../glossary.md#pvc-kubernetes) that names a [StorageClass](../glossary.md#storageclass-kubernetes), and the driver creates the [volume](../glossary.md#volume-kubernetes-qumulo) on the Qumulo cluster.
Your platform administrator offers the classes; see [Create a first test volume](../install/in9-create-a-first-test-volume.md) for the same path with a test pod.
For the terms, see the [glossary](../glossary.md).
The examples use the class `acme-shared`, the claim `acme-data` and the namespace `acme-apps`.

## What to know first

- The driver creates one directory on the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) for each claim.
- Kubernetes names the volume `pvc-<uid>`, where `<uid>` is the claim's UID, and the driver uses that name for the directory.
- With the default layout, the directory sits under the class's `basePath`.
- The driver sets a [quota](../glossary.md#quota-qumulo) on the directory equal to the size you request, and reserves nothing in advance.
- The chart sets `volumeBindingMode: Immediate` on every class, so a claim binds without a pod that uses it.
- The driver accepts every access mode that Kubernetes sends, and it refuses only a block volume and an unset mode.
- The driver sets a new volume's directory to mode `0777` unless the class sets `mountPermissions`.
- Every PV the driver creates carries a node affinity that any node running the driver's [node pod](../glossary.md#node-pod-driver-kubernetes) satisfies.
- A class with `reclaimPolicy: Delete` removes the directory and its quota when you delete the claim.
- A class with `reclaimPolicy: Retain` leaves the directory in place.

## Steps

1. **Find the class to use.** Ask your platform administrator which class fits, or list them.

   ```sh
   kubectl get storageclass
   ```

   You should now see the classes, each with `csi.qumulo.com` as its provisioner unless your administrator set another `driverName`.

2. **Write the claim.** Name the class and the size, and choose an access mode.

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: acme-data
     namespace: acme-apps
   spec:
     accessModes: [ReadWriteMany]
     storageClassName: acme-shared
     resources:
       requests:
         storage: 10Gi
   ```

   You should now have a claim file that asks for the size you chose.
   To share one volume between many pods, see [Share one volume between many pods](vo2-share-one-volume-between-many-pods.md).

3. **Apply it and wait for it to bind.**

   ```sh
   kubectl apply -f acme-data.yaml
   kubectl -n acme-apps get pvc acme-data
   ```

   You should now see the claim with status `Bound` and capacity `10Gi`.
   verify: how long a claim takes to bind on your Qumulo cluster.

4. **Mount it in a pod.** Name the claim in the pod's `volumes`.

   ```yaml
   volumes:
     - name: data
       persistentVolumeClaim:
         claimName: acme-data
   ```

   You should now see a pod that starts with the volume mounted at the path you chose.

5. **Confirm the volume on the Qumulo cluster, if you can.** Ask your administrator for the directory and its quota.

   ```sh
   kubectl get pv $(kubectl -n acme-apps get pvc acme-data -o jsonpath='{.spec.volumeName}')
   ```

   You should now see a PV named `pvc-<uid>`, and a directory of that name with a quota of the size you asked for.

## What happens when a create is retried

- A create that a timeout or a controller restart cuts short is retried by the provisioner.
- The retry finds what the first attempt made and finishes it, rather than making a second directory.
- A retry that finds an empty directory with no quota at exactly the volume's path takes it as its own interrupted create.
- It then sets the mode and the quota and continues.
- A retry never adopts a directory that holds files and has no quota, and the claim stays `Pending` with an `already exists` message until an administrator moves that directory away.
- A retry that finds the directory with a quota of another size is refused with `AlreadyExists`.

## StatefulSets

- A StatefulSet's `volumeClaimTemplates` gives each replica its own claim [[K2]](https://v1-35.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/ "Kubernetes: Persistent volumes").
- Each of those claims is its own directory and quota on the Qumulo cluster.
- A claim created this way is named `<template>-<statefulset>-<ordinal>`, for example `data-acme-0`.
- Expanding a volume is done on each claim, as in [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md).

## If the claim stays `Pending`

Read the claim's events first.

```sh
kubectl -n acme-apps describe pvc acme-data
```

- A message that the managed path does not exist on the cluster means the class's `basePath` is missing on the Qumulo cluster; ask your administrator to create it.
- A message that no NFS export covers the path means a shared-subdirectory class has no export above its `basePath`.
- A message that a StorageClass parameter is unknown means the class holds a key the driver does not recognise.
- A message that the Qumulo cluster is unreachable means the driver's request to it got no answer; the provisioner retries.
- A message that block volumes are not supported means the claim asks for `volumeMode: Block`; use a filesystem volume.

## Where to go next

- [Share one volume between many pods](vo2-share-one-volume-between-many-pods.md)
- [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md)
- [Known issues and boundaries](../known-issues.md)
