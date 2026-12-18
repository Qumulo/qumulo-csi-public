---
title: 'Recover writes a resync discarded: the revert snapshot'
description: Find the revert snapshot that a promote or a resync left on a Qumulo cluster, keep it past its expiry if you need to, and copy back the writes it holds, as far as the driver's code allows.
type: howto
areas: [replication, provisioning, chart]
requires: ['dr12-know-what-a-forced-failover-loses.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 16/34 found; 1 link-only; 17 open
---

# Recover writes a resync discarded: the revert snapshot

This page is for an on-call SRE and a Qumulo storage administrator who must get back writes that a [resync](../glossary.md#resync-and-reconnect-csi-addons-qumulo) or a promote discarded.

The only copy of those writes is the [revert snapshot](../glossary.md#revert-snapshot-qumulo-driver), and it expires.

To tell whether anything was discarded at all, see [Know what a forced failover loses](dr12-know-what-a-forced-failover-loses.md) and [Fail back](dr15-fail-back.md).

For the terms, see the [glossary](../glossary.md).

## What the revert snapshot is

- A promote makes the target directory writable, and Qumulo first reverts it to the latest [recovery point](../glossary.md#recovery-point-qumulo-driver) [[Q28]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_make-writable.html "Qumulo: V2 replication target relationships id make writable").
- A resync reconnects a directory as the target, and Qumulo reverts it to the recovery point the same way [[Q29]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_reconnect.html "Qumulo: V2 replication target relationships id reconnect").
- Before each revert, the Qumulo cluster snapshots the directory as it was.
- The driver recognises that snapshot by a name that starts with `revert_to_`, either directly or after the snapshot's own ID and an underscore.
- It also requires that no snapshot policy took the snapshot.
- The code describes the full name as `<id>_revert_to_<recovery point>_for_<name>`. verify: what the `<recovery point>` and `<name>` parts hold on a real Qumulo cluster.
- The snapshot is on the Qumulo cluster whose directory was reverted: the old source after its resync, or the promoted Qumulo cluster after a promote.
- For a volume protected as a group, the relationship is on the class's base directory, so its revert snapshot covers every volume under it. verify: the source directory of a revert snapshot after a group resync.

## How long it is kept

- The Qumulo cluster gives a revert snapshot no expiry.
- The driver gives one, from the chart value `sidecars.csiAddons.revertSnapshotRetention`, which is `168h` by default.
- The expiry counts from when the driver sees the snapshot, not from when the Qumulo cluster took it.
- The driver looks for revert snapshots after a promote, on each poll of a resync, and, when replication is disabled, on both Qumulo clusters.
- It sets an expiry only on a revert snapshot of the volume's directory that has none, and leaves one that already has an expiry alone.
- The value `0s` tells the driver to set no expiry, so revert snapshots then stay until someone deletes them.
- A negative value stops the driver at start-up.
- After a reconnect it ran, a resync reports ready only once the revert snapshot has its expiry, or after two minutes.
- If the driver cannot list the snapshots or cannot set the expiry, it logs a warning and the resync or promote goes on.
- That revert snapshot then has no expiry until the next promote, resync or failback of the same directory, or until replication is disabled.

## Steps

1. **Confirm that writes were discarded, and where.** Writes made on the old source after the recovery point are discarded by its resync.
   You should now know which Qumulo cluster holds the revert snapshot and which volume it belongs to.

2. **Find the snapshot in the controller log.** The driver logs each expiry it sets, with the Qumulo cluster, the snapshot ID, its name and the expiry time.
   For Acme, with the chart released as `qumulo-csi-driver` in the namespace `qumulo-csi`, the controller Deployment is `qumulo-csi-driver-controller` and the driver container is `qumulo-csi-driver`:

   ```sh
   kubectl -n qumulo-csi logs deploy/qumulo-csi-driver-controller -c qumulo-csi-driver \
     | grep 'replication revert snapshot will expire'
   ```

   You should now see a line that names the snapshot ID and an expiry seven days out under the default.
   verify: with more than one controller replica, which pod's log holds the line.
   A line with `could not set an expiration on the array's replication revert snapshot` names a revert snapshot the driver left without an expiry.

3. **If the log has no line, look on the Qumulo cluster.** There is no line when the retention is `0s`, because the driver then sets no expiry.
   There is none either when the snapshot already had an expiry, when the driver could not set one, or when the resync's two-minute wait ran out first.
   The line is logged at the `info` level, the chart default for `controller.logLevel`, so a `warn` or `error` level hides it.
   The log may also have rotated.
   Ask the Qumulo storage administrator to list the snapshots of the volume's directory whose names contain `revert_to_` [[Q23]](https://docs.qumulo.com/administrator-guide/snapshots/managing-snapshots.html "Qumulo: Managing snapshots").
   verify: how a Qumulo cluster lists the snapshots of one directory, with each one's name and expiry.

4. **Keep it longer if you need to.** The driver does not change an expiry that is already set.
   The Qumulo storage administrator can set a later expiry on the snapshot [[Q23]](https://docs.qumulo.com/administrator-guide/snapshots/managing-snapshots.html "Qumulo: Managing snapshots").
   You should now have the time you need before the snapshot is removed.
   verify: setting an expiry on an existing snapshot on a real Qumulo cluster.

5. **Read the files on the Qumulo cluster, if that is enough.** Qumulo describes recovering files from a snapshot [[Q25]](https://docs.qumulo.com/administrator-guide/snapshots/recovering-files.html "Qumulo: Recovering files").
   The driver reads a snapshot's data to measure it and to copy the whole snapshot into a new volume, as in steps 6 and 7.
   It has no step that copies chosen files out of a snapshot.
   verify: the steps to copy files out of a revert snapshot on a real Qumulo cluster.

6. **Or import the snapshot into Kubernetes.** Write a `VolumeSnapshotContent` for driver `csi.qumulo.com` whose snapshot handle is `<server>#<api-url>#<snapshot id>` [[K16]](https://github.com/kubernetes-csi/docs/blob/7bee245f4e44000c3d374e334fbbe83b274550db/book/src/snapshot-restore-feature.md "GitHub: Snapshot restore feature").
   Leave the middle field empty when the REST endpoint is `https://<server>:8000`, for example `qumulo-a.acme.example.com##53580`.
   With the middle field empty, the driver dials the first field on port 8000, so use the Qumulo cluster's own name, not a DNS name that moves at failover.
   Set `deletionPolicy: Retain`.
   The driver answers for an imported snapshot unless a snapshot policy took it.
   It refuses to delete a snapshot whose name is not in its own form, or whose source directory is not one of its volumes, unless the deletion Secret sets `allowForeignSnapshotDelete`.
   verify: the `VolumeSnapshot` bound to that content reports ready to use.

7. **Restore it into a new claim.** Create a PVC with the `VolumeSnapshot` as its data source, through a StorageClass whose `server` and REST endpoint are the ones in the handle.
   The claim must be at least as large as the snapshot's data.
   A restore is capped at 50,000 entries and 2 TiB.
   The driver checks the size and both caps before it copies, and the copy also stops at either cap.
   If the driver cannot measure the snapshot's data, it logs a warning and restores without the size checks before the copy.
   The driver restores a snapshot only of one of its volumes or of a directory under the class's own store root.
   When the snapshot's source directory no longer exists, for example a volume deleted since the failover, the driver judges the snapshot by its name instead.
   A revert snapshot's name is not in the driver's own form, so that restore fails with `FailedPrecondition` unless the StorageClass sets `allowForeignSnapshotRestore: "true"`.
   verify: a restore from a revert snapshot binds, and holds the files written before the revert.

8. **Copy back what you need, then clean up.** Mount the restored claim beside the live one and copy the files your application needs.
   Delete the restored claim and the imported objects when you are done.
   The revert snapshot is removed on its own only if it has an expiry, and it has none under `0s` or after a failed or missed stamp.
   Ask the Qumulo storage administrator to check its expiry, and to set one or delete the snapshot if it has none [[Q23]](https://docs.qumulo.com/administrator-guide/snapshots/managing-snapshots.html "Qumulo: Managing snapshots").
   verify: the application accepts the copied files.

## Where to go next

- [Use snapshots during and after a failover](dr17-use-snapshots-during-and-after-a.md) answers the other snapshot questions.
- [Failover versus failback](../concepts/failover-versus-failback.md#the-revert-snapshot) explains when a revert happens.
- [Chart values: controller and sidecars](../reference/chart-values-controller.md) lists `sidecars.csiAddons.revertSnapshotRetention`.
