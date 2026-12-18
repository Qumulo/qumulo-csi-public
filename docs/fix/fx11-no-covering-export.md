---
title: 'No covering export'
description: Recognise the error a shared-subdirectory claim gets when no NFS export on the Qumulo cluster covers its path, or an export maps the path elsewhere, and fix the export or the class.
type: troubleshooting
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 15/26 found; 4 open; 7 unchecked
---

# No covering export

This page is for a platform administrator or on-call SRE whose claim stays `Pending` because no export on the Qumulo cluster reaches the volume's path.
For how to create the base folder and its export, see [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).
For a class that needs no export from you, see [Create a dedicated-export class](../storage-classes/sc2-create-a-dedicated-export-class.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- A [PVC](../glossary.md#pvc-kubernetes) of a [shared-subdirectory](../glossary.md#shared-subdirectory-driver) class stays `Pending`.
- verify: that the provisioning event on the PVC carries the driver's message text.
- The call is refused with `FailedPrecondition`.

## Confirm

- Read the events of the claim: `kubectl -n acme-apps describe pvc <claim>`.
- Read the controller log: `kubectl -n qumulo-csi logs <controller-pod> -c qumulo-csi-driver`.
- List the controller pods with `kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=controller`.
- The driver checks this before it creates anything on the Qumulo cluster, so a claim that fails here leaves no volume directory behind.

## No export covers the path

- Message: `no NFS export on cluster` and the Qumulo cluster's address, `covers` the path, `so this volume would provision and then fail to mount`.
- Cause: no export on the Qumulo cluster has the volume's export path, or an ancestor of it, as its NFS path.
- Fix: create an export whose NFS path is the class's export base path, or an ancestor of it, pointing at the class's `basePath`; see [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).
- The message itself names both paths to use.
- Alternative: use a class with `provisioningModel: dedicated-export`, where the driver creates an export for each volume.
- You should now see the claim bind on its next retry.
- verify: how long the provisioner waits before it retries the claim.

## An export covers the path but maps it elsewhere

- Message: `export` and its path, `serves` the volume's path, `but maps it to`, and `the class's export path and filesystem path are out of step`.
- Cause: the class's `exportBasePath` and `basePath` do not line up with the export's file system path.
- The message tells you to check `exportBasePath` against `basePath`.
- Fix: correct the class or the export so the export maps the volume's export path to `basePath` plus the volume name.
- To correct a class, add a new one and retire the old; see [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).

## The Qumulo cluster did not answer the listing

- Cause: the driver lists the Qumulo cluster's exports to run this check, and that call failed.
- Message: `listing exports on cluster` and the address, then `to check that` the path `is mountable`.
- Fix: restore the driver's access to the Qumulo cluster's REST API, then let the claim retry.
- verify: which error codes and retry behaviour a failed listing shows for an unreachable Qumulo cluster.

## The export was removed after the volume existed

- The check runs before the driver looks for an existing volume, so a retried claim for a volume that already exists fails too once its export is gone.
- Fix: restore the export; the provisioner keeps retrying until you do.
