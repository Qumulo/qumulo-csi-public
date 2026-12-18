---
title: 'Kerberos mounts fail'
description: Match a Kerberos volume that does not provision or does not mount to the check that refused it, a Qumulo cluster setting, a node without a keytab, a contradictory mount option, or a host without rpc.gssd, and apply the fix.
type: troubleshooting
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 25/32 found; 7 open
---

# Kerberos mounts fail

This page is for a platform administrator whose claim on a Kerberos class stays `Pending`, or whose pod on such a volume does not start.
For the preparation of the Qumulo cluster and the nodes, see [Prepare Kerberos on the Qumulo side](../prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md).
For a pod that stays in `ContainerCreating` for another reason, see [Pod stuck in ContainerCreating](fx1-pod-stuck-in-containercreating.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `acme-apps`.

## Symptom

- A claim on a class with `securityFlavor` `krb5`, `krb5i` or `krb5p` stays `Pending`, or its pod stays in `ContainerCreating`.

## How to confirm

1. Read the claim's events for a provisioning refusal.

   ```sh
   kubectl -n acme-apps describe pvc <claim>
   ```

2. Read the pod's events for a mount refusal.

   ```sh
   kubectl -n acme-apps describe pod <pod>
   ```

3. Read the log of the [node pod](../glossary.md#node-pod-driver-kubernetes) on the pod's node.

   ```sh
   kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
   kubectl -n qumulo-csi logs <node-pod> -c qumulo-csi-driver --tail=100
   ```

## The Qumulo cluster does not accept the flavour

- Message: `cannot be served by cluster`, followed by the reason.
- The refusal is `FailedPrecondition`.
- It comes before anything is created.
- Reason: `the cluster reports krb5_enabled false`.
- Reason: `the cluster reports krb5p_enabled false` or `krb5i_enabled false`, when Kerberos is on but that flavour is off.
- Reason: `the cluster has no idmap_domain set`, because every Kerberos principal would map to nobody.
- Reason: `could not read the cluster's NFS settings to confirm it accepts`, when the settings cannot be read.
- Fix: turn on Kerberos or the flavour, or set the NFSv4 idmap domain, on the Qumulo cluster; see [Prepare Kerberos on the Qumulo side](../prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md).
- The controller re-reads the NFS settings every 5 minutes, so the claim can keep failing for that long after the fix, with no restart needed.

## The class cannot deliver Kerberos

- Message: `requires provisioningmodel=dedicated-export`, for a [shared-subdirectory](../glossary.md#shared-subdirectory-driver) class.
- Message: `Kerberos is an NFSv4.1 feature here`, for a class with `protocol: nfs3`.
- Cause: a shared-subdirectory volume sits under an export somebody else owns, and the driver does not change that export.
- Fix: use a [dedicated export](../glossary.md#dedicated-export-driver) class with `protocol: nfs4.1`; see [Create a dedicated export class](../storage-classes/sc2-create-a-dedicated-export-class.md).
- The chart refuses a Kerberos class unless `node.kerberos.enabled` is set.

## The node has no keytab

- Message: `this node has no Kerberos keytab at` followed by the path.
- Message: `this node's Kerberos keytab at` the path `is empty`.
- The refusal is `FailedPrecondition`, before anything is mounted.
- Cause: the node is not joined to the domain, and the chart mounted an empty placeholder so that other volumes still mount there.
- The check runs only when `node.kerberos.enabled` is set.
- Fix: schedule the pod onto a node that is joined to the domain and holds a keytab.

## The class's mount options contradict the flavour

- Message: `but its mount options request`, when the class sets `securityFlavor` and a different `sec=` in `mountOptions`.
- Cause: two flavours leave the mount's security as neither half asked for.
- Fix: set the flavour in `securityFlavor` only, and remove the `sec=` from `mountOptions`.

## The host does not run rpc.gssd

- Cause: without `rpc.gssd` on the host, a Kerberos mount fails at the GSS handshake.
- The host's kernel resolves the upcall, so the daemon cannot run in the node pod.
- Fix: run `rpc.gssd` on every node that can run a pod on a Kerberos volume.
- verify: the error text that `mount.nfs` gives on a node with a keytab and no `rpc.gssd`, and which log shows it.
