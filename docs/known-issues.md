---
title: Known issues and boundaries
description: What does not work in driver v0.1.5, what works differently from what you would expect, and what is a deliberate boundary rather than a defect, each with the workaround the code gives.
type: reference
areas: [provisioning, replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 54/90 found; 1 link-only; 35 open
---

# Known issues and boundaries

This page is for a platform administrator who is evaluating or running the driver at v0.1.5. It has two parts: behaviours that go wrong or surprise you, each with its trigger and what to do,
and boundaries that are deliberate. Nothing here promises a fix or a date. For the plain list of what the driver accepts and refuses, see
[Supported features and limits](reference/supported-features-and-limits.md).

## Defects the maintainers know

### A dedicated export is refused when an ancestor export exists

- What happens: the volume is not provisioned, and the request fails with `FailedPrecondition`.
- The error text says an existing export is an ancestor of the path, which NFSv4 does not permit.
- It applies to a [dedicated export](glossary.md#dedicated-export-driver) class.
- It applies when NFSv4 is enabled on the [Qumulo cluster](glossary.md#cluster-qumulo-kubernetes).
- It applies when an existing [export](glossary.md#export-qumulo) sits above the class's `basePath`.
- The Qumulo cluster reports this as the [error class](glossary.md#error-class-qumulo) `nfs_export_tree_name_is_prefix_error`.
- The driver treats it as final: no retry can succeed.
- When replication stages the replica's export on the [peer](glossary.md#peer-driver), the driver ignores an error that the Qumulo cluster reports as a conflict.
- The driver's own note says this refusal arrives as HTTP 409, which counts as a conflict.
- verify: whether an Enable over a peer with an ancestor export reports the refusal or skips the replica's export without an error.
- Workaround: use a [shared subdirectory](glossary.md#shared-subdirectory-driver) class instead.
- Second workaround: an administrator removes the ancestor export, which gives every live mount beneath it a stale file handle at once.
- The error text advises creating the exports the shared-subdirectory classes need and draining the pods first.
- verify: the refusal on a Qumulo cluster with NFSv4 enabled, and that the same nesting is accepted with NFSv4 disabled.

### A frozen source drops appends to files that are already open

- What happens: during a planned promote, the [freeze](glossary.md#freeze-driver) makes the source copy read-only.
- An append to an existing file on a frozen source is acknowledged and then dropped.
- No error reaches the writer.
- The promoted copy therefore lacks those writes.
- It applies to a planned failover, and to a demote, which also freezes the source.
- The driver does not stop writers before it freezes.
- Workaround: stop the pods that write to the volume before the promote or demote.
- The [repoint tool](glossary.md#repoint-tool-driver) scales owners to zero before it promotes, unless told not to.
- The driver's own write check on the node creates and removes a file rather than appending, because a create fails honestly on a read-only directory.
- verify: on a Qumulo cluster pair, an append to an open file on a frozen source is acknowledged and then missing from the promoted copy.
- More on what each kind of failover can lose is in
  [Failover versus failback](concepts/failover-versus-failback.md#what-each-kind-of-failover-can-lose).

### Enabling replication again after a Disable can be refused

- What happens: the [Enable](glossary.md#enable-and-disable-csi-addons) is refused and the volume stays unprotected.
- It applies when the peer's export for the copy is read-write and the directory behind it is not empty.
- Without a marker, the driver cannot tell such a copy from a [promoted](glossary.md#promote) one that may hold writes the source never saw.
- At Disable, the driver sets the replica's export read-only when it created that export and the copy is still a read-only replica.
- It leaves an export an operator created alone, and logs a warning that names the change a later Enable needs.
- At Disable the driver also takes a marker [snapshot](glossary.md#snapshot-qumulo-kubernetes) of the replica.
- An Enable re-protects the copy, with a warning, only when it is unchanged since that marker.
- The marker expires after 30 days.
- The Enable is refused when the copy was written since the marker, when no marker is found, or when the comparison fails.
- Workaround: set the peer's export read-only, then delete and re-create the [VolumeReplication](glossary.md#volumereplication-csi-addons).
- The re-created `VolumeReplication` needs a class that sets `allowNonEmptyTarget`, because the peer's directory still holds the old copy; see [Re-protect after a plain Disable](site-failure/dr19-re-protect-after-a-plain-disable.md).
- Do this only if the copy was never failed over; a promoted copy may hold writes the source never saw.
- verify: the refusal message names the export and the peer, and a re-created `VolumeReplication` then enables.

### The driver reads whole tables where the Qumulo API has no lookup

- What happens: some calls read a whole table on the Qumulo cluster instead of one entry.
- Expanding a volume reads the replication relationship tables.
- Deleting a volume reads the export table, and the relationship tables.
- Deleting a volume whose class set no snapshot schedule reads the snapshot policy table.
- Creating a snapshot under a name the driver has not seen before lists the snapshots.
- Each poll of a planned promote's drain lists the target's snapshot table.
- The maintainers keep tests for these reads behind a build tag and they fail by design.
- The tests say the Qumulo API has no lookup by path or by name.
- It applies to every Qumulo cluster; the cost grows with the size of those tables.
- The code gives no workaround.
- verify: how long these calls take against a Qumulo cluster with a large export table.

## Boundaries that are not defects

### Replication

- `replicationDeletePolicy` never deletes the DR copy.
- The value `refuse` refuses to delete a protected volume.
- The value `disable` removes the relationship on both Qumulo clusters, then deletes the source volume only.
- The value `disable-orphan` does the same even when the peer's end cannot be removed.
- Remove the replica on the peer by hand.
- The [Info](glossary.md#info-csi-addons) call carries no class parameters, and the stock csi-addons sidecar sends no group identifier on it.
- For a volume with no relationship of its own, the driver therefore looks for a group relationship above it.
- When exactly one live relationship covers the volume from above, the driver assesses that group relationship and reports its health.
- When no relationship covers the volume, or more than one does, the driver does not guess and assesses no group.
- The driver sets an expiry on each [revert snapshot](glossary.md#revert-snapshot-qumulo-driver) it finds without one, as
  [Failover versus failback](concepts/failover-versus-failback.md#the-revert-snapshot) describes.
- With `sidecars.csiAddons.revertSnapshotRetention` set to `0s` the driver sets none, so those snapshots never expire and keep using capacity.
- The old PV of a failed-over volume refuses expand, snapshot and delete when its directory is the source end of a relationship and the peer's target end is disconnected and writable.
- The refusal's reason is that the peer holds the promoted copy, so the live data is there and the old directory is behind it.
- The refusal names two ways out: demote the old side so it becomes the replica, or re-point the PersistentVolume to the peer with the repoint tool.
- Expand and snapshot also refuse when the peer cannot be asked whether it holds the promoted copy.

### Access and locking

- Kubernetes cannot hold a second node off a `ReadWriteOnce` volume, because the driver publishes no [`VolumeAttachment`](glossary.md#volumeattachment-kubernetes).
- The driver accepts every [access mode](glossary.md#access-mode-kubernetes-csi) that is set, as [Supported features and limits](reference/supported-features-and-limits.md#volume-capabilities-and-access-modes) lists.
- The node adds the `nolock` option to a mount of a class with `protocol: nfs3`, or with no protocol and NFSv3 pinned in `mountOptions`.
- The node adds nothing when `mountOptions` already has `nolock` or a `local_lock=` option, and never for `nfs4.1`.
- The code's stated reason is that the node image runs no `rpc.statd`, so an NFSv3 mount without `nolock` fails.
- With `nolock` locks hold within one node only, so two pods on different nodes can each hold the same file lock.
- The controller logs a warning for a multi-node volume on a `protocol: nfs3` class and does not refuse it.
- Use `protocol: nfs4.1` for a workload that shares file locks.
- A `mountOptions` entry of `lock` on an NFSv3 volume is refused at mount.
- verify: on a second node, a file lock taken on an NFSv3 volume is also granted there.

### Restore

- A restore from a snapshot is capped at 50,000 entries and 2 TiB, and the check happens before anything is copied.
- Qumulo has no tree-clone API, so the driver copies each file with several round trips.
- A restore can return `Aborted` when its time budget runs out, and Kubernetes retries until the claim binds.
- The driver assembles a restore in a staging directory and renames it into place, so a half-restored volume is never visible.
- Cloning a live volume is not supported; see [Supported features and limits](reference/supported-features-and-limits.md#expansion-snapshots-and-clones).

### Layout and access control

- `adDomain` adds one directory level and grants no access, as [`adDomain`](glossary.md#addomain-driver) defines it.
- Qumulo ignores export user mapping under Kerberos, and an export maps identities by SID, so a domain name cannot become a permission.
- The driver rejects an unknown StorageClass parameter rather than ignoring it.

### Health

- The [health monitor](glossary.md#health-monitor-kubernetes-driver) sidecar polls volume health, and it is off by default.
- It needs `controller.inventory.enabled`.
- The result is recorded on the claim only on a Kubernetes version that has the claim field `healthStatus`.
- The chart comments say that field exists only from Kubernetes 1.37, behind the `CSIVolumeHealth` feature gate.
- On Kubernetes 1.36 the monitor runs and nothing is recorded.
- Use the driver's metrics instead; see [Metrics](reference/metrics.md).
- verify: `kubectl explain pvc.status.healthStatus` on your Kubernetes cluster.
