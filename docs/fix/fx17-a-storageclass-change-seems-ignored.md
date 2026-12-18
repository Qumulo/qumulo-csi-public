---
title: 'A StorageClass change seems ignored'
description: Match a changed class setting that has no effect, or an upgrade that refuses it, to its cause and its fix, from the chart's immutable-field guard to volumes that keep their creation values.
type: troubleshooting
areas: [chart, provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 19/23 found; 4 open
---

# A StorageClass change seems ignored

This page is for a platform administrator who changed a class in the Helm values and sees no effect, or sees `helm upgrade` fail.
For the safe way to change a class, see [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).
For moving data to a new class, see [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md).
For the terms, see the [glossary](../glossary.md).
The examples use the class `acme-dedicated` and the release namespace `qumulo-csi`.

## Symptom

- `helm upgrade` stops with an error that names a class and a field.
- Or the upgrade succeeds and the volumes that already exist do not follow the changed class.

## How to confirm

Compare the class on the Kubernetes cluster with your values file, then read the parameters a volume was created with.

```sh
kubectl get storageclass acme-dedicated -o yaml
kubectl get pv <pv-name> -o yaml
helm -n qumulo-csi get values qumulo-csi
```

You should now see which values the class holds and which values the release was given.

## The upgrade refuses the change

- Message: `cannot change on an existing object`, followed by the live value and the value the render would give.
- The guard covers `provisioner`, `reclaimPolicy`, `volumeBindingMode` and `parameters`.
- Cause: the render would change one of those fields on a class that already exists.
- Fix: keep the old value, or add a class under a new name, as in [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).
- You should now see Helm print `STATUS: deployed`.

## The class on the Kubernetes cluster was not compared

- The chart compares only when the Kubernetes cluster returns an existing class of that name.
- verify: that `helm template`, which asks no Kubernetes cluster, skips the comparison and so shows no refusal.

## Existing volumes keep their old values

- Cause: a volume's handle carries the server it was created on.
- The volume stores its server, export path, protocol and mount options, so a changed class does not reach it.
- Fix: create a new claim on the new class, as in [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md).

## The class was removed from the values

- Helm keeps a class that is removed from the values.
- An upgrade that renders no class the release manages is refused.
- The refusal names `allowClassRemoval` as the way to remove classes on purpose.
- Cause: an upgrade with `--set` and without the values file renders no classes.
- Fix: run the upgrade again with your values file, and delete a retired class with kubectl.

## Expansion was switched in place

- `allowVolumeExpansion` is not one of the guarded fields, so an upgrade changes it on the existing class.
- Cause: the chart renders `true` when the class sets no value.
- Fix: set the value you want, as in [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md).
