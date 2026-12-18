---
title: 'Choose the NFS version and mount options'
description: Set protocol and mountOptions on a StorageClass to choose the NFS version, locking and behaviour during a Qumulo outage, upgrade the release, and confirm the options on the node.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 26/49 found; 5 link-only; 6 open; 12 unchecked
---

# Choose the NFS version and mount options

This page is for a platform administrator who offers [StorageClasses](../glossary.md#storageclass-kubernetes) and wants to decide how the nodes mount the volumes.
It sets two things on a class: `protocol`, which picks the NFS version, and `mountOptions`, which the node passes to the mount.
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the folder `/acme/shared`, and the Secret `qumulo-api-token`.

## What to know first

- `protocol` is `nfs3` or `nfs4.1`.
- With no `protocol`, the driver adds no version option, and the kernel negotiates the version.
- `protocol` is stored on the volume, so a volume keeps mounting with the version it was provisioned with.
- Set the version with `protocol` or with an `nfsvers=` mount option, never with both.
- The chart refuses a class that sets `protocol` and also pins a version in `mountOptions` with `vers=` or `nfsvers=`.
- The node refuses a version shorthand in `mountOptions` (`v3`, `v4`, `v4.1`, `v4.2`) that contradicts `protocol`.
- A shorthand that matches `protocol` is accepted.
- A class that sets no `mountOptions` gets `hard` and `timeo=600`.
- An `nfs3` class that sets no `mountOptions` also gets `nolock`.
- Your own `mountOptions` replace that default; they do not add to it.
- `nolock` is added at mount time to any NFSv3 mount that does not already choose a locking option, because the node image runs no `rpc.statd`.
- With `nolock`, locks are node-local, so two pods on different nodes cannot safely share a file lock over NFSv3.
- NFSv4.1 locks in the protocol, so a multi-node class that shares file locks needs `protocol: nfs4.1`.
- The chart refuses an `nfs3` class whose `mountOptions` ask for `lock`.
- A StorageClass's parameters and mount options cannot be changed in place, so a change needs a new class.
- For the other parameters, see [StorageClass parameters](../reference/storageclass-parameters.md).

## Steps

1. **Choose the NFS version.**
   - Pick `nfs4.1` when workloads share file locks across nodes, or when the class uses Kerberos.
   - Pick `nfs3` when your Qumulo cluster has NFSv4 turned off.
   - Leave `protocol` out when the kernel's negotiation is acceptable.

   For `nfs4.1`, the Qumulo cluster must have NFSv4 on; see [Turn on NFSv4 for dedicated exports](../prepare-qumulo/qp4-turn-on-nfsv4-for-dedicated-exports.md).
   The driver checks this before provisioning a class with `protocol: nfs4.1`.
   If the Qumulo cluster reports NFSv4 as off, the claim fails with `InvalidArgument`.
   A class with a Kerberos `securityFlavor` cannot use `protocol: nfs3`; see [Prepare Kerberos on the Qumulo side](../prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md).
   You should now know which version each class uses.

2. **Choose how a mount behaves during a Qumulo outage.**
   - With `hard`, in-flight I/O pauses and resumes once the Qumulo cluster answers again.
   - With `hard`, a write can block for as long as the Qumulo cluster is unreachable.
   - With `soft`, the same outage returns `EIO` to the application after the retries.
   - Choose `soft` only for a workload that handles I/O errors and retries itself.

   You should now know whether the class keeps the default `hard` and `timeo=600`.

3. **Add the class to your values file.** This example keeps the default behaviour and makes it explicit.

   ```yaml
   storageClasses:
     - name: acme-nfs41
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/shared
       protocol: nfs4.1
       mountOptions: [hard, "timeo=600"]
     - name: acme-nfs3
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/shared
       protocol: nfs3
       mountOptions: [hard, "timeo=600", nolock]
   ```

   Write the full list you want, because an explicit list replaces the default.
   You should now have a values file with the options for each class.

4. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.

5. **Provision a test volume and read its mount.** Follow [Create a first test volume](../install/in9-create-a-first-test-volume.md) with the new class.
   Then read the mount options on the node that runs the pod.

   ```sh
   grep <volume> /proc/mounts
   ```

   You should now see the NFS version and the options you chose, and `nolock` on an NFSv3 mount.
   verify: that the mount line on the node shows the version and the options of the class.

## Other options worth knowing

- A class with `ro` in `mountOptions` is mounted read-only on the node.
- After each read-only mount, the node checks that the NFS superblock is read-only too, and refuses the publish with `FailedPrecondition` if it is not.
- For a volume that must not be written, also set `readOnly: true` on the pod's `persistentVolumeClaim` volume source.
- A `readOnly` on the `volumeMount` alone is not passed to the driver.
- For the steps, see [Mount a volume read-only](../volumes/vo4-mount-a-volume-read-only.md).
- The driver adds no `nconnect` option itself.
- With `nconnect`, only the first mount to an array address sets the number of connections, and a later mount to the same address ignores its own value.
- To spread load over several connections, give classes different floating addresses of the Qumulo cluster.

## If a claim or a pod fails

- Read the events of the claim, and of the pod.

  ```sh
  kubectl -n qumulo-csi describe pvc <claim>
  ```

- A message that the volume requests a `protocol` but its mount options set a different version means the version is set in two places; set it in one.
- A message that NFSv4 is not enabled on the Qumulo cluster means the class asks for `nfs4.1` while the Qumulo cluster has NFSv4 off.
- A pod stuck mounting an NFSv3 volume after the class asked for `lock` means the class needs `nolock` or `nfs4.1`.

## Where to go next

- [Create a shared-subdirectory class](sc1-create-a-shared-subdirectory-class-the.md)
- [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
