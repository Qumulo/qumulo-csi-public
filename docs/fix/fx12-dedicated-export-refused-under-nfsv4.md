---
title: '`dedicated-export` refused under NFSv4'
description: Recognise the two errors a dedicated-export or nfs4.1 class gets from the driver when NFSv4 is off or an ancestor export blocks the new export, and choose the fix that keeps live mounts safe.
type: troubleshooting
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 19/28 found; 1 link-only; 8 open
---

# `dedicated-export` refused under NFSv4

This page is for a platform administrator or on-call SRE whose claim stays `Pending` because the Qumulo cluster refuses the export a `dedicated-export` class needs, or because NFSv4 is off.
For turning NFSv4 on and clearing blocking exports, see [Turn on NFSv4 for dedicated exports](../prepare-qumulo/qp4-turn-on-nfsv4-for-dedicated-exports.md).
For the class itself, see [Create a dedicated-export class](../storage-classes/sc2-create-a-dedicated-export-class.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- A [PVC](../glossary.md#pvc-kubernetes) of a [dedicated-export](../glossary.md#dedicated-export-driver) class stays `Pending`.
- verify: that the provisioning event on the PVC carries the driver's message text.

## Confirm

- Read the events of the claim: `kubectl -n acme-apps describe pvc <claim>`.
- Read the controller log: `kubectl -n qumulo-csi logs <controller-pod> -c qumulo-csi-driver`.
- List the controller pods with `kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=controller`.
- Match the message to one of the two sections below.

## An ancestor export blocks the new export

- Message: `cannot create a dedicated export at` the path, then `An existing export is an ancestor of this path, which NFSv4 does not permit`.
- The call is refused with `FailedPrecondition`.
- Cause: the Qumulo cluster refuses an export nested inside another when NFSv4 is on, and an export of a parent path, such as `/`, is already there.
- A Qumulo cluster with NFSv4 off allows the same nesting, which is why a class can work until NFSv4 is turned on.
- No retry can succeed, because the fix is on the Qumulo cluster.
- Safe fix: use a class with `provisioningModel=shared-subdirectory`, as the driver's message says.
- Other fix: an administrator removes the ancestor export.
- That is not a free action: every live mount beneath the ancestor gets a stale file handle at once.
- The driver's message gives the order to follow: create the exports the shared-subdirectory classes need, drain the pods holding mounts beneath the ancestor, then remove it.
- For the shared-subdirectory export, see [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).

## NFSv4 is off on the Qumulo cluster

- Message: `cannot serve protocol` and the protocol, then `Enable NFSv4 on the cluster`, `or set protocol nfs3 on the StorageClass`.
- The call is refused with `InvalidArgument`.
- The driver makes this check only for a class whose `protocol` is `nfs4.1`.
- Cause: the Qumulo cluster's NFS settings show NFSv4 disabled.
- Fix: turn NFSv4 on, see [Turn on NFSv4 for dedicated exports](../prepare-qumulo/qp4-turn-on-nfsv4-for-dedicated-exports.md), or set `protocol` to `nfs3` in a new class.
- The controller re-reads the Qumulo cluster's NFS settings every 5 minutes, so a change can take that long to take effect and needs no restart.
- You should now see the claim bind once the controller has re-read the settings.
- If the driver cannot read the NFS settings, it logs a warning and allows the volume instead of blocking it.

## A replica's peer refuses the export

- Message: `peer` and its address, `refuses an export at` a path `because an ancestor export exists and NFSv4 is enabled`.
- The call is refused with `FailedPrecondition`.
- Fix: make the peer's export layout match the source's.
