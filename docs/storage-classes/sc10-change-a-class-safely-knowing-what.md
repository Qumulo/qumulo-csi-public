---
title: 'Change a class safely, knowing what happens to existing volumes'
description: Replace a StorageClass whose parameters must change by adding a new class under a new name, see what the chart refuses, what existing volumes keep, and how to retire the old class once nothing uses it.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 19/36 found; 3 link-only; 9 open; 5 unchecked
---

# Change a class safely, knowing what happens to existing volumes

This page is for a platform administrator who needs a different `server`, `allowedClients`, `tenantID` or another parameter on a class that already has volumes.
It adds a new [StorageClass](../glossary.md#storageclass-kubernetes) with the new values, leaves the old class in place, and retires the old class when nothing uses it.
For the terms, see the [glossary](../glossary.md).
For every parameter, see [StorageClass parameters](../reference/storageclass-parameters.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the class `acme-dedicated` and the new class `acme-dedicated-v2`.

## What to know first

- A StorageClass's parameters cannot be changed once the class exists.
- The chart compares the rendered class with the one on the Kubernetes cluster before anything is applied.
- The chart fails the upgrade when `provisioner`, `reclaimPolicy`, `volumeBindingMode` or `parameters` would change.
- The failure names the class, the field and both values.
- The chart's guard does not cover `allowVolumeExpansion`, so a Helm upgrade can change that field in place; see [Allow volume expansion](sc8-allow-volume-expansion.md).
- A change of `driverName` is refused the same way, because every existing PV names the old driver.
- Existing volumes keep what they were created with.
- Each volume's [handle](../glossary.md#volume-handle-driver) carries `server`, `apiUrl` and the real path as they were when the volume was created.
- The PV also records `protocol`, `adDomain`, `tenantID` and `allowedClients` in its [volume context](../glossary.md#volume-context-kubernetes-driver), each only when set.
- It records `securityFlavor` only for a Kerberos flavour.
- The node mounts from the volume context, so a volume keeps mounting as it was provisioned.
- The driver applies `snapshotSchedule` and `mountPermissions` when it creates a volume, so a new class does not change them on an existing volume.
- The driver does not rewrite an existing volume's export, so a new `allowedClients` list reaches only the volumes created under the new class.
- A request to create a volume that already exists with different export restrictions is refused with `AlreadyExists`.
- The refusal appears when a retry of the same claim meets a class that changed in between.
- The chart's open-class refusal governs only new volumes, and volumes already provisioned keep their exports and still expand, delete, snapshot and report capacity.
- A class removed from the values file is kept on the Kubernetes cluster, and the chart refuses an upgrade that renders no class it manages unless `allowClassRemoval` is true.

## Steps

1. **List what the old class provisioned.** Note which claims use it, and which of them must move.

   ```sh
   kubectl get pv -o custom-columns=NAME:.metadata.name,CLASS:.spec.storageClassName,CLAIM:.spec.claimRef.name
   ```

   You should now know which volumes carry the old class.

2. **Add the new class under a new name.** Keep the old class in the values file.

   ```yaml
   storageClasses:
     - name: acme-dedicated
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/dedicated
       provisioningModel: dedicated-export
       allowedClients: [10.0.0.0/24]
     - name: acme-dedicated-v2
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/dedicated
       provisioningModel: dedicated-export
       allowedClients: [10.0.0.0/24, 10.0.1.0/24]
   ```

   Both classes may use the same `basePath`.
   You should now have a values file with both classes.

3. **Check the new class against the rules for its layout.** See [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md) and [Restrict which machines can mount](sc7-restrict-which-machines-can-mount.md) for the refusals a class of that layout meets.

4. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.
   A failure that says a field cannot change on an existing object means the old class was edited; restore its old values.

5. **Point new claims at the new class.** Give new claims `storageClassName: acme-dedicated-v2`.
   Then provision a test volume as in [Create a first test volume](../install/in9-create-a-first-test-volume.md).
   You should now see a volume whose PV records the new values.
   To move the data of existing volumes, see [Move workloads to a new class](sc11-move-workloads-to-a-new-class.md).

   ```sh
   kubectl get pv <volume> -o yaml
   ```

6. **Move the data of an existing volume, if it must follow the new class.** Create a claim on the new class and copy the data across, then retire the old claim.
   The driver has no operation that changes the class of an existing volume.
   verify: how an existing volume's data is moved to a volume of the new class on a real cluster.

7. **Retire the old class when no PV uses it.** Remove it from the values file and set `allowClassRemoval` to true for that upgrade, then delete the class with kubectl.

   ```sh
   kubectl delete storageclass acme-dedicated
   ```

   The existing PVs are kept.
   verify: that volumes created under a deleted class still mount, expand and delete.

## If an upgrade fails or a claim stays `Pending`

- A message that a field cannot change on an existing object means the render changes a parameter of an existing class; keep the old value or give the class a new name.
- A message that the upgrade renders no class that the release manages usually means a class is missing from the values you passed; run the upgrade again with your full values file.
- A message that the volume already exists with different export restrictions means the class changed between two attempts; delete the volume and provision it again, or change the class back.
- A message that a dedicated-export class would give every volume an open export means the new class sets no allowlist, no Kerberos flavour and no `allowAnyClient`.

## Where to go next

- [StorageClass parameters](../reference/storageclass-parameters.md)
- [Restrict which machines can mount](sc7-restrict-which-machines-can-mount.md)
- [Known issues and boundaries](../known-issues.md)
