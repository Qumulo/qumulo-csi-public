---
title: 'Permission denied inside the pod'
description: Match a permission denied error from a pod that writes to a Qumulo volume to its cause, a volume directory mode that excludes the pod's user, an fsGroup the driver does not apply, or a subPath directory, and apply the fix.
type: troubleshooting
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 14/27 found; 13 open
---

# Permission denied inside the pod

This page is for a platform administrator whose pod runs and has the volume mounted, but gets `Permission denied` when it writes.
For the full set-up of a non-root pod, see [Run as non-root and get file permissions right](../volumes/vo5-run-as-non-root-and-get.md).
For a pod that does not start, see [Pod stuck in ContainerCreating](fx1-pod-stuck-in-containercreating.md).
For a refusal that says read-only, see [Volume mounted read-write when it should be read-only](fx4-volume-mounted-read-write-when-it.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `acme-apps`.

## Symptom

- The pod is `Running` and a write to the volume fails with `Permission denied`.
- The mount itself succeeded.

## How to confirm

1. Read the user the pod runs as and the mode of the volume directory.

   ```sh
   kubectl -n acme-apps exec <pod> -- id
   kubectl -n acme-apps exec <pod> -- ls -ld <mount-path>
   ```

2. Read the class's `mountPermissions` from the volume's [StorageClass](../glossary.md#storageclass-kubernetes).

   ```sh
   kubectl get storageclass <class> -o jsonpath='{.parameters.mountPermissions}'
   ```

   An empty answer means the class sets no value, so the default applies.

## The class keeps the directory mode that excludes the pod

- The driver gives a volume directory the NFS owner and group `0` and the mode in `mountPermissions`.
- The default mode is `0777`.
- The class value `inherit` leaves the mode as the Qumulo cluster created it.
- The Qumulo cluster creates a directory with mode `0755`.
- The exports the driver creates map no identity, so a pod writes as its own uid and gid.
- Cause: a pod that is not uid `0` is neither the owner nor in the owning group, so it cannot write when the mode is `0755` or tighter.
- Fix: set `mountPermissions` to a mode that lets the pod's user write, or leave it at the default.
- A class parameter cannot be changed on an existing class, so add a new class and move the workload; see [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).
- verify: whether changing the mode of an existing volume directory on the Qumulo cluster takes effect for a pod that already has it mounted.

## The pod sets an fsGroup that nothing applies

- The chart's `fsGroupPolicy` is `None` by default.
- With `File`, the [kubelet](../glossary.md#kubelet-kubernetes) walks the whole volume applying group ownership on every mount.
- Cause: with `None`, a workload that relies on `fsGroup` to gain write access does not get it, so the directory mode decides.
- Fix: leave `mountPermissions` at a mode the pod can write, or set the chart value `fsGroupPolicy` to `File` for single-writer volumes only.
- The chart refuses a value other than `None`, `File` or `ReadWriteOnceWithFSType`.
- verify: the time the kubelet takes to walk a large volume at each pod start with `File`.

## A subPath directory is not writable

- Cause: the kubelet creates a `subPath` directory itself, as root with mode `0755`, so a non-root pod does not own it.
- verify: the owner and mode of a `subPath` directory the kubelet created on your Kubernetes version.
- Fix: for a pod on a tightened volume, create the directory with an init container; see [Run as non-root and get file permissions right](../volumes/vo5-run-as-non-root-and-get.md).

## The mode is right but the write is still refused

- Cause: an export an administrator made by hand may map the pod's uid to another identity.
- Fix: read the export's identity mapping on the Qumulo cluster and compare it with the uid the pod runs as.
- verify: the identity mapping that your own export applies to a pod's uid.
