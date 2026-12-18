---
title: 'Share one volume between many pods'
description: Let several pods on several nodes read and write one claim, check that they see the same files, and know what the driver does and does not enforce about access modes, read-only mounts and file locks.
type: howto
areas: [provisioning, chart]
requires: ['vo1-request-a-volume.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 18/37 found; 3 link-only; 5 open; 11 unchecked
---

# Share one volume between many pods

This page is for an application team whose pods must read and write the same files, such as uploads, a shared cache or rendered images.
It claims one volume with the `ReadWriteMany` [access mode](../glossary.md#access-mode-kubernetes-csi), mounts it in two pods, and says what the driver enforces.
You need a claim made as in [Request a volume](vo1-request-a-volume.md).
For the terms, see the [glossary](../glossary.md).
The examples use the class `acme-shared`, the claim `acme-shared-data` and the namespace `acme-apps`.

## What to know first

- A claim is one directory on the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes), and every pod that uses the claim mounts that same directory.
- The driver needs no attach step for a pod on another node, because it sets `attachRequired` to `false` on its CSIDriver object.
- The driver accepts every access mode that is set, and it refuses a request with the mode unset.
- The driver does not enforce `ReadWriteOnce` or `ReadOnlyMany` itself.
- A `ReadOnlyMany` claim is published read-write unless the pod or the PV sets `readOnly`.
- Kubernetes enforces `ReadWriteOncePod` itself [[K2]](https://v1-35.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/ "Kubernetes: Persistent volumes").
- Every pod can write at any time, and the driver does not lock files for you.
- A new volume's directory has mode `0777` unless the class sets `mountPermissions`.
- The chart sets `fsGroupPolicy` to `None`, so Kubernetes never applies a pod's `fsGroup` to the volume.
- Over NFSv3 the driver mounts with `nolock`, so file locks hold only within one node.
- Over NFSv4.1 locks work in the protocol, so they hold across nodes.
- A class that sets no `protocol` adds no version option, and the kernel negotiates the version.
- The controller logs a warning when it provisions a multi-node volume on an NFSv3 class.

## Steps

1. **Check the class's protocol.** Ask your platform administrator whether the class sets `protocol: nfs4.1`.
   Pods that lock files across nodes need it; see [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md).
   You should now know whether file locks hold across nodes on your class.

2. **Write the claim.** Ask for `ReadWriteMany`.

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: acme-shared-data
     namespace: acme-apps
   spec:
     accessModes: [ReadWriteMany]
     storageClassName: acme-shared
     resources:
       requests:
         storage: 10Gi
   ```

   You should now see the claim `Bound` after you apply it.

3. **Point several pods at the claim.** Use `replicas` for a Deployment, and the same `claimName` in each pod.

   ```yaml
   apiVersion: apps/v1
   kind: Deployment
   metadata:
     name: acme-web
     namespace: acme-apps
   spec:
     replicas: 2
     selector:
       matchLabels: {app: acme-web}
     template:
       metadata:
         labels: {app: acme-web}
       spec:
         containers:
           - name: web
             image: nginx:1.27
             volumeMounts:
               - {name: data, mountPath: /usr/share/nginx/html}
         volumes:
           - name: data
             persistentVolumeClaim: {claimName: acme-shared-data}
   ```

   You should now see two pods running.

4. **Check that the pods see the same files.** Write from one pod and read from the other.

   ```sh
   A=$(kubectl -n acme-apps get pod -l app=acme-web -o jsonpath='{.items[0].metadata.name}')
   B=$(kubectl -n acme-apps get pod -l app=acme-web -o jsonpath='{.items[1].metadata.name}')
   kubectl -n acme-apps exec $A -- sh -c 'echo hello > /usr/share/nginx/html/test'
   kubectl -n acme-apps exec $B -- cat /usr/share/nginx/html/test
   ```

   You should now see `hello` printed by the second command.
   Add `-o wide` to `kubectl get pod` to see whether the two pods run on different nodes.

5. **Give each workload its own subdirectory, if they share a volume.** Set `subPath` on each mount [[K7]](https://v1-35.docs.kubernetes.io/docs/concepts/storage/volumes/ "Kubernetes: Volumes").
   A pod that runs as a non-root user may not be able to write a `subPath` that it does not own.
   verify: the owner and mode of a new `subPath` directory, and the user your pods run as, on a real cluster.

6. **Mount read-only where a pod must not write.** Set `readOnly: true` on the pod's claim reference, the `persistentVolumeClaim` volume source, which is the flag the driver receives.

   ```yaml
   volumes:
     - name: data
       persistentVolumeClaim:
         claimName: acme-shared-data
         readOnly: true
   ```

   You should now see that pod's mount carry the `ro` option.
   verify: that a write from that pod fails on a real cluster.

7. **Use `ReadWriteOncePod` when exactly one pod may write.** Replace the access mode in the claim.

   ```yaml
   spec:
     accessModes: [ReadWriteOncePod]
   ```

   A second pod that uses the claim stays `Pending`.
   verify: that the second pod stays `Pending`, including when it runs on another node.

## What the driver does not do

- It does not stop a second pod on another node from mounting a `ReadWriteOnce` claim.
- It does not coordinate writers, so two pods that write one file can overwrite each other.
- It does not make an NFSv3 lock visible to a pod on another node.
- It does not apply a pod's `fsGroup` to the volume.
- verify: that two pods on different nodes can both write a `ReadWriteOnce` claim on your cluster.

## If a pod cannot write or lock

- A pod that gets a permission error on the mounted path runs as a user the directory's mode does not allow; ask your administrator for the class's `mountPermissions`.
- A lock that two pods on different nodes both obtain means the claim is on an NFSv3 class; use a class with `protocol: nfs4.1`.
- A pod that stays in `ContainerCreating` may be on a node that has not registered the driver; see [Verify the install](../install/in8-verify-the-install.md).

## Where to go next

- [Request a volume](vo1-request-a-volume.md)
- [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md)
- [Restrict which machines can mount](../storage-classes/sc7-restrict-which-machines-can-mount.md)
