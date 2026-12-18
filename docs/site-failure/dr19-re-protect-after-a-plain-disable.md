---
title: 'Re-protect after a plain Disable'
description: Protect a volume again after its replication was disabled without a failover, why the driver can refuse the new Enable, and the way back the driver's own refusals name.
type: howto
areas: [replication, chart]
requires: ['dr4-protect-selected-volumes.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 27/38 found; 1 link-only; 10 open
---

# Re-protect after a plain Disable

This page is for a platform administrator and a Qumulo storage administrator who disabled replication of a volume and now want it protected again.

A plain Disable here means one that was not part of a failover: the copy on the [peer](../glossary.md#peer-driver) was never promoted.

The refusal this page works around is listed in [Known issues](../known-issues.md#enabling-replication-again-after-a-disable-can-be-refused).

For the terms, see the [glossary](../glossary.md).

## What a Disable leaves behind

- [Disable](../glossary.md#enable-and-disable-csi-addons) removes both ends of the relationship and deletes no data.
- The replica directory, its export and its quota stay on the peer.
- verify: deleting the [`VolumeReplication`](../glossary.md#volumereplication-csi-addons) is what makes csi-addons call Disable.
- Before it removes the relationship, the driver sets the replica's export read-only when the driver created that export and it is read-write.
- It does that only while the peer's end is still a live, read-only replica.
- The driver knows its own exports by a description that starts with `csi.qumulo.com volume`.
- An export someone else created, such as the covering export of a group, is left as it is, with a warning that says to set it read-only before re-enabling.
- The driver also takes a marker snapshot of the replica directory on the peer, named `csi-unpromoted-` followed by the start of the relationship ID.
- The Qumulo cluster deletes the marker after 30 days.
- None of these steps can fail the Disable; a failure is only logged.

## Why the new Enable can be refused

- Once both ends are gone, a read-write export over a directory that holds data is the only sign the driver has that the copy was promoted.
- So a new Enable is refused when the peer's export for the copy is read-write and the directory is not empty, unless the copy is unchanged since the marker.
- The refusal is also given when no marker is found, for example after it expired, or when the comparison fails.
- The comparison reads the difference between two snapshots on the peer, which needs `PRIVILEGE_SNAPSHOT_DIFFERENCE_READ` for the driver's user there; without it the comparison fails.
- An Enable is refused as well when the peer still lists a writable end at that path, because that copy was promoted.
- When the copy is unchanged since the marker, the Enable goes ahead with a warning that anything written through the read-write export is overwritten until the export is set read-only.
- Separately, the peer's directory still holds the old copy, and the Qumulo cluster refuses to authorize a relationship over a directory that holds data.
- The class's `allowNonEmptyTarget` lets the peer adopt that directory, and the first replication job then overwrites it.
- verify: a re-Enable after a plain Disable, through a class without `allowNonEmptyTarget`, is refused by the peer.

## Steps

1. **Make sure the copy was never failed over.** If the peer's copy was promoted, it may hold writes the source never saw.
   In that case do not re-protect from this side; protect from the peer's side instead.
   For that path, see [Fail back](dr15-fail-back.md).
   You should now know that the peer's copy is a stale replica you may overwrite.

2. **Read what the Disable did.** In the controller log, look for `replica root marked unpromoted before disabling`, which names the marker and its 30-day expiry.
   The driver takes the marker only when the Disable runs on the source side and the peer's end is a live, read-only replica.
   A warning that contains `mark it unpromoted before disabling`, `marker dropped` or `not marked` means no marker was kept.
   Without the marker, step 5's refusal is the one that says no marker snapshot was found.
   [Turn replication off](dr20-turn-replication-off.md) describes the marker.
   Look also for a warning that the replica's export is read-write and not the driver's.
   You should now know whether a marker exists and whether the export was left read-write.

3. **Use a class that sets `allowNonEmptyTarget`.** The parameters of a `VolumeReplicationClass` cannot be changed, so create a second class, such as `acme-to-dr-readopt`, with the same settings as `acme-to-dr` and `allowNonEmptyTarget` set to `"true"`.
   See [Chart values: classes the chart creates](../reference/chart-values-classes.md) for the class values.
   [Create one replication class per direction](dr3-create-one-replication-class-per-direction.md) covers `allowNonEmptyTarget`.
   You should now see both classes in `kubectl get volumereplicationclass`.

4. **Re-create the `VolumeReplication`.** Name the new class, with `replicationState` `primary`, as in [Protect selected volumes](dr4-protect-selected-volumes.md).
   verify: the `VolumeReplication` reports `Completed=True` and the relationship appears on both Qumulo clusters.
   If the peer refused to authorize the relationship and the error names `allownonemptytarget` (the message spells the parameter in lower case), the class in use does not set it; re-create the `VolumeReplication` with the class from step 3.
   An Enable that finds this side's relationship still awaiting authorization authorizes it again with the class's setting.

5. **If the Enable is refused over a read-write export, read the reason before you change anything.** The refusal names the export and the peer, and says to set the export read-only and then delete and re-create the `VolumeReplication` if the copy was never failed over.
   Setting the export read-only is safe only when the peer's copy holds no writes you need, because re-protecting overwrites them.
   - `it has changed since the Disable that removed the relationship`: something wrote to the peer's copy after the Disable.
     Check those writes with their owner, and save any you need from the peer's directory before you go on.
     verify: how to list what changed in the peer's directory since the marker snapshot the refusal names.
   - `no marker snapshot (csi-unpromoted-*) from the Disable that removed the relationship was found`: nothing shows whether the copy changed.
     Check the copy for writes since the Disable, as above, before you go on.
   - `it could not be compared with a marker snapshot from the Disable that removed the relationship`: the comparison failed, and the error follows it.
     Fix that error, then delete and re-create the `VolumeReplication` so the Enable compares again.
   - `that copy was promoted` or `that copy is a live source`: the peer's copy is live; do not set its export read-only, and go back to step 1.
   For the first three reasons only, when the copy holds nothing you need, the Qumulo storage administrator sets the export the refusal names read-only on the peer Qumulo cluster [[Q16]](https://docs.qumulo.com/rest-api-guide/nfs-methods-v2/v2_nfs_exports.html "Qumulo: V2 nfs exports").
   verify: the Qumulo step that sets an existing NFS export read-only, on a real Qumulo cluster.
   Then delete and re-create the `VolumeReplication`.

6. **If the Enable created the relationship and then refused the export, fix the export and retry.** For an export the driver did not create, the refusal says the relationship is in place and replicating meanwhile.
   Set that export read-only on the peer, as in step 5.
   verify: whether csi-addons retries the Enable on its own after this refusal, or the `VolumeReplication` must be deleted and re-created.

7. **Check the export when the Enable went ahead over a read-write export.** After an Enable over an unchanged copy, writes through that export are overwritten by replication until it is read-only.
   The Enable's warning names the export's owner in its `exportOwner` field.
   When `exportOwner` reads `this driver's`, the Enable sets the export read-only itself and logs `replica export was read-write; set read-only, as a replica's export is until a promote`.
   When `exportOwner` names an operator's export by its description, the driver does not change it; set it read-only on the peer, as in step 5.
   verify: the export reads read-only on the peer Qumulo cluster afterwards.

8. **Confirm protection.** Follow [Confirm protection is working](dr6-confirm-protection-is-working.md).
   You should now see a recovery point for the relationship.

## Where to go next

- [Replication](../concepts/replication.md) describes Enable and the class parameters.
- [Known issues](../known-issues.md#enabling-replication-again-after-a-disable-can-be-refused) lists this refusal.
- [Failover versus failback](../concepts/failover-versus-failback.md) covers a copy that was promoted.
