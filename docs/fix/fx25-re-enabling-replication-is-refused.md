---
title: 'Re-enabling replication is refused'
description: Match the refusal a new Enable returns after a Disable or a failover, a writable copy on the peer, a promoted ex-target, a read-write replica export, or a non-empty target, to its cause and its fix.
type: troubleshooting
areas: [replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 30/35 found; 5 open
---

# Re-enabling replication is refused

This page is for a platform administrator whose `VolumeReplication` does not enable again after a Disable or a failover.
To protect again after a plain Disable, see [Re-protect after a plain Disable](../site-failure/dr19-re-protect-after-a-plain-disable.md).
To turn replication off, see [Turn replication off](../site-failure/dr20-turn-replication-off.md).
To return to the original [primary](../glossary.md#primary-and-secondary-csi-addons-qumulo), see [Fail back](../site-failure/dr15-fail-back.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `acme-apps` and the `VolumeReplication` `acme-data`.

## Symptom

- The `VolumeReplication` does not reach the enabled state after you created it again.
- The driver refuses the Enable and changes nothing on the peer.

## How to confirm

- Read the conditions: `kubectl -n acme-apps describe volumereplication acme-data`.
- Read the driver's message: `kubectl -n qumulo-csi logs -l app.kubernetes.io/component=controller -c qumulo-csi-driver | grep -i enable`.
- Enable has no force, so the refusal is a `FailedPrecondition` that carries its remedy.
- verify: where the csi-addons controller shows that message on the `VolumeReplication`.

## The peer holds a writable copy

- Message: `refusing to protect volume`, followed by the volume and the peer.
- Reason: `is writable` and `that copy was promoted`, for a target end made writable by a promote.
- Reason: `that copy is a live source`, for a source end that is not frozen.
- Cause: protecting from here would adopt the peer's copy as a replica and discard its writes.
- Fix: if the peer's copy is the live one, set this `VolumeReplication` to `secondary` and let resync rejoin it, or protect from the peer's side; see [Fail back](../site-failure/dr15-fail-back.md).
- Fix: if the peer's copy is stale, remove its relationship end on the peer, or set its export read-only, and enable again.

## The peer's export is read-write and no relationship end remains

- Message: `no relationship end remains at` the path and the peer, `but its export`, and `is read-write over` a number of entries.
- Cause: after a plain Disable, a read-write export over data is the only sign the copy was promoted.
- Fix: if the copy was never failed over, set the export read-only on the peer, then delete and create the `VolumeReplication` again.
- Fix: if it was promoted, do not enable from here; it may hold writes this side never saw.

## This side is a promoted ex-target

- Message: `is a promoted ex-target of relationship`, and `re-protecting it would delete`.
- Cause: re-protecting would delete the relationship and overwrite the peer's copy with this one, and the peer may still take writes.
- Fix: set the peer's `VolumeReplication` to `secondary`, so its source end reads frozen.
- Fix: or set `allowNonEmptyTarget` to `"true"` on the `VolumeReplicationClass` to consent to the overwrite.
- The parameters of a class cannot be changed, so create a second class.

## The replica's export is read-write and not the driver's

- Message: `is read-write, and it was not made by this driver`, followed by the export's description.
- Cause: the driver does not change an export it did not create, such as the covering export of a group.
- Fix: set that export read-only on the peer and retry.
- The relationship is in place and replicating meanwhile.
- After a Disable, the controller log carries a warning that says to set this export read-only before re-enabling.

## The peer refuses to authorize the relationship

- Message: `refused to authorize relationship`, followed by the Qumulo cluster's own error.
- Cause: the target directory on the peer already holds data, or the token lacks a privilege.
- Fix: if overwriting the directory is intended, set `allowNonEmptyTarget` to `"true"` on the `VolumeReplicationClass`.
- Fix: for a privilege, see [Replication setup errors](fx22-replication-setup-errors-missing-token-key.md).

## No export for a group, or a volume without its own export

- Message: `has no NFS export at its root`, for a group whose root carries no covering export.
- Fix: create the covering export before enabling.
- Message: `has no export of its own`, for a volume provisioned under a shared-subdirectory class.
- Fix: use the group form of the class, or provision the volume from a dedicated-export class.
