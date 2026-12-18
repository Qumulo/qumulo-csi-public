---
title: 'Create a dedicated-export class'
description: Add a dedicated-export StorageClass to the Helm values with a client allowlist, optionally a network tenant, keep it clear of existing exports, upgrade the release, and confirm that a volume gets its own export.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 17/32 found; 5 link-only; 9 open; 1 unchecked
---

# Create a dedicated-export class

This page is for a platform administrator who needs access control for each volume, and offers it through the Helm chart.
It adds one [StorageClass](../glossary.md#storageclass-kubernetes) with the [dedicated export](../glossary.md#dedicated-export-driver) layout.
For the choice between the two layouts, see [Choose a volume layout](../evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md).
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the folder `/acme/dedicated`, the Secret `qumulo-api-token`, and the node network `10.0.0.0/24`.

## What to know first

- With `provisioningModel: dedicated-export`, the driver creates one NFS export for each volume.
- The driver removes a volume's export when it deletes the volume.
- Each volume costs one entry in the export table of the Qumulo cluster, so this layout has a ceiling that the shared layout does not.
- The class needs no export from you, but its `basePath` must already exist on the Qumulo cluster.
- The class's `basePath` must not sit under an existing export, because the driver cannot create an export beneath one.
- A shared-subdirectory class needs the opposite, a shared base folder, so keep the two layouts in separate folder trees.
- For the refusal and its workarounds, see [Known issues and boundaries](../known-issues.md#a-dedicated-export-is-refused-when-an-ancestor-export-exists).
- A class of this layout is the only one that accepts `tenantID` and `allowedClients`.
- Without `allowedClients`, an export admits any NFS client that can reach the Qumulo cluster, as root, with no authentication.
- The chart refuses to install or upgrade such a class unless it sets `allowAnyClient` to `true` or a Kerberos `securityFlavor`.
- A StorageClass's parameters cannot be changed once the class exists, so a different allowlist or tenant needs a new class.

## Steps

1. **Prepare the Qumulo cluster.** Create the folder `/acme/dedicated`, and check that no export at or above it covers it.
   Create the token and its Secret as described in [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
   The role needs the privileges to read and write NFS exports.
   For a class with `protocol: nfs4.1`, also turn on NFSv4 as described in [Turn on NFSv4 for dedicated exports](../prepare-qumulo/qp4-turn-on-nfsv4-for-dedicated-exports.md).
   You should now have a folder under no export, and a Secret named `qumulo-api-token`.

2. **Add the class to your values file.**

   ```yaml
   storageClasses:
     - name: acme-dedicated
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/dedicated
       provisioningModel: dedicated-export
       protocol: nfs4.1
       allowedClients: [10.0.0.0/24]
   ```

   `allowedClients` is a list of IP addresses and CIDR blocks, and host names are refused.
   List the addresses of your Kubernetes nodes.
   You should now have a values file with a class that restricts who may mount.

3. **Choose how the class handles access.** Pick one.
   - Set `allowedClients` to the node addresses, as in step 2.
   - Set `securityFlavor` to a Kerberos flavour, which needs `protocol: nfs4.1`; see [Prepare Kerberos on the Qumulo side](../prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md).
   - Set `allowAnyClient: true` only when the class is meant to be open.
   The chart prints a warning in its install notes for each class that sets no allowlist.

4. **Set a network tenant, only when the Qumulo cluster has more than one.**
   Add `tenantID` with the tenant's integer id or its name.
   The class's `server` must be one of that tenant's own addresses, and its `apiUrl` usually has to name the management address.
   Without `tenantID`, a Qumulo cluster with more than one tenant refuses the volume before anything is created.
   For the details, see [StorageClass parameters](../reference/storageclass-parameters.md).

5. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.
   The chart refuses `tenantID` and `allowedClients` on a class of any other layout.

6. **Provision a test volume.** Follow [Create a first test volume](../install/in9-create-a-first-test-volume.md) with `acme-dedicated` in place of the class named there.
   Then list the exports of the Qumulo cluster.
   You should now see an export for the new volume, with the allowlist you set.
   verify: that the export of the volume appears on the Qumulo cluster, with your allowed clients, and disappears when you delete the claim.

## If a claim stays `Pending`

- Read the events of the claim.

  ```sh
  kubectl -n qumulo-csi describe pvc <claim>
  ```

- A message that an existing export is an ancestor of the path means the folder sits under an export; give the class another `basePath`.
- A message that the class must set a tenant means the Qumulo cluster has more than one tenant.
- A message that the volume exists with different export restrictions means the class changed between two attempts; delete the volume and provision it again.
- An open class made outside the chart is refused at provisioning, unless the controller runs with `REQUIRE_ALLOWED_CLIENTS` set to `false`.

## Where to go next

- [Restrict which machines can mount](sc7-restrict-which-machines-can-mount.md)
- [Create a shared-subdirectory class](sc1-create-a-shared-subdirectory-class-the.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
- [Known issues and boundaries](../known-issues.md)
