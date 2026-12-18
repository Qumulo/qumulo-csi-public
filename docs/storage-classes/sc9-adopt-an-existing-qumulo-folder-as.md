---
title: 'Adopt an existing Qumulo folder as a volume'
description: Present a folder that already exists on the Qumulo cluster to Kubernetes as a static PersistentVolume, write its volume handle and mount attributes, decide how it is expanded and deleted, and confirm that a pod mounts it.
type: howto
areas: [provisioning, chart]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 28/47 found; 4 link-only; 8 open; 7 unchecked
---

# Adopt an existing Qumulo folder as a volume

This page is for a platform administrator who wants a workload to use a folder that already exists on the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes).
It writes a static [PV](../glossary.md#pv-kubernetes) and a [PVC](../glossary.md#pvc-kubernetes) that name the folder, so the driver never creates it.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the folder `/acme/legacy/reports`, its NFS path `/acme/legacy/reports`, and the Secret `qumulo-api-token`.

## What to know first

- The driver does not create or change the folder, its quota or its [export](../glossary.md#export-qumulo) for a static PV, because the create call is never made for it.
- The PV names the folder with a [volume handle](../glossary.md#volume-handle-driver) that you write by hand, in the form `<server>#<apiURL>#<realPath>`.
- `<server>` is the host the node mounts from.
- `<apiURL>` is the management address, and it is left empty when the REST address is `https://<server>:8000`.
- An empty `<apiURL>` is written as two `#` together, for example `qumulo.acme.example.com##/acme/legacy/reports`.
- `<realPath>` is the folder's absolute path on the Qumulo cluster, which can differ from the NFS export path.
- The node mounts from the `server` and `exportPath` keys of the PV's `volumeAttributes`, joined as `<server>:<exportPath>`.
- A PV without both keys fails to mount, and the error names the missing keys.
- `exportPath` must be the path a client mounts today, so it differs from the folder's real path when the export is not at the root of the file system.
- The handle's path is not limited to any class's `basePath`, so the driver mounts any folder that a PV names.
- Restrict who may create PersistentVolumes on the Kubernetes cluster, because a PV can name any folder that the API token reaches.
- The size on a static PV is a label that you write, and the folder's own Qumulo quota is what limits it.
- Expanding the volume needs a quota on the folder.
- The driver has no class to read secret references from for such a PV, so you name them on the PV itself.
- A static PV and its claim both set an empty `storageClassName`, so that Kubernetes does not try to provision storage.

## Steps

1. **Prepare the folder on the Qumulo cluster.** Check that an export covers the folder, and note the folder's real path and the NFS path a client mounts.
   Note the folder's quota, if it has one.
   You should now have the real path, the NFS path and the size of the quota.

2. **Keep the folder when the claim goes.** Use `persistentVolumeReclaimPolicy: Retain` for data that Kubernetes did not create.
   With `Retain`, deleting the claim leaves the PV and the folder alone.
   The driver deletes a folder only for a released PV that owns it; see [Let Kubernetes delete an adopted folder](#let-kubernetes-delete-an-adopted-folder).

3. **Write the PV and the claim.**

   ```yaml
   apiVersion: v1
   kind: PersistentVolume
   metadata:
     name: acme-legacy-reports
   spec:
     capacity:
       storage: 500Gi
     accessModes: [ReadWriteMany]
     persistentVolumeReclaimPolicy: Retain
     storageClassName: ""
     csi:
       driver: csi.qumulo.com
       volumeHandle: "qumulo.acme.example.com##/acme/legacy/reports"
       volumeAttributes:
         server: qumulo.acme.example.com
         exportPath: /acme/legacy/reports
       controllerExpandSecretRef:
         name: qumulo-api-token
         namespace: qumulo-csi
   ---
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: acme-legacy-reports
     namespace: acme-apps
   spec:
     accessModes: [ReadWriteMany]
     storageClassName: ""
     volumeName: acme-legacy-reports
     resources:
       requests:
         storage: 500Gi
   ```

   Set the capacity to the folder's quota.
   To pin the NFS version, add `protocol` to `volumeAttributes`; see [Choose the NFS version and mount options](sc6-choose-the-nfs-version-and-mount.md).
   You should now have a PV and a claim that name the folder.

4. **Let the driver read the Secret, if needed.** Add the Secret to the chart value `rbac.extraSecrets` when no class names it.
   Without that, the controller is not allowed to read it.
   verify: the error a controller logs when it may not read a Secret that a static PV names.

5. **Apply the objects and check the claim.**

   ```sh
   kubectl apply -f acme-legacy-reports.yaml
   kubectl -n acme-apps get pvc acme-legacy-reports
   ```

   You should now see the claim `Bound`.

6. **Mount it from a pod.** Start a pod that uses the claim and list the folder.
   You should now see the existing files, and a pod can write to them.
   verify: that the data is visible and writable from a pod on a real Kubernetes cluster.

## Expand an adopted volume

- Expansion works only when the PV names a Secret for it, as in step 3.
- A PV with no such Secret fails every controller call with an error that no credential was given for the Qumulo cluster.
- The driver reads the quota of the folder to grow it, so a folder with no quota cannot be expanded.
- For the steps to grow a volume, see [Allow volume expansion](sc8-allow-volume-expansion.md).

## Let Kubernetes delete an adopted folder

- The driver deletes a folder only for a released PV that owns it.
- A PV owns the folder when the PV's name is the folder's last path element.
- A PV also owns it when its `csi.qumulo.com/mirrored-from` annotation is that name.
- A PV also owns it when it carries the annotation `csi.qumulo.com/delete-directory` with the folder's real path.
- The annotation's value is the path in the handle, not the NFS export path.
- A value with a `.` or `..` element is not accepted.
- Any other PV with reclaim policy `Delete` is refused with `FailedPrecondition`, and nothing is deleted.
- The delete is also refused while another PV that is still in use names the same folder or a folder below it.
- A PV with reclaim policy `Retain` is never deleted through.
- To let Kubernetes delete the folder and everything in it, add the annotation, and set the reclaim policy to `Delete`.

  ```yaml
  metadata:
    annotations:
      csi.qumulo.com/delete-directory: "/acme/legacy/reports"
  ```

- The delete call needs a deletion Secret on the PV; the annotations that name it are `csi.storage.k8s.io/provisioner-deletion-secret-name` and `csi.storage.k8s.io/provisioner-deletion-secret-namespace`.
- The driver also refuses to delete a folder when it has an export that does not carry the driver's own description, so an adopted folder with its own export is kept.
- To remove the data from a retained PV, delete it on the Qumulo cluster yourself.

## If the volume does not mount or grow

- A mount error that the volume context is missing required keys means `volumeAttributes` lacks `server` or `exportPath`.
- An error that no credential was given for the Qumulo cluster means the PV names no Secret for that call, or the Secret has neither a `token` key nor a key named for the host that the call dials.
- A released PV that stays `Released` after a `FailedPrecondition` was refused for a reason its message names, such as not owning the folder; see the list above.

## Where to go next

- [Create a first test volume](../install/in9-create-a-first-test-volume.md)
- [Allow volume expansion](sc8-allow-volume-expansion.md)
- [Known issues and boundaries](../known-issues.md)
