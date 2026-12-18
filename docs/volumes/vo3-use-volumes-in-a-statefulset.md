---
title: 'Use volumes in a StatefulSet'
description: Give each StatefulSet replica its own claim and its own directory on the Qumulo cluster, check the claims, and know what happens to them when you scale down or delete the StatefulSet.
type: howto
areas: [provisioning, examples]
requires: ['vo1-request-a-volume.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 6/27 found; 4 link-only; 17 open
---

# Use volumes in a StatefulSet

This page is for an application team that runs a database, a queue or another workload where each replica needs its own storage.
It adds `volumeClaimTemplates` to a StatefulSet so that each replica gets its own [PVC](../glossary.md#pvc-kubernetes).
You need a class and a first claim made as in [Request a volume](vo1-request-a-volume.md).
To share one volume between many pods instead, see [Share one volume between many pods](vo2-share-one-volume-between-many-pods.md).
For the terms, see the [glossary](../glossary.md).
The examples use the class `acme-shared`, the StatefulSet `acme-worker` and the namespace `acme-apps`.

## What to know first

- A StatefulSet's `volumeClaimTemplates` gives each replica its own claim [[K2]](https://v1-35.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/ "Kubernetes: Persistent volumes").
- The driver sees only the claims, so it has no StatefulSet logic of its own.
- Each claim becomes its own [directory](../glossary.md#directory-qumulo-driver) and [quota](../glossary.md#quota-qumulo) on the Qumulo cluster.
- A claim made from a template is named `<template>-<statefulset>-<ordinal>`, so the template `data` in `acme-worker` gives `data-acme-worker-0`.
- The driver accepts every access mode that is set, so a template that asks for `ReadWriteOnce` is accepted.
- The driver does not enforce `ReadWriteOnce` itself, as [Share one volume between many pods](vo2-share-one-volume-between-many-pods.md) explains.
- A class with `reclaimPolicy: Delete` removes the directory and its quota when the claim is deleted.
- A class with `reclaimPolicy: Retain` leaves the directory in place when the claim is deleted.
- The chart renders `reclaimPolicy: Delete` on a class that does not set one.

## Steps

1. **Write the StatefulSet.** Put the claim in `volumeClaimTemplates` and mount it by the template's name.

   ```yaml
   apiVersion: apps/v1
   kind: StatefulSet
   metadata:
     name: acme-worker
     namespace: acme-apps
   spec:
     serviceName: acme-worker
     replicas: 3
     selector:
       matchLabels: {app: acme-worker}
     template:
       metadata:
         labels: {app: acme-worker}
       spec:
         containers:
           - name: app
             image: busybox:1.36
             command: ["sh", "-c", "sleep 3600"]
             volumeMounts:
               - {name: data, mountPath: /data}
     volumeClaimTemplates:
       - metadata:
           name: data
         spec:
           accessModes: [ReadWriteOnce]
           storageClassName: acme-shared
           resources:
             requests:
               storage: 10Gi
   ```


2. **Apply it and list the claims.**

   ```sh
   kubectl apply -f acme-worker.yaml
   kubectl -n acme-apps get pvc
   ```

   You should now see `data-acme-worker-0`, `data-acme-worker-1` and `data-acme-worker-2`, each `Bound` with capacity `10Gi`.

3. **Check that each claim has its own volume.** Read the PV name of each claim.

   ```sh
   kubectl -n acme-apps get pvc -o custom-columns='CLAIM:.metadata.name,VOLUME:.spec.volumeName'
   ```

   You should now see a different `pvc-<uid>` name for each claim.
   Ask your administrator to confirm that each name is a directory of its own with its own quota on the Qumulo cluster.

4. **Check that a replica keeps its data.** Write a file, delete the pod, and read the file after the pod returns.

   ```sh
   kubectl -n acme-apps exec acme-worker-0 -- sh -c 'echo hello > /data/test'
   kubectl -n acme-apps delete pod acme-worker-0
   kubectl -n acme-apps wait --for=condition=Ready pod/acme-worker-0 --timeout=120s
   kubectl -n acme-apps exec acme-worker-0 -- cat /data/test
   ```

   You should now see `hello`.
   verify: that the replacement pod mounts the same claim and sees the file on your Kubernetes cluster.

## What happens when you scale down or delete

- Deleting the StatefulSet does not delete its claims.
  verify: this on your Kubernetes version, including any `persistentVolumeClaimRetentionPolicy` on the StatefulSet.
- The directory of a claim that is still there stays on the Qumulo cluster.
- To free the space, delete the claim yourself.
- What the driver then does to the directory depends on the class's `reclaimPolicy`, as in the first section.

## Growing the volumes

- Each replica's claim is grown on its own.
- Growing one claim changes the quota of that claim's directory only.
- For the steps, see [Make a volume bigger](vo6-make-a-volume-bigger.md).

## Where to go next

- [Request a volume](vo1-request-a-volume.md)
- [Share one volume between many pods](vo2-share-one-volume-between-many-pods.md)
- [Make a volume bigger](vo6-make-a-volume-bigger.md)
