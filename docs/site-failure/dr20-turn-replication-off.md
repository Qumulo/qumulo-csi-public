---
title: 'Turn replication off'
description: Take replication out in the order the chart requires, the VolumeReplication objects, the chart values, the classes and csi-addons, what the driver leaves on the peer Qumulo cluster, and what each replicationDeletePolicy value does when a protected volume is deleted.
type: howto
areas: [replication, chart]
requires: ['dr4-protect-selected-volumes.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 43/74 found; 3 link-only; 26 open; 2 unchecked
---

# Turn replication off

This page is for a platform administrator who no longer wants volumes copied to the [peer](../glossary.md#peer-driver) Qumulo cluster.

The order matters, because removing a CRD that the Helm release uses wedges the release.

The page ends with what the driver does when you delete a protected volume, and with the part it leaves to you, the replica on the peer.

For the terms, see the [glossary](../glossary.md).

## What the driver removes and what stays

- When the peer's copy is a read-only replica, [Disable](../glossary.md#enable-and-disable-csi-addons) removes both ends of the relationship.
- When the peer's copy was promoted and is writable, Disable on the old source removes only that side's end; see the next section.
- Disable deletes no volume directory on either Qumulo cluster.
- Disable gives each revert snapshot of the replicated directory that has no expiry one from `sidecars.csiAddons.revertSnapshotRetention`, on both Qumulo clusters; see [Recover writes a resync discarded](dr18-recover-writes-a-resync-discarded-revert.md).
- The replica directory, its export and its quota stay on the peer.
- The driver never deletes the replica as a side effect of deleting a volume.
- For the export and marker snapshot that Disable also touches, see [Re-protect after a plain Disable](dr19-re-protect-after-a-plain-disable.md).

## If the peer holds the live copy

- Disable on an old source whose peer holds the writable copy removes only that side's end.
- The peer's end then reads `ENDED` and its copy stays writable.
- That is the case after a failover that has not been failed back.
- Disable run from the side that holds the promoted copy removes both ends, because that side's end is the target end.
- A frozen old source stays frozen: when the peer holds the writable copy, Disable keeps the freeze, so that the source does not become a second writable copy.
- The controller log then warns that the freeze is kept, and says that if the directory stays read-only, you resync that side or re-enable and promote it.
- verify: whether deleting the relationship lifts the freeze on the old source's directory.
- If you want both sides off, fail back first; see [Fail back](dr15-fail-back.md).

## Steps

1. **Check which copy is live.** For Acme, the objects are in `acme-apps`.

   ```sh
   kubectl -n acme-apps get volumereplication
   ```

   You should now see the `VolumeReplication` of the side your workloads use as `Primary`.

   verify: the columns that `kubectl` prints for a `VolumeReplication`.

   If the primary side's object is `Primary`, the peer holds a read-only replica, and steps 2 to 8 apply as written.

   If the DR side's object is `Primary`, the peer holds the live, promoted copy, and your workloads may use the mirrored claim.

   In that case, fail back first with [Fail back](dr15-fail-back.md), and run step 1 again.

   If you keep the DR side as the only copy instead, skip steps 6 and 7, because the mirrored claim and the peer directory hold the live data.

2. **Delete the VolumeReplication objects.** The chart README puts this first, before any chart change.

   ```sh
   kubectl -n acme-apps delete volumereplication orders-db-vr orders-db-dr-vr
   ```

   You should now see no `VolumeReplication` left in the namespace.

   verify: that deleting a [VolumeReplication](../glossary.md#volumereplication-csi-addons) is what makes csi-addons call Disable.

   The controller log carries the line `relationship removed on both arrays` for the Disable that removed both ends.

   verify: the Qumulo side shows the relationship gone on both Qumulo clusters.

   If the peer does not answer, Disable on a side whose end is the source fails with `Unavailable`, and the next attempt runs once the peer answers.

   If the peer does not answer, Disable on a side whose end is the target removes only that end, and the peer's source end reads `ENDED` when it returns.

   verify: that a `VolumeReplication` whose Disable fails stays in Terminating until a later attempt succeeds.

   If the peer answers but holds no end of the relationship, Disable is refused with `InvalidArgument`, and the message names the class parameters in lower case, `targetbasepath` and `targetserver`.

   Correct the class before step 4 deletes it; the next attempt then removes both ends.

3. **Upgrade the chart with replication off.** Put these values in your values file, and set the three together.

   ```yaml
   volumeReplicationClasses: []
   sidecars:
     csiAddons:
       enabled: false
   allowClassRemoval: true
   ```

   ```sh
   helm upgrade qumulo-csi <chart> -n qumulo-csi -f values.yaml
   ```

   You should now see the upgrade succeed, and the csi-addons sidecar gone from the controller pod.

   Without `allowClassRemoval`, the chart refuses an upgrade that renders fewer classes than the release manages.

   With the sidecar off, the chart refuses any remaining `volumeReplicationClasses` entry.

   For the values, see [Chart values: classes the chart creates](../reference/chart-values-classes.md).

   verify: the container list of the controller pod after the upgrade.

   After the upgrade, set `allowClassRemoval` back to `false`, because it also turns off the check for StorageClasses and VolumeSnapshotClasses.

4. **Delete the VolumeReplicationClass objects with kubectl.** The chart leaves them in place, because each carries the annotation `helm.sh/resource-policy: keep`.

   ```sh
   kubectl delete volumereplicationclass acme-to-dr acme-to-primary
   ```

   You should now see neither class in `kubectl get volumereplicationclass`.

5. **Remove csi-addons only now.** Uninstall csi-addons or its CRDs only after step 4.

   If a class that the release uses loses its CRD first, Helm can no longer read the release's manifest, and every upgrade and rollback fails.

   verify: how csi-addons was installed on your Kubernetes cluster, and the matching uninstall.

6. **Remove the mirrored PV and PVC.** This step applies only if you ran the repoint tool's `mirror`, which wrote them for the DR side; the chart steps do not remove them.

   The mirrored PV's reclaim policy is Retain, whatever the source PV used, so deleting the claim leaves the PV, and you delete it separately.

   ```sh
   kubectl -n acme-apps delete pvc <mirrored-claim>
   kubectl delete pv <mirrored-pv>
   ```

   verify: that deleting the mirrored claim and its PV leaves the replica directory on the peer Qumulo cluster.

7. **Remove the replica on the peer by hand.** The driver does not delete the replica directory, its export or its quota.

   Disable can also leave a marker snapshot whose name begins `csi-unpromoted-` on the replica's root, which expires after 30 days; see [Re-protect after a plain Disable](dr19-re-protect-after-a-plain-disable.md).

   verify: whether the deleted directory's space stays held until that marker snapshot is deleted or expires.

   verify: the Qumulo steps that remove the replica's export, quota and directory on the peer Qumulo cluster.

8. **Confirm the series are gone.** When the driver removes a relationship, it retires that relationship's series.

   You should now see no `csi_qumulo_replication_recovery_point_age_seconds` series for the relationship; see [Metrics](../reference/metrics.md).

   verify: what `csi_qumulo_volume_replication_protected` reads for the volume after the delete, and whether `QumuloCSIVolumeUnprotected` fires.

## If you also delete the volume

- The driver reads `replicationDeletePolicy` from the StorageClass's delete Secret, because the CSI delete request carries no parameters map.
- The delete Secret is the Secret the StorageClass names in `csi.storage.k8s.io/provisioner-secret-name`.
- The Secret also holds the peer's token, under the key named after the host the driver dials for the peer; see [One Secret for other calls](dr2-create-the-replication-secret-one-token.md#one-secret-for-other-calls).
- The value `refuse` is the default.
- With `refuse`, the driver refuses to delete a volume that is the source of a relationship, and the error names the relationship.
- The value `disable` removes the relationship on both Qumulo clusters, peer end first, and then deletes the source volume only.
- With `disable`, a peer that cannot be reached, or that has no token in the Secret, refuses the delete before anything is removed.
- The value `disable-orphan` does the same even when the peer's end cannot be removed.
- With `disable-orphan`, the peer keeps an `ENDED` end, the replica directory, its export and its quota, and the log names what was left where.
- Any other value is rejected.
- A misspelled `replicationDeletePolicy` key is ignored without an error, so the delete is refused as with `refuse`.
- A volume whose directory holds another replicated directory below it is refused whatever the policy says.
- A volume that is itself a replica is refused whatever the policy says.
- A stale source is refused whatever the policy says, which is an old source whose peer answers that its end was promoted.

## Where to go next

- [Re-protect after a plain Disable](dr19-re-protect-after-a-plain-disable.md) if you change your mind.
- [Protect selected volumes](dr4-protect-selected-volumes.md) covers deleting a protected claim.
