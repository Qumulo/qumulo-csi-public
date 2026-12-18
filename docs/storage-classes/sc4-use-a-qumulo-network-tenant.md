---
title: 'Use a Qumulo network tenant'
description: Put a dedicated-export class's exports in a Qumulo network tenant, with the tenant's own address as server and the management address as apiUrl, and confirm that a volume mounts.
type: howto
areas: [chart, provisioning]
requires: ['sc2-create-a-dedicated-export-class.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 14/33 found; 4 link-only; 8 open; 7 unchecked
---

# Use a Qumulo network tenant

This page is for a platform administrator whose [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) has more than one network tenant.
It sets `tenantID` on a [dedicated-export](../glossary.md#dedicated-export-driver) class, so that the exports of its volumes belong to one tenant.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the tenant `tenant-acme` with the NFS address `10.20.4.60`, and the management address `qumulo-mgmt.acme.example.com`.

## What to know first

- A network tenant is a network namespace on the Qumulo cluster, so an export in a tenant is reachable only on that tenant's networks.
- Only a class with `provisioningModel: dedicated-export` accepts `tenantID`.
- The chart refuses `tenantID` on a shared-subdirectory class, and so does the driver.
- `tenantID` is the tenant's integer id or its name.
- The driver resolves a tenant name from the Qumulo cluster's list of tenants, which it keeps for five minutes.
- A tenant with NFS disabled is refused, because its export would serve nothing.
- An id of `0` or below is refused by the chart.
- On a Qumulo cluster with more than one tenant, a dedicated-export class without `tenantID` is refused before anything is created.
  The error is `FailedPrecondition`, and it lists the tenants to choose from.
- The class's `server` must be one of the tenant's own addresses.
- A tenant's NFS address does not serve the REST API, so the class usually also needs its own `apiUrl` with the management address.
- Without that `apiUrl`, the driver sends its REST calls to `https://<server>:8000`, the tenant's NFS address, which does not serve them.
- A StorageClass's parameters cannot be changed once the class exists, so a different tenant needs a new class.
- Existing volumes keep the tenant they were created with.

## Steps

1. **Prepare the Qumulo cluster.** Check that the tenant has NFS enabled and note its floating NFS address and the management address.
   Create the base folder as for [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md).
   The token needs the privilege to read the network configuration for the address check.
   It needs the privilege to read tenants only to resolve a `tenantID` given as a name.
   With an id, the driver uses the id as written when it cannot list tenants, and then skips the NFS check.
   See [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
   For more on separate storage and management addresses, see [Separate storage and management addresses](../prepare-qumulo/qp5-separate-storage-and-management-addresses-set.md).
   You should now know the tenant's id or name, its NFS address and the management address.

2. **Add `tenantID` to the class.**

   ```yaml
   storageClasses:
     - name: acme-tenant
       server: 10.20.4.60
       apiUrl: https://qumulo-mgmt.acme.example.com:8000
       secretName: qumulo-api-token
       basePath: /acme/tenant
       provisioningModel: dedicated-export
       tenantID: tenant-acme
       allowedClients: [10.0.0.0/24]
   ```

   `server` is the tenant's NFS address, and `apiUrl` is the management address.
   `allowedClients` is as for any dedicated-export class; see [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md).
   You should now have a values file with a class that names a tenant.

3. **Know what the driver checks before it creates anything.** The driver reads the network configuration of the Qumulo cluster.
   It refuses the volume with `FailedPrecondition` when `server` is a floating address of a different tenant.
   The error names the addresses that would have worked.
   The driver provisions with a warning in its log when the network configuration cannot be read.
   It also provisions with a warning when the tenant uses an address scheme the driver does not decode.
   It also provisions with a warning when `server` is on no tenant's floating range.
   The driver does not check a `server` that is a DNS name.
   verify: that a class whose `server` is a DNS name resolving to another tenant's address provisions and then fails to mount.

4. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.

5. **Provision a test volume.** Follow [Create a first test volume](../install/in9-create-a-first-test-volume.md) with `acme-tenant` in place of the class named there.
   Then read the volume on the Kubernetes cluster.

   ```sh
   kubectl get pv <volume> -o yaml
   ```

   You should now see `tenantID: tenant-acme` and your `allowedClients` under `volumeAttributes`, and a pod using the claim should mount the volume.
   verify: that the export of the volume appears in the tenant on the Qumulo cluster.

## If a claim stays `Pending` or a pod cannot mount

- Read the events of the claim.

  ```sh
  kubectl -n qumulo-csi describe pvc <claim>
  ```

- A message that the cluster has no such tenant means the name or id matches no tenant; the class needs a new `tenantID`.
- A message that the tenant has NFS disabled means NFS must be enabled on the tenant first.
- A message that the cluster has more than one tenant means the class sets no `tenantID`.
- A `FailedPrecondition` on `server` means the address belongs to another tenant; use one of the addresses in the message.
- `mount.nfs: access denied by server` means the node's address is outside `allowedClients`.
- A Kubernetes `NetworkPolicy` does not restrict who mounts a volume, because the node's kernel mounts the export and not the pod.
  Use `allowedClients` for that.

## Where to go next

- [Restrict which machines can mount](sc7-restrict-which-machines-can-mount.md)
- [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
- [Known issues and boundaries](../known-issues.md)
