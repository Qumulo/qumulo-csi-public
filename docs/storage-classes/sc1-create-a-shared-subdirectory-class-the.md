---
title: 'Create a shared-subdirectory class (the default)'
description: Add a shared-subdirectory StorageClass to the Helm values, check the folder and export it relies on, upgrade the release, and confirm that the class provisions a volume.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 28/36 found; 5 link-only; 3 open
---

# Create a shared-subdirectory class (the default)

This page is for a platform administrator who offers storage to application teams through the Helm chart.
It adds one [StorageClass](../glossary.md#storageclass-kubernetes) with the default [shared subdirectory](../glossary.md#shared-subdirectory-driver) layout.
For the choice between the two layouts, see [Choose a volume layout](../evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md).
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the folder `/acme/k8s`, and the Secret `qumulo-api-token`.

## What to know first

- `shared-subdirectory` is the layout a class gets when it does not set `provisioningModel`.
- Each volume is a directory under the class's [`basePath`](../glossary.md#basepath-driver), and the driver sets a quota of the claim's size on it.
- The driver creates no NFS export for such a class.
- The base folder must already exist on the Qumulo cluster, and an [export](../glossary.md#export-qumulo) that an administrator created must cover it.
- For how to prepare them, see [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).
- The driver checks for the covering export when a claim is provisioned, before it creates anything.
- When no export covers the volume's path, provisioning fails with `FailedPrecondition`, and the message names the export to create.
- A folder that does not exist fails provisioning with a message that names the path and says to create it first.
- A StorageClass's parameters cannot be changed once the class exists.
- A different `basePath` or `server` therefore needs a new class.
- A class of this layout refuses `tenantID` and `allowedClients`, which only a dedicated-export class uses.

## Steps

1. **Prepare the Qumulo cluster.** Create the folder `/acme/k8s` and an NFS export that covers it, as described in [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).
   Create the token and its Secret as described in [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
   You should now have a folder, an export and a Secret named `qumulo-api-token`.

2. **Add the class to your values file.**

   ```yaml
   storageClasses:
     - name: acme-shared
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/k8s
   ```

   The chart refuses to render a class that names no server or no Secret.
   The driver keeps no fallback cluster and no fallback token, so each class names both.
   `server` is a bare host name or IPv4 address, with no `/` and no `:`.
   The chart passes `basePath` to the driver as `storeRealPath`.
   It passes `exportBasePath` as `storeExportPath`, and `exportBasePath` defaults to `basePath`.
   Set `exportBasePath` only when the NFS path of the export differs from the folder's path on the Qumulo cluster.
   You should now have a values file with one more class.

3. **Set the options that the class needs.** All are optional.

   ```yaml
   storageClasses:
     - name: acme-shared
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/k8s
       protocol: nfs4.1
       reclaimPolicy: Retain
       allowVolumeExpansion: true
       mountOptions: [hard, "timeo=600"]
   ```

   - `protocol` is `nfs3` or `nfs4.1`; when it is empty, the kernel negotiates the version.
   - `reclaimPolicy` is `Delete` unless you set it, and with `Retain` the volume stays on the Qumulo cluster after the claim goes.
   - `allowVolumeExpansion` is `true` unless you set it.
   - A class that sets no `mountOptions` gets the options hard and a 600 timeout, and for `nfs3` also the option that turns locking off.
   - A soft mount returns an I/O error to applications during a Qumulo rolling upgrade, so the chart does not choose it for you.
   - `mountPermissions` is the octal mode of a new volume directory, `0777` unless you set it, or `inherit` to keep the Qumulo cluster's default.
   - `isDefault: true` makes the class the Kubernetes cluster's default StorageClass.
   - For every parameter, see [StorageClass parameters](../reference/storageclass-parameters.md).

4. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.
   The chart renders the class with `volumeBindingMode: Immediate`, so a claim binds without a pod that uses it.
   An upgrade that changes the parameters of a class that exists fails.
   Removing a class from the values leaves it on the Kubernetes cluster, because Helm keeps it.

5. **Check the class.**

   ```sh
   kubectl get storageclass acme-shared
   ```

   You should now see the class listed with the provisioner `csi.qumulo.com`.

6. **Provision a test volume.** Follow [Create a first test volume](../install/in9-create-a-first-test-volume.md) with `acme-shared` in place of the class named there.
   verify: that a claim on the new class binds and that a pod can write to it.

## If a claim stays `Pending`

- Read the events of the claim.

  ```sh
  kubectl -n qumulo-csi describe pvc <claim>
  ```

- A message that no NFS export covers the volume's path means the export is missing, or `exportBasePath` does not match `basePath`.
- A message that an export maps the path to another directory means the class's two paths are out of step.
- A message that a managed path does not exist means `basePath` is missing on the Qumulo cluster.

## Where to go next

- [Allow volume expansion](sc8-allow-volume-expansion.md)
- [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
