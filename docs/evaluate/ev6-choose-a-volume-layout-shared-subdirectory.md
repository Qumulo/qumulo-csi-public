---
title: Choose a volume layout (shared subdirectory, dedicated export, per-AD folders)
description: Pick shared subdirectory or dedicated export for each StorageClass, and decide whether to add a per-AD-domain folder, before the first volume is provisioned.
type: howto
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 4/9 found; 5 open
---

# Choose a volume layout (shared subdirectory, dedicated export, per-AD folders)

Each [StorageClass](../glossary.md#storageclass-kubernetes) picks one of two layouts through its `provisioningModel` parameter, and may add a folder per Active
Directory domain. Decide before the first volume is provisioned: StorageClass parameters cannot be changed later, so a
different layout needs a new class. This page is for the architect or platform administrator who writes the
classes. The examples use `qumulo.acme.example.com`.

## Steps

1. **Decide whether volumes need their own access control.** The default is `shared-subdirectory`, the [shared subdirectory](../glossary.md#shared-subdirectory-driver) layout. In that layout
   each volume is a directory under one NFS export that an administrator created once, and the driver touches no
   export. With `dedicated-export`, the [dedicated export](../glossary.md#dedicated-export-driver) layout, the driver gives each volume its own NFS export. Choose dedicated only if
   you need a per-volume client list, a network tenant or Kerberos (step 3).

2. **For shared subdirectory, share the parent folder on the Qumulo cluster first.** The driver verifies an [export](../glossary.md#export-qumulo); it does
   not create one. If no export covers a new volume's path, provisioning fails with `FailedPrecondition` and the
   message tells you to create the export or to set `provisioningModel: dedicated-export`. Set `basePath` to the
   shared folder, and `exportBasePath` to its NFS path if that differs.

   ```yaml
   storageClasses:
     - name: acme-shared
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /k8s/volumes        # already exists and is shared over NFS
   ```

3. **For dedicated export, add the access control the class needs.** `tenantID` and `allowedClients` are refused on a
   shared-subdirectory class, so they need `provisioningModel: dedicated-export`. The chart refuses them at install
   on any other class. A Kerberos `securityFlavor` is refused on a shared class and on an `nfs3` class.
   A dedicated class with no `allowedClients`, no `allowAnyClient` and no `krb5` flavour is refused when a volume is
   created. The chart refuses it at install while `requireAllowedClients` is on.

   ```yaml
   storageClasses:
     - name: acme-dedicated
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /k8s/dedicated      # must not sit under an existing export
       provisioningModel: dedicated-export
       allowedClients: [10.0.0.0/24]
   ```

4. **Keep the two layouts in separate folder trees.** A dedicated export cannot be created beneath an existing
   export, because NFSv4 does not permit it. So give the dedicated class a `basePath` that no shared export
   covers. verify: whether your Qumulo cluster also refuses a shared export placed above a dedicated class's folder.

5. **Plan for the size of the export table.** Each dedicated volume costs one entry in the Qumulo cluster's export table.
   verify: how many exports your Qumulo cluster supports, and whether that bounds the number of dedicated volumes you plan.

6. **Decide whether to add `adDomain`.** [`adDomain`](../glossary.md#addomain-driver) nests a class's volumes one level deeper, under a folder named for
   the domain, on both the filesystem path and the NFS path. It is layout only: it grants and restricts nothing.
   Use one class per domain. The value must be a fully-qualified name with at least two dot-separated labels.
   The driver creates the domain folder if it is missing. It gives that folder no quota. Use
   `allowedClients` or Kerberos for access control, not `adDomain`.

   ```yaml
   storageClasses:
     - name: acme-corp
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /k8s/volumes
       adDomain: corp.acme.example.com
   ```

7. **Decide how you will replicate.** A shared-subdirectory volume cannot have its own per-PVC replication: the driver
   refuses it, because one claim would act on every volume in the class. A shared class is replicated as a group
   by setting `replicationScope: group` on the [VolumeReplicationClass](../glossary.md#volumereplicationclass-csi-addons-driver). A dedicated-export volume has an export of
   its own, so the refusal does not apply to it. verify: the failover behaviour of a group on your Qumulo cluster pair.

8. **Check what each class carries.**

   ```sh
   kubectl get storageclass <class> -o jsonpath='{.parameters}'
   ```
