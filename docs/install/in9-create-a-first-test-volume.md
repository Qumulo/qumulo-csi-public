---
title: 'Create a first test volume'
description: Claim a volume from the chart's StorageClass, mount it in a pod, write and read a file, and watch the volume and its quota appear on the Qumulo cluster and disappear again.
type: howto
areas: [chart, provisioning]
requires: ['in2-install-with-helm.md', 'in8-verify-the-install.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 15/27 found; 3 link-only; 9 open
---

# Create a first test volume

This page is for a platform administrator who installed the driver with one [StorageClass](../glossary.md#storageclass-kubernetes) and wants to prove the whole path by hand.
The claim in this page is what [Install with Helm](in2-install-with-helm.md) runs as its volume test, done step by step so you can look at each part.
For the terms, see the [glossary](../glossary.md).
The examples use the StorageClass `qumulo-nfs`, the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the folder `/acme/k8s`, and the namespace `qumulo-csi`.

## What to know first

- The chart sets `volumeBindingMode: Immediate` on every StorageClass, so a claim binds without a pod that uses it.
- With the default layout, a new volume is a directory under the class's `basePath` with a quota of the claim's size.
- The StorageClass keeps the token's Secret by name, so the Secret must exist before the claim.
- A StorageClass has `reclaimPolicy: Delete` unless the class sets `reclaimPolicy`.
- Deleting the claim then deletes the volume's quota and directory tree on the Qumulo cluster.
- A volume created with a StorageClass that sets `reclaimPolicy: Retain` stays on the Qumulo cluster after you delete the claim.

## Steps

1. **Check that the class exists.**

   ```sh
   kubectl get storageclass qumulo-nfs
   ```

   The provisioner is the chart's `driverName`, which is `csi.qumulo.com` by default.
   You should now see the class listed, with `Delete` as its reclaim policy unless you set another.

2. **Write the claim and the pod.** Save this as `qumulo-test.yaml`.

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: qumulo-test
     namespace: qumulo-csi
   spec:
     accessModes: [ReadWriteMany]
     storageClassName: qumulo-nfs
     resources:
       requests:
         storage: 1Gi
   ---
   apiVersion: v1
   kind: Pod
   metadata:
     name: qumulo-test
     namespace: qumulo-csi
   spec:
     containers:
       - name: app
         image: registry.access.redhat.com/ubi9/ubi-micro:9.9
         command: ["sh", "-c", "sleep 3600"]
         volumeMounts:
           - name: data
             mountPath: /data
     volumes:
       - name: data
         persistentVolumeClaim:
           claimName: qumulo-test
   ```

   The chart's own volume test uses `ReadWriteMany`, a `1Gi` claim and a `ubi9/ubi-micro` image.
   Use an image that your Kubernetes cluster can pull.
   You should now have a file `qumulo-test.yaml`.

3. **Create the claim.**

   ```sh
   kubectl apply -f qumulo-test.yaml
   kubectl -n qumulo-csi get pvc qumulo-test
   ```

   You should now see the claim `Bound`.
   verify: that the claim binds within a minute on your cluster.

4. **Wait for the pod.**

   ```sh
   kubectl -n qumulo-csi wait --for=condition=Ready pod/qumulo-test --timeout=120s
   ```

   The pod waits in `ContainerCreating` until the node plugin on its node has registered the driver.
   You should now see the pod `Ready`.

5. **Write and read a file.** A write is the check that fails on a permissions problem, so do not stop at the mount.

   ```sh
   kubectl -n qumulo-csi exec qumulo-test -- sh -c 'echo hello > /data/test && cat /data/test'
   ```

   The class's `mountPermissions` is `0777` by default, so a pod can write to its own volume.
   You should now see `hello`.
   verify: that a pod that runs as a non-root user can write on your Qumulo cluster.

6. **Find the volume on the Qumulo cluster.** The claim's volume name is the name of the directory under `basePath`.

   ```sh
   kubectl -n qumulo-csi get pvc qumulo-test -o jsonpath='{.spec.volumeName}'
   ```

   You should now see the directory of that name under `/acme/k8s`, holding the file `test`, with a quota of 1 GiB.
   verify: the directory, the file and the quota on the Qumulo cluster, in its web interface or with `qq`.

7. **Delete the pod and the claim.**

   ```sh
   kubectl -n qumulo-csi delete pod/qumulo-test pvc/qumulo-test
   ```

   With `reclaimPolicy: Delete`, the driver removes the quota and the directory tree.
   You should now see the directory gone from the Qumulo cluster.
   verify: that the directory is gone on the Qumulo cluster, a short time after the claim.

## If the claim stays `Pending`

- The driver reports a Qumulo cluster that is unreachable as `ProvisioningFailed` events on the claim.
- A token that fails is reported the same way.

  ```sh
  kubectl -n qumulo-csi describe pvc qumulo-test
  ```

- A `basePath` that does not exist on the Qumulo cluster fails the provision with a message that names the path and says to create it first.
- For a certificate or proxy error, see [Install behind a proxy, or with a private CA](in7-install-behind-a-proxy-or-with.md).

## Where to go next

- [Verify the install](in8-verify-the-install.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
