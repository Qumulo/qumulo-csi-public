---
title: 'Separate storage and management addresses; set up network tenants'
description: Set up a Qumulo network tenant with NFS enabled, find its storage address and the management address, and write a dedicated-export class that names both with tenantID, server and apiUrl.
type: howto
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 19/35 found; 3 link-only; 13 open
---

# Separate storage and management addresses; set up network tenants

This page is for the Qumulo storage administrator who sets up a network tenant for a [dedicated export](../glossary.md#dedicated-export-driver) class.
It shows how to give the class a storage address for NFS and a separate management address for the REST API.
A tenant is a slice of one [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) that has its own networks [[Q33]](https://docs.qumulo.com/administrator-guide/network-multitenancy/partitioning-cluster-into-tenants.html "Qumulo: Partitioning cluster into tenants").
For the terms, see the [glossary](../glossary.md).
The examples use `tenant-finance.acme.example.com` for the storage address and `qumulo-mgmt.acme.example.com` for the management address.

## Two addresses, two jobs

- The class's `server` is the host the node mounts over NFS, and it is the first field of every volume handle.
- The REST endpoint is the class's `apiUrl`, which defaults to `https://<server>:8000`.
- On a Qumulo cluster with tenants, the tenant's network carries NFS while the REST API answers on the management tenant.
- A tenant class therefore needs its own `apiUrl`.
- The chart refuses a VolumeReplicationClass entry that sets no `apiUrl` while any class's `server` is not an IPv4 address; see [Chart values: classes the chart creates](../reference/chart-values-classes.md).
- The driver records the REST endpoint in each volume handle, so a delete, an expand or a snapshot reaches it without the class.
- Without a separate `apiUrl`, those calls would dial the storage address, which serves no REST, and the volumes could not be deleted.
- `apiUrl` must be an `https://` URL.

## What the class sets for a tenant

- `tenantID` names the tenant by its integer id or by its name.
- It applies to a `dedicated-export` class only; on a shared-subdirectory class it is refused.
- The driver resolves a name from the Qumulo cluster's list of tenants, which it keeps for five minutes.
- A name that matches no tenant is refused, and the message lists the tenants.
- A tenant with NFS disabled is refused, because an export in it would never be mountable.
- A class with no `tenantID` is refused when the Qumulo cluster has more than one tenant.
- Reading the tenants needs the privilege `PRIVILEGE_TENANT_READ`.
- For every parameter, see [StorageClass parameters](../reference/storageclass-parameters.md).

## What the driver checks about the storage address

- When `server` is an IP address, the driver reads the network configuration of the Qumulo cluster.
- It refuses the class only when `server` is a floating address of a different tenant.
- That refusal is `FailedPrecondition`, and it lists the addresses of the named tenant.
- When `server` is a DNS name, the driver does not check it.
- When the network configuration cannot be read, the driver logs a warning and provisions.
- The check reads the network configuration with the privilege `PRIVILEGE_NETWORK_READ`.

## Steps

1. **Create the tenant.** Run `qq multitenancy_create_tenant --name <name>`; a new tenant has no networks and all protocols off [[Q33]](https://docs.qumulo.com/administrator-guide/network-multitenancy/partitioning-cluster-into-tenants.html "Qumulo: Partitioning cluster into tenants").
   For Acme, the tenant is `finance`.
   You should now see the tenant in the tenant list of the Qumulo cluster.
   verify: the tenant list on your Qumulo cluster.

2. **Assign a network to the tenant.** Qumulo treats a client that connects from an assigned network as part of the tenant [[Q33]](https://docs.qumulo.com/administrator-guide/network-multitenancy/partitioning-cluster-into-tenants.html "Qumulo: Partitioning cluster into tenants").
   Qumulo's warning is that creating a tenant and assigning a network removes static routes from all nodes, which you must apply again [[Q33]](https://docs.qumulo.com/administrator-guide/network-multitenancy/partitioning-cluster-into-tenants.html "Qumulo: Partitioning cluster into tenants").
   You should now see the network listed under the tenant.
   verify: the network assignment and the static routes on your Qumulo cluster.

3. **Enable NFS on the tenant.** Run `qq multitenancy_modify_tenant --id <id> --enable-nfs` [[Q34]](https://docs.qumulo.com/administrator-guide/network-multitenancy/configuring-file-system-protocols.html "Qumulo: Configuring file system protocols").
   A tenant starts with no exports to mount [[Q34]](https://docs.qumulo.com/administrator-guide/network-multitenancy/configuring-file-system-protocols.html "Qumulo: Configuring file system protocols").
   You should now see NFS enabled for the tenant.
   verify: the tenant's NFS setting on your Qumulo cluster.

4. **Note the two addresses.** Take the tenant's floating address for NFS, and the management address for REST.
   For Acme, publish the first as `tenant-finance.acme.example.com` and the second as `qumulo-mgmt.acme.example.com`.
   verify: that the DNS names resolve inside the Kubernetes cluster to those addresses.

5. **Add the privileges to the driver's role.** The role needs `PRIVILEGE_TENANT_READ` and, for the address check, `PRIVILEGE_NETWORK_READ`; see [Create an API token and a role with the provisioning privileges](qp1-create-an-api-token-and-a.md).
   verify: that a class with `tenantID` provisions with the role as it stands.

6. **Write the class.** Set `provisioningModel: dedicated-export`, `tenantID`, `server` and `apiUrl`, and a base folder no existing export covers:

   ```yaml
   storageClasses:
     - name: qumulo-finance
       server: tenant-finance.acme.example.com
       apiUrl: https://qumulo-mgmt.acme.example.com:8000
       secretName: qumulo-api-token
       basePath: /acme/finance
       provisioningModel: dedicated-export
       tenantID: finance
       allowedClients:
         - 10.0.0.0/24
   ```

   For `allowedClients` and the rest, see [StorageClass parameters](../reference/storageclass-parameters.md).
   For the NFSv4 rule on the folder, see [Turn on NFSv4 for dedicated exports](qp4-turn-on-nfsv4-for-dedicated-exports.md).

7. **Provision a first claim.** Create a PersistentVolumeClaim that names the class.
   You should now see the claim become `Bound`.
   verify: that a pod mounts the volume from a node on the tenant's network.

## If it goes wrong

- A class whose `server` is another tenant's address can still bind and then fail at mount, when the driver could not read or decode the networks.
- Parameters of a class cannot be changed afterwards, so a different tenant needs a new class; see [StorageClass parameters](../reference/storageclass-parameters.md#what-changing-a-class-does-to-existing-volumes).

## Where to go next

- [Create an API token and a role with the provisioning privileges](qp1-create-an-api-token-and-a.md)
- [Choose a volume layout](../evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md)
