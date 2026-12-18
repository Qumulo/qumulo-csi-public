---
title: 'Prepare Kerberos on the Qumulo side (keytab, allow_any_uid)'
description: Prepare the Qumulo cluster and the nodes for a Kerberos dedicated-export class, with what the driver checks on the Qumulo cluster, what each node must hold, and what only a real Kerberos realm can confirm.
type: howto
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 21/36 found; 5 link-only; 10 open
---

# Prepare Kerberos on the Qumulo side (keytab, allow_any_uid)

This page is for the Qumulo storage administrator who prepares Kerberos for a [dedicated export](../glossary.md#dedicated-export-driver) class.
It shows what the Qumulo cluster must report, what each Kubernetes node must hold, and what the driver refuses.
The driver only requires Kerberos; the identity belongs to the Qumulo cluster and the encryption to the NFS protocol.
Qumulo supports Kerberos for NFSv4.1 with three flavours, `krb5`, `krb5i` and `krb5p` [[Q38]](https://docs.qumulo.com/administrator-guide/kerberos/kerberos-with-qumulo-core.html "Qumulo: Kerberos with qumulo core").
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`.

## What the class needs

- A Kerberos flavour needs `provisioningModel: dedicated-export`.
- It cannot be combined with `protocol: nfs3`.
- The chart refuses a Kerberos class unless `node.kerberos.enabled` is set.
- The controller creates the export with the matching required authentication mode, and the node mounts with the matching `sec=` option.
- A Kerberos class is a dedicated-export class, so on a Qumulo cluster with more than one tenant it must set `tenantID`; see [Separate storage and management addresses](qp5-separate-storage-and-management-addresses-set.md).
- For every parameter, see [StorageClass parameters](../reference/storageclass-parameters.md).

## What the driver checks on the Qumulo cluster

- The check runs when a claim is provisioned, before anything is created.
- It refuses the class when the Qumulo cluster reports `krb5_enabled` as false.
- It refuses `krb5i` or `krb5p` when the Qumulo cluster reports that flavour as disabled.
- It refuses the class when the Qumulo cluster has no `idmap_domain`, because every Kerberos principal would map to nobody.
- When the NFS settings of a Kerberos class cannot be read, it refuses the volume rather than allowing it.
- The driver re-reads the NFS settings every five minutes, so a change on the Qumulo cluster can take up to that long to show, with no restart.
- The read needs the privilege `PRIVILEGE_NFS_SETTINGS_READ`; see [Create an API token and a role with the provisioning privileges](qp1-create-an-api-token-and-a.md).
- For the NFSv4 side, see [Turn on NFSv4 for dedicated exports](qp4-turn-on-nfsv4-for-dedicated-exports.md).

## What each node needs

- The node mounts with the host's own keytab, which the chart mounts from the node.
- The node must be joined to the same Active Directory domain as the Qumulo cluster.
- It needs a readable keytab at the path of `node.kerberos.keytabPath` and a `krb5.conf` at `node.kerberos.krb5ConfPath`.
- It needs `rpc.gssd` running on the host, because the container cannot run it.
- On a node with a missing or empty keytab, the driver refuses a Kerberos mount with `FailedPrecondition` before it mounts.
- A node without the files still runs the node plugin for other volumes when `node.kerberos.hostPathType` is the default `FileOrCreate`.
- For the chart values, see [Chart values: node, RBAC and tests](../reference/chart-values-node.md).

## Steps

1. **Join the Qumulo cluster to the Active Directory domain.** Qumulo's order is to join the Qumulo cluster, then the Linux systems, then mount [[Q38]](https://docs.qumulo.com/administrator-guide/kerberos/kerberos-with-qumulo-core.html "Qumulo: Kerberos with qumulo core").
   You should now see the Qumulo cluster listed as a member of the domain.
   verify: the domain join on your Qumulo cluster, and the Qumulo pages for joining Active Directory, which this page does not cite.

2. **Turn Kerberos on and set the idmap domain.** The Qumulo cluster must report `krb5_enabled` true, the flavour you use enabled, and an `idmap_domain` set.
   verify: the commands that set these on your Qumulo cluster, and the output of `qq nfs_get_settings`.

3. **Join each node to the domain and export its keytab.** Export a machine-account keytab for `nfs/<node-hostname>@<REALM>` from your Kerberos key distribution centre.
   verify: that every node that may run a Kerberos pod has the keytab at the path the chart expects.

4. **Start `rpc.gssd` on each node.** Without it a Kerberos mount fails at the GSS handshake.
   verify: that `rpc.gssd` is running on each node.

5. **Decide on non-root pods.** The mount uses the node's Kerberos identity.
   verify: whether a pod that runs as an ordinary user can use that identity, and whether `gssproxy` on the node needs the setting `allow_any_uid`; the driver neither sets nor checks it, and any process on the node could then use the node's identity.

6. **Name the Qumulo cluster by a DNS name.** For Acme, set `server` to `qumulo.acme.example.com`.
   verify: that the name matches the Qumulo cluster's `nfs/` service principal, and that it resolves from every node.

7. **Enable Kerberos on the nodes and write the class.** Set `node.kerberos.enabled` to true, and `securityFlavor`, `provisioningModel: dedicated-export` and `protocol: nfs4.1` on the class.
   See [Chart values: classes the chart creates](../reference/chart-values-classes.md).
   You should now see the chart render without a refusal.

8. **Provision a first claim.** Create a PersistentVolumeClaim that names the class.
   You should now see the claim become `Bound`.
   verify: that a pod on a joined node mounts the volume and can read and write its files.

## If it goes wrong

| Situation | What the driver returns |
|---|---|
| The Qumulo cluster reports `krb5_enabled` false | A refusal, with the text `krb5_enabled false`. |
| The Qumulo cluster has no idmap domain | A refusal, with the text `no idmap_domain set`. |
| The node's keytab is missing or empty | `FailedPrecondition` at mount, naming the keytab path. |

- A `sec=krb5` mount against an export that does not require Kerberos can fall back to `sys` quietly, so the class sets both halves from one parameter.

## Where to go next

- [Turn on NFSv4 for dedicated exports](qp4-turn-on-nfsv4-for-dedicated-exports.md)
- [Separate storage and management addresses; set up network tenants](qp5-separate-storage-and-management-addresses-set.md)
