---
title: 'Expansion fails'
description: Match a claim that does not grow, or a resize error in the events or the controller log, to its cause and its fix, from a class that forbids expansion to a replicated volume whose peer token is missing.
type: troubleshooting
areas: [provisioning, replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 22/30 found; 8 open
---

# Expansion fails

This page is for a platform administrator or application team whose claim does not reach the size that it asked for.
For the steps to grow a volume, see [Make a volume bigger](../volumes/vo6-make-a-volume-bigger.md).
For the class setting, see [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md).
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data` in the namespace `acme-apps` and the release namespace `qumulo-csi`.

## Symptom

- The claim's requested size is larger than its actual capacity, and stays so.
- Or the claim's edit is refused.

## How to confirm

```sh
kubectl -n acme-apps describe pvc acme-data
kubectl -n qumulo-csi logs deploy/qumulo-csi-qumulo-csi-driver-controller -c csi-resizer
kubectl -n qumulo-csi logs deploy/qumulo-csi-qumulo-csi-driver-controller -c qumulo-csi-driver
```

You should now see the resize error in the events, in the `csi-resizer` log, or in the `qumulo-csi-driver` log.

## The class does not allow expansion

- Cause: the class has `allowVolumeExpansion: false`.
- verify: the message your Kubernetes cluster shows when it refuses the edit.
- Fix: allow expansion in the Helm values, as in [Allow volume expansion](../storage-classes/sc8-allow-volume-expansion.md).

## The new size is not larger

- A request at or below the current quota succeeds and changes nothing.
- Fix: ask for a size above the current capacity.

## The volume is gone

- Message: `does not exist on cluster` and `so volume`, then the volume name and `is gone`.
- The call is refused with `NotFound`.
- Cause: the directory behind the volume's handle is not on the Qumulo cluster.
- Fix: restore the directory, or provision a new volume; see [Delete a volume and know what happens](../volumes/vo8-delete-a-volume-and-know-what.md).

## The handle names something that is not a directory

- Message: `is not a directory, so it is not volume`, and `check the PersistentVolume's volumeHandle`.
- Cause: a file, not a directory, sits at the path in the handle.
- Fix: correct the PersistentVolume's `volumeHandle`.

## The Secret holds no token

- Message: `no credential for cluster`.
- Cause: the expand Secret has neither a key named after the host that the call dials nor a `token` key.
- The class names its expand Secret in `controller-expand-secret-name`.
- Fix: add the token to the Secret, as in [A StorageClass names a Secret that does not work](fx19-a-storageclass-names-a-secret-that.md).

## A replicated volume cannot reach its peer

- Message: `the peer` and its address, `cannot be contacted`, and `Add that array's token to the expand Secret, keyed by its address`.
- Cause: the driver raises the replica's quota before the source's, and the Secret holds no token for the peer.
- Message: `its status names no target address`, and `Set targetserver in the expand Secret`.
- Fix: add a key named after the peer's address, or add the `targetServer` key, to the expand Secret.

## The volume is a stale source

- Message: `is the stale source of replication relationship`, and `nothing was changed`.
- Cause: the peer holds the promoted copy, so the driver leaves both quotas as they were.
- Fix: demote this side, or re-point the PersistentVolume; see [qumulo-csi-repoint](../reference/qumulo-csi-repoint.md).

## The Qumulo cluster did not answer

- An error while the driver updates the quota is `Unavailable` when the cause is transient, and `Internal` otherwise.
- A request that did not grow the volume can be repeated.
- Fix: see [The Qumulo cluster did not answer](fx14-the-qumulo-cluster-did-not-answer.md), then wait for the retry.
