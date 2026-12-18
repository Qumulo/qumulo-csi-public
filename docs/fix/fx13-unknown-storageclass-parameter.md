---
title: 'Unknown StorageClass parameter'
description: Match the error "unknown StorageClass parameter(s)" on a claim that will not provision to a misspelled or foreign parameter in the StorageClass, and fix the class.
type: troubleshooting
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 13/22 found; 9 open
---

# Unknown StorageClass parameter

This page is for a platform administrator whose [PVC](../glossary.md#pvc-kubernetes) stays `Pending` because the driver refuses its [StorageClass](../glossary.md#storageclass-kubernetes).
For every parameter the driver accepts, see [StorageClass parameters](../reference/storageclass-parameters.md).

## Symptom

- A PVC in `acme-apps` stays `Pending`.
- The driver answers CreateVolume with `InvalidArgument`.
- The message starts with `unknown StorageClass parameter(s):`, lists the names, then `(recognized: ` and the accepted names.
- verify: that `kubectl describe pvc` shows this text in an event on the claim.

## Confirm

- Read the claim's events: `kubectl -n acme-apps describe pvc <name>`.
- Read the controller log: `kubectl -n qumulo-csi logs deploy/<controller-deployment> -c qumulo-csi-driver`.
- verify: the controller Deployment name in your release.
- List the class's parameters: `kubectl get storageclass <class> -o jsonpath='{.parameters}'`.

## Cause: a parameter name the driver does not know

- The driver refuses any name that is not in its recognized list, instead of ignoring it.
- The reason in the code is that a silently ignored name would provision a plain shared subdirectory and report success.
- The error quotes each name as you wrote it, so you can search the class for it.
- Names are matched without regard to case, so `StoreRealPath` is not the problem; `storerealpth` is.
- Fix: correct the spelling, or remove a parameter that belongs to another driver.
- Fix: a StorageClass cannot be edited in place for its parameters, so create the corrected class under a new name; see [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).
- verify: that Kubernetes refuses an edit of `parameters` on an existing StorageClass.

## Cause: two names that differ only by case

- The message is `StorageClass parameter(s) given twice, differing only by case`.
- Fix: keep one of the two keys.

## Not a cause: parameters the orchestrator adds

- Names that start with `csi.storage.k8s.io/` are skipped, so the claim's own name and namespace never trigger this error.

## After the fix

- You should now see the PVC bind on its next provisioning retry.
- verify: how long the retry takes on your provisioner.
- The same check runs when the driver is asked for capacity, so the controller log can show the same text prefixed `GetCapacity:` before any claim exists.
