---
title: 'Run as non-root and get file permissions right'
description: Run a pod as a non-root user on a volume it can write, understand why the driver sets mode 0777 and ignores fsGroup, and fix a permission error on a subPath with an init container.
type: howto
areas: [provisioning, chart]
requires: ['vo1-request-a-volume.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 16/27 found; 3 link-only; 4 open; 4 unchecked
---

# Run as non-root and get file permissions right

This page is for an application team whose pod runs as a user other than root and gets a permission error on its volume.
It says what decides whether that pod can write, and how to give one workload a directory of its own.
You need a claim made as in [Request a volume](vo1-request-a-volume.md).
For the terms, see the [glossary](../glossary.md).
The examples use the class `acme-shared`, the claim `acme-home-dirs` and the namespace `acme-apps`.

## What to know first

- The driver creates each volume's directory with the owner and group set to NFS user 0 and group 0.
- The driver sets the directory's mode to `0777` unless the class sets `mountPermissions`.
- A class can set `mountPermissions` to a 3- or 4-digit octal mode, or to `inherit` to keep the mode the Qumulo cluster gave the directory.
- The driver sets no mode when `mountPermissions` is `inherit`.
- An export the driver creates maps no identity, so a non-root pod is neither the owner nor in the owning group.
- The mode of the directory is therefore the only thing that decides whether that pod can write.
- The chart sets `fsGroupPolicy` to `None`, so Kubernetes never applies a pod's `fsGroup` to the volume.
- Kubernetes creates a `subPath` directory as root with mode `0755` [[K7]](https://v1-35.docs.kubernetes.io/docs/concepts/storage/volumes/ "Kubernetes: Volumes").
- On a volume with mode `0777`, a non-root pod can create its own `subPath` directory and write in it.
- On a volume with a stricter mode, the same pod gets a permission error on its own `subPath` after the pod has started.
- The class's `mountPermissions` is a platform administrator's choice, and you cannot set it from a claim.

## Steps

1. **Ask what mode the class sets.** Ask your platform administrator for the class's `mountPermissions`, or read the class.

   ```sh
   kubectl get storageclass acme-shared -o jsonpath='{.parameters.mountPermissions}'
   ```

   The answer is empty when the class sets none, and the default `0777` then applies.

2. **Run the pod as a non-root user.** Set the user in the pod's `securityContext`.

   ```yaml
   spec:
     securityContext: {runAsUser: 1001, runAsGroup: 1001}
     containers:
       - name: app
         image: busybox:1.36
         command: ["sh", "-c", "touch /data/test && sleep 3600"]
         volumeMounts:
           - {name: data, mountPath: /data}
     volumes:
       - name: data
         persistentVolumeClaim: {claimName: acme-home-dirs}
   ```

   You should now see the pod `Running` when the mode lets user 1001 write.
   verify: that a non-root write succeeds on a class with the default mode on your Qumulo cluster.

3. **Give each workload its own directory, if they share the volume.** Set `subPath` on the mount, and add an init container that hands the directory to the user.

   ```yaml
   spec:
     containers:
       - name: app
         image: busybox:1.36
         securityContext: {runAsUser: 1001, runAsGroup: 1001}
         volumeMounts:
           - {name: data, mountPath: /data, subPath: user-1001}
     initContainers:
       - name: fix-ownership
         image: busybox:1.36
         securityContext: {runAsUser: 0}
         command: ["sh", "-c", "chown 1001:1001 /data && chmod 0700 /data"]
         volumeMounts:
           - {name: data, mountPath: /data, subPath: user-1001}
     volumes:
       - name: data
         persistentVolumeClaim: {claimName: acme-home-dirs}
   ```

   Both containers mount the same `subPath`, so the init container changes the directory of the workload and not the root of the shared volume.
   You should now see the application container write to `/data` as user 1001.
   verify: that the `chown` succeeds as root on your export, and that no root squash applies.

4. **Check the owner and mode from inside the pod.**

   ```sh
   kubectl -n acme-apps exec <pod> -- ls -ln /data
   ```

   You should now see the owner and mode you set.

## If the pod gets a permission error

- A permission error on the mounted path means the pod's user is not allowed by the mode of the directory; ask your administrator for a class with a more open `mountPermissions`.
- A permission error on a `subPath` of a volume with a stricter mode is the case in step 3.
- A pod that sets `fsGroup` and still cannot write is not helped by it, because the chart sets `fsGroupPolicy` to `None`.
- Setting `fsGroupPolicy` to `File` is a chart-wide choice that your platform administrator makes; see [Chart values](../reference/chart-values.md).
  verify: what applying `fsGroup` costs on a large volume and a shared one, before you ask for it.

## Where to go next

- [Request a volume](vo1-request-a-volume.md)
- [Share one volume between many pods](vo2-share-one-volume-between-many-pods.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
