---
title: '`basePath` does not exist'
description: Recognise the managed path error a claim shows when the class's basePath folder is missing on the Qumulo cluster, confirm which path is missing, and create it.
type: troubleshooting
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 17/24 found; 1 link-only; 6 open
---

# `basePath` does not exist

This page is for a platform administrator or on-call SRE whose claim stays `Pending` because the class's base folder is missing on the Qumulo cluster.
For how the folder and its export are prepared, see [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).
For the class parameters, see [StorageClass parameters](../reference/storageclass-parameters.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- A [PVC](../glossary.md#pvc-kubernetes) stays `Pending`.
- verify: that the provisioning event on the PVC carries the driver's message text.
- The driver's message is `managed path` followed by a path, then `does not exist on cluster` and the Qumulo cluster's address, then `create it before provisioning volumes under it`.
- The call is refused with `FailedPrecondition`.

## Confirm

- Read the events of the claim: `kubectl -n acme-apps describe pvc <claim>`.
- Read the controller log: `kubectl -n qumulo-csi logs <controller-pod> -c qumulo-csi-driver`.
- List the controller pods with `kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=controller`.
- The path in the message is the one the Qumulo cluster could not find.

## The base folder was never created

- The driver creates each volume as a directory in the class's store path.
- Cause: the folder the class names in [`basePath`](../glossary.md#basepath-driver) is not on the Qumulo cluster, and the driver does not create it.
- The driver raises this error when creating a volume directory fails because its parent is not found.
- Fix: create the folder at that path on the Qumulo cluster, then let the claim retry.
- You should now see the claim bind on its next retry.
- verify: how long the provisioner waits before it retries the claim.

## The class names a different path than the one you created

- Cause: the path in the message differs from the folder you made, by a typo or a missing level.
- The chart writes `basePath` into the StorageClass as `storeRealPath`.
- Fix: compare the path in the message with `basePath` in the class, and correct whichever is wrong.
- To correct a class, add a new one and retire the old; see [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).

## The `adDomain` folder cannot be made

- Cause: a class with an [`adDomain`](../glossary.md#addomain-driver) adds the domain as one more level below the base folder.
- The driver creates the domain folder itself, but only one level at a time, so the base folder must exist first.
- Fix: create the base folder; the driver then creates the domain folder.

## The folder exists but the volume still does not mount

- This page covers a missing folder; a folder that exists but has no export gives a different error.
- For that error, see [No covering export](fx11-no-covering-export.md).
