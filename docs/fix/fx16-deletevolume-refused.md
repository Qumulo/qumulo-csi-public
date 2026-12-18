---
title: 'DeleteVolume refused'
description: Match a PV stuck in Released because the driver refused to delete its volume to the replication relationship or ownership check that refused it, and clear the cause.
type: troubleshooting
areas: [provisioning, replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 29/37 found; 1 link-only; 7 open
---

# DeleteVolume refused

This page is for a platform administrator whose deleted [PVC](../glossary.md#pvc-kubernetes) leaves a [PV](../glossary.md#pv-kubernetes) in `Released` because the driver refused the delete.
For what a delete removes and keeps, and the ownership checks, see [Delete a volume](../volumes/vo8-delete-a-volume-and-know-what.md).
For turning replication off, see [Turn replication off](../site-failure/dr20-turn-replication-off.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- The PV stays `Released` and its Qumulo directory is still there.
- The controller answers DeleteVolume with `FailedPrecondition`, and the message names what refused the delete.
- verify: that the message shows as an event on the PV.

## Confirm

- Read the PV's events: `kubectl describe pv <name>`.
- Read the controller log: `kubectl -n qumulo-csi logs deploy/<controller-deployment> -c qumulo-csi-driver`.
- verify: the controller Deployment name in your release.
- Match the message to a section below.

## Cause: the volume is the source of a replication relationship

- Message: `is the source of replication relationship` followed by the id, then `deleting it would leave the relationship ENDED on both arrays`.
- The default policy is `refuse`.
- Fix: disable replication first by deleting the `VolumeReplication` object, then retry the delete.
- Fix instead: set `replicationDeletePolicy` to `disable` in the delete Secret, and the driver removes the relationship on both Qumulo clusters, then deletes the volume.
- The replica directory, its export and its quota stay on the peer.
- verify: which Secret your class passes to DeleteVolume, and that the key is read from it.

## Cause: the peer's end could not be removed

- Message: `its target end on peer` followed by the peer and `could not be removed`.
- This is the answer under `disable` when the peer is unreachable, has no token in the Secret, or refuses.
- Nothing was changed on either Qumulo cluster.
- Fix: restore the peer's reachability, or add its token to the delete Secret keyed by its address, and retry.
- Fix instead, for a peer that is gone for good: set `replicationDeletePolicy` to `disable-orphan`.
- That removes the local end and deletes the volume anyway, and leaves the peer an `ENDED` end, the replica directory, its export and its quota.

## Cause: the volume is a replica, or inside one

- Message: `is the replica` or `is inside the replica`, then `holds the DR copy of another cluster's volume`.
- No policy overrides this refusal.
- Fix: disable replication from the source side first, then delete.
- The word cluster in that message means a Qumulo cluster.

## Cause: the directory holds a replicated directory

- Message: `holds` a path, `of replication relationship`, and `Disable that relationship first`.
- No policy overrides this refusal either.
- Fix: disable that relationship, then retry.

## Cause: a stale source after an unplanned failover

- Message: `is the stale source of replication relationship`, with the peer that holds `the promoted, writable copy`.
- No delete policy overrides this refusal.
- Fix: demote this side by setting its `VolumeReplication` to secondary, or re-point the PV to the peer with `qumulo-csi-repoint`.
- See [qumulo-csi-repoint](../reference/qumulo-csi-repoint.md).

## Cause: the token may not read the relationship table

- Message: `may not read the replication relationship table`.
- Fix: grant the token `PRIVILEGE_REPLICATION_SOURCE_READ` and `PRIVILEGE_REPLICATION_TARGET_READ`; see [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).

## Cause: the delete Secret holds a bad policy

- Message: `replicationdeletepolicy must be "refuse", "disable" or "disable-orphan"`, with the value it got.
- Fix: set one of the three values, or leave the key out, which means `refuse`.

## After the fix

- You should now see the PV deleted on the next retry.
- verify: how long the external provisioner waits between delete retries.
