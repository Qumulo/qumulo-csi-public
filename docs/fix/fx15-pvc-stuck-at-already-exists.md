---
title: 'PVC stuck at "already exists"'
description: Match a claim that will not provision and reports that a volume, export or snapshot already exists to the leftover on the Qumulo cluster that caused it, and clear it.
type: troubleshooting
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 29/38 found; 9 open
---

# PVC stuck at "already exists"

This page is for a platform administrator whose [PVC](../glossary.md#pvc-kubernetes) in `acme-apps` stays `Pending` with an `already exists` message.
For why a retried create normally succeeds, see [How the driver works](../concepts/how-the-driver-works.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- The PVC stays `Pending`.
- The driver answers CreateVolume with `AlreadyExists`, and a message that contains `already exists`.
- verify: that the message shows as a `ProvisioningFailed` event on the claim, and whether the provisioner retries an `AlreadyExists` answer.

## Confirm

- Read the claim's events: `kubectl -n acme-apps describe pvc <name>`.
- Read the controller log: `kubectl -n qumulo-csi logs deploy/<controller-deployment> -c qumulo-csi-driver`.
- verify: the controller Deployment name in your release.
- Match the message to a section below.

## What a normal retry does

- A create that finds its own directory already at the volume's path adopts it instead of failing.
- The driver adopts it only after the create call is refused or fails, and only when the directory is there.
- Adoption re-applies the directory mode and the export, so a half-made volume is finished.
- An empty directory with no quota at the volume's path is finished too.
- The messages below appear only when adoption finds something that does not match the request.

## Cause: the size differs

- Message: `already exists with capacity` followed by the existing and the requested bytes.
- Cause: a directory at the volume's path already has a quota that differs from the size now requested.
- The driver does not resize it silently.
- Fix: if the directory is a leftover that holds nothing you need, remove it on the Qumulo cluster, and the next retry creates the volume.
- Fix: if it holds data, request the size the quota shows, or use [Make a volume bigger](../volumes/vo6-make-a-volume-bigger.md) after it binds.

## Cause: the path is a file, not a directory

- Message: `already exists and is not a directory`.
- Fix: remove or rename the file at that path on the Qumulo cluster.

## Cause: the export differs from the class

- Message: `already exists with different export restrictions`, followed by what differs.
- The difference is one of `allowedClients`, `securityFlavor` or `tenantID`.
- Only an export this driver made for this very volume is compared.
- When it creates a volume, the driver does not rewrite an export in place.
- Fix: delete the volume and provision it again through the class as it now stands, or change the class back.
- Delete the half-made volume on the Qumulo cluster if no PV exists for it; see [Delete a volume](../volumes/vo8-delete-a-volume-and-know-what.md).

## Cause: the export path is taken by another export

- Message: `is already in use by an export that does not serve`.
- Cause: a different export, not this volume's, holds the `exportPath` the dedicated export would use.
- Fix: remove or move that export on the Qumulo cluster, or choose a different `storeExportPath` in a new class.
- verify: that `storeExportPath` is the parameter that sets the export path of a dedicated export.

## Cause: a leftover directory the driver cannot adopt

- Message: `creating directory`, the path, and the Qumulo cluster's own error.
- The driver reports this when a directory exists at the path, but its quota is unreadable or missing and it holds something.
- It does not adopt such a directory, because the size and contents are unknown.
- Fix: inspect the directory on the Qumulo cluster. Remove it if it is a leftover, and the next retry creates the volume.

## Cause: a snapshot name is taken

- Message: `already exists for a different source volume`.
- Fix: take the snapshot again under a new `VolumeSnapshot` name.

## After the fix

- You should now see the PVC bind on the next retry.
- verify: how long the provisioner waits between retries.
