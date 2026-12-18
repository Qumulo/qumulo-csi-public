---
title: 'Use snapshots during and after a failover'
description: Which snapshots you can take and restore while a protected volume is failed over, where each kind of snapshot lives, whether the snapshot schedule follows the volume, and what the revert snapshot is.
type: howto
areas: [provisioning, replication]
requires: ['dr4-protect-selected-volumes.md', 'dr5-pre-create-the-dr-objects-with.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 40/51 found; 1 link-only; 10 open
---

# Use snapshots during and after a failover

This page is for a platform administrator or an application team that takes [snapshots](../glossary.md#snapshot-qumulo-kubernetes) of protected volumes.

It answers what works while a volume is failed over to the [peer](../glossary.md#peer-driver) Qumulo cluster, and what changes after failback.

For what a [failover](../glossary.md#failover-qumulo-csi-addons-driver) does at each layer, see [Failover versus failback](../concepts/failover-versus-failback.md).

For the terms, see the [glossary](../glossary.md).

## Answers

In this table, the original Qumulo cluster is the one the volume was provisioned on, and the promoted Qumulo cluster is the peer that holds the writable copy after the failover.

| Question | Answer from the driver |
|---|---|
| Can I restore a snapshot taken on the original Qumulo cluster after failing over? | Only on the original Qumulo cluster. The driver restores a snapshot only through a StorageClass whose `server` and REST endpoint are the ones the snapshot's ID records, and refuses any other class with the words "a snapshot can only be restored on its own cluster". |
| Where does such a restore put the new volume? | On the Qumulo cluster the class reaches, which is the original one, because the driver does not copy between Qumulo clusters. verify: a restore through the original class fails while the original Qumulo cluster is down. |
| Can I snapshot the original claim after a DNS failover? | No, when its class set `apiUrl`, as the chart requires for a DNS name. Its volume handle then still carries the original Qumulo cluster's REST endpoint, so the snapshot is attempted there. verify: the snapshot fails while the original Qumulo cluster does not answer. When it answers, the driver refuses a snapshot of a directory that is the read-only replica of a relationship. It also refuses a snapshot of a source whose peer holds the promoted, writable copy, and the refusal says to re-point the PersistentVolume to the peer. |
| Can I take new snapshots on the promoted Qumulo cluster? | Yes, of a claim whose PV names the promoted Qumulo cluster, such as the [mirrored PV](../glossary.md#mirrored-pv-driver). The driver does not refuse a snapshot of a promoted, writable copy. verify: a `VolumeSnapshot` of the mirrored claim becomes ready to use after the promote. |
| Where can I restore a snapshot taken on the promoted Qumulo cluster? | Only through a StorageClass whose `server` and REST endpoint name the promoted Qumulo cluster, by the same rule as the first row. verify: which StorageClass on your Kubernetes cluster names the promoted Qumulo cluster. |
| Do `VolumeSnapshot` snapshots replicate to the peer? | No. The driver takes each one as a plain Qumulo snapshot of the volume's directory, not through a [snapshot policy](../glossary.md#snapshot-policy-qumulo). It links only the volume's snapshot policy to a relationship. verify: a `VolumeSnapshot` taken on the original Qumulo cluster does not appear on the peer. |
| Do scheduled snapshots replicate? | Only when the [`VolumeReplicationClass`](../glossary.md#volumereplicationclass-csi-addons-driver) sets `linkSnapshotPolicy`. The driver then links the volume's policy `csi-<volume>` to the relationship when it creates it. verify: policy snapshots appear on the peer Qumulo cluster. |
| Which replication modes allow that? | `policy` and `policy+continuous`. The driver refuses `linkSnapshotPolicy` with `continuous`, because a continuous relationship carries no policy snapshots. `continuous` is the default [replication mode](../glossary.md#replication-mode-driver). |
| What if the volume has no snapshot policy? | The driver logs a warning and replicates data only. |
| Does the snapshot schedule run on the promoted Qumulo cluster? | Not after the promote alone. The driver creates a volume's policy when it provisions the volume, from the StorageClass `snapshotSchedule`, and its promote creates none. |
| When does the schedule reach the promoted Qumulo cluster? | At the [resync](../glossary.md#resync-and-reconnect-csi-addons-qumulo) of the original side, and only when the class sets `linkSnapshotPolicy`. The driver then links `csi-<volume>` on the promoted side, and creates it there from the original's schedule when it does not exist. verify: the policy and its schedule on the promoted Qumulo cluster after the resync. |
| Does a forced resync that rebuilds the relationship link the policy? | No. When the peer refuses the reverse and force rebuilds the relationship, the new relationship is created with no policy link. |
| When is the policy linked again? | The driver links `csi-<volume>` only when it creates a relationship or when a resync reverses one, and only when the class sets `linkSnapshotPolicy`. verify: whether a rebuilt relationship in `policy` mode replicates anything before a policy is linked, and how to link `csi-<volume>` to it by hand on the Qumulo cluster. |
| Does the schedule stop on the original Qumulo cluster? | The driver deletes a volume's policy only when it deletes the volume, so promote, demote, resync and Disable leave it in place. verify: whether that policy keeps taking snapshots of the original directory while it is a replica. |
| What is the [revert snapshot](../glossary.md#revert-snapshot-qumulo-driver)? | The snapshot the Qumulo cluster takes of a target directory before a promote or a resync reverts it to the recovery point. It is the only copy of what the revert discarded, so the driver keeps it rather than deleting it. See [Recover writes a resync discarded](dr18-recover-writes-a-resync-discarded-revert.md). |

## Before you start

- Snapshot support is off by default; the chart value `sidecars.snapshotter.enabled` turns it on, as [Chart values: controller and sidecars](../reference/chart-values-controller.md) lists.
- The chart creates no `VolumeSnapshotClass` by default, because `volumeSnapshotClasses` is empty.
- Each entry under `volumeSnapshotClasses` needs a `name` and a `secretName`, the Secret that holds the token for the Qumulo cluster whose volumes the class snapshots.
- The chart refuses a `volumeSnapshotClasses` entry while `sidecars.snapshotter.enabled` is off.
- The Kubernetes cluster needs the snapshot CRDs and the snapshot controller installed first [[K16]](https://github.com/kubernetes-csi/docs/blob/7bee245f4e44000c3d374e334fbbe83b274550db/book/src/snapshot-restore-feature.md "GitHub: Snapshot restore feature").
- A snapshot of a protected source is checked against the peer first: the driver asks the peer whether it holds the promoted copy.
- For that, the Secret that the `VolumeSnapshotClass` names must hold a token for the peer Qumulo cluster, under the key that step 2 names.
- A peer token that may not read replication relationships gets the snapshot refused with `FailedPrecondition`, and the message asks for `PRIVILEGE_REPLICATION_SOURCE_READ` and `PRIVILEGE_REPLICATION_TARGET_READ`.
- The driver parses `targetServer` and `targetApiUrl` in the snapshot Secret even for a volume that is not replicated.
- A `targetServer` that holds a DNS name with no `targetApiUrl` beside it gets every snapshot through that class refused with `InvalidArgument`.
- A `targetApiUrl` that is not an `https://` URL gets every snapshot through that class refused with `InvalidArgument`.
- Without that token, the snapshot is refused and nothing is changed.
- While the peer does not answer, the snapshot is not taken, and the driver answers that the peer is unreachable.
- verify: csi-snapshotter retries a snapshot that the driver answered with unreachable, and the `VolumeSnapshot` becomes ready once the peer answers.

## Steps

1. **Confirm snapshot support.** List the snapshot classes:

   ```sh
   kubectl get volumesnapshotclass
   ```

   You should now see each class you added under `volumeSnapshotClasses`, with the driver `csi.qumulo.com`.

2. **Give the snapshot Secret the peer's token, before an incident.** For Acme, the source is `qumulo-a.acme.example.com` and the peer is `qumulo-b.acme.example.com`.
   The driver reads the peer token only from the key named after the host it dials.
   Without that key, it refuses every snapshot of a protected source.
   - When the Secret has a `targetApiUrl` key, such as `https://qumulo-b.acme.example.com:8000`, key the token by that URL's host, `qumulo-b.acme.example.com`.
   - When the Secret has only a `targetServer` key, which must then be an IP address, the driver dials `https://<targetServer>:8000`, so key the token by that address.
   - When the Secret has neither key, the driver dials the target address the relationship recorded, which may be an IP address such as `192.0.2.20`, so key the token by exactly that address.
   - When the relationship records no peer address, the snapshot is refused until the Secret sets `targetServer`.
   These are the rules expand and delete follow too; see [One Secret for other calls](dr2-create-the-replication-secret-one-token.md#one-secret-for-other-calls).
   verify: a `VolumeSnapshot` of a protected claim in the namespace `acme-apps` becomes ready to use.

3. **After a failover, stop snapshots of the original claims.** A backup tool that snapshots every claim is refused on the original claims while the original Qumulo cluster answers.
   verify: the refusal text appears in the `VolumeSnapshot` status of an original claim after a DNS failover.

4. **Snapshot the promoted copy instead.** Take the `VolumeSnapshot` of the mirrored claim, such as `orders-db-dr` in `acme-apps`, or of the claim that `qumulo-csi-repoint switch` created.
   For how those claims come to exist, see [Pre-create the DR objects with `mirror`](dr5-pre-create-the-dr-objects-with.md) and [Fail over with IP addresses](dr9-fail-over-ip-addresses-switch.md).
   verify: the `VolumeSnapshot` of the mirrored claim reports ready to use.

5. **Keep the original snapshots where they are.** Do not import them on the promoted Qumulo cluster; their IDs name the original Qumulo cluster, and a class that names another one is refused.
   You should now see each original `VolumeSnapshot` still bound to its content.
   verify: a `VolumeSnapshot` taken on the original Qumulo cluster before the failover restores through the original class after failback.

6. **Restore only through a class that names the snapshot's own Qumulo cluster.** The controller creates the restored volume through the REST endpoint in the class's `apiUrl` when it is set.
   A pod mounts the volume by the class's `server` name.
   verify: after the DNS record points at the promoted Qumulo cluster, a volume restored through a DNS-named class whose `apiUrl` names the original Qumulo cluster cannot be mounted.

7. **After the original side's resync, check the schedule.** If the class sets `linkSnapshotPolicy`, the policy `csi-<volume>` is linked on the promoted side, unless the resync rebuilt the relationship with force, which links nothing.
   verify: the policy's schedule on the promoted Qumulo cluster matches the StorageClass `snapshotSchedule`.

8. **Look for revert snapshots.** Every promote and every resync can leave one on the copy it reverts [[Q28]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_make-writable.html "Qumulo: V2 replication target relationships id make writable") [[Q29]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_reconnect.html "Qumulo: V2 replication target relationships id reconnect").
   The driver gives each one an expiry from the chart value `sidecars.csiAddons.revertSnapshotRetention`, which is `168h` by default.
   The expiry counts from when the driver stamps the snapshot.
   The value `0s` sets no expiry.
   Follow [Recover writes a resync discarded](dr18-recover-writes-a-resync-discarded-revert.md) before that expiry if anything was written on the copy that was reverted.

## Where to go next

- [Fail back](dr15-fail-back.md) moves the workloads home.
- [Know what a forced failover loses](dr12-know-what-a-forced-failover-loses.md) says which writes a forced failover leaves behind.
- [StorageClass parameters](../reference/storageclass-parameters.md) lists `snapshotSchedule`.
- [Supported features and limits](../reference/supported-features-and-limits.md#expansion-snapshots-and-clones) lists what snapshots and restores accept.
