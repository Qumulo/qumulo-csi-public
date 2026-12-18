---
title: 'Confirm everything is back to normal'
description: The final checklist after a failback with the repoint tool, which side is primary, which way replication runs, how old the recovery point is, whether the volumes are protected, and whether the claims, owners and pods are where they were.
type: howto
areas: [replication, repoint, metrics]
requires: ['dr15-fail-back.md', 'dr6-confirm-protection-is-working.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 39/67 found; 28 open
---

# Confirm everything is back to normal

This page is for a platform administrator or on-call SRE who has run [Fail back](dr15-fail-back.md) and wants to close the incident.

It is the checklist that matches the one for [Confirm protection is working](dr6-confirm-protection-is-working.md), run after the workloads have moved home.

It covers a failback by the repoint tool for a DNS-named class in one namespace.

For the terms, see the [glossary](../glossary.md).

## What normal means here

- The original side's `VolumeReplication` is `Primary` and finished.
- The mirrored side's `VolumeReplication` is `Secondary` and finished.
- Replication copies from the [primary](../glossary.md#primary-and-secondary-csi-addons-qumulo) to the secondary.
- The volume has a recent [recovery point](../glossary.md#recovery-point-qumulo-driver).
- The claims are bound and the pods run.
- No owner is left scaled down by the repoint tool.

## Steps

1. **Read both VolumeReplication objects.** For Acme, the original side is `orders-db-vr` and the mirrored side is `orders-db-dr-vr`, both in `acme-apps`.

   ```sh
   for vr in orders-db-vr orders-db-dr-vr; do
     kubectl -n acme-apps get volumereplication $vr \
       -o jsonpath='{.metadata.name} {.status.state}{"\n"}{range .status.conditions[*]}{.type}={.status}{"\n"}{end}'
   done
   ```

   You should now see `Primary` with `Completed=True` for `orders-db-vr`.

   You should now see `Secondary` with `Completed=True` for `orders-db-dr-vr`.

   You should now see no `Degraded=True` and no `Resyncing=True` on either.

   The mirrored side reads `Secondary` while its resync is still rewinding the copy, and `Completed` stays false until it finishes.

2. **Confirm the direction.** The `Primary` object is the side that holds the writable copy, so replication runs from the original Qumulo cluster to the peer once the peer's object reads `Secondary` with `Completed=True`.

   You should now see the original side as `Primary` in step 1.

   The `VolumeReplication` object alone does not prove that the relationship exists on the Qumulo clusters.

   The driver's metric description says csi-addons v0.15.0 leaves a `Completed` primary reading healthy after the relationship is removed on the Qumulo clusters; step 4 checks that.

   verify: on the Qumulo clusters, that the original Qumulo cluster holds the source end of the relationship and the peer holds the target end.

3. **Check the recovery point age.** Read `csi_qumulo_replication_recovery_point_age_seconds` as in [Confirm protection is working](dr6-confirm-protection-is-working.md).

   The driver exports one series for each end of the relationship that the controller has read, with the `role` label `source` or `target`.

   You should now see each series for the relationship with an age below your RPO target.

   The series is absent until the relationship has completed one job.

   A reprotect that reverses the relationship keeps its ID, so the series keeps its `relationship_id`.

   A reprotect whose reverse the peer refused, run with force, rebuilds the relationship from the peer with a new ID.

4. **Check the protected series and the alert.** Read `csi_qumulo_volume_replication_protected` for each volume, and the alert `QumuloCSIVolumeUnprotected`.

   You should now see a 1 for each protected volume.

   The chart value `metrics.enabled` is `false` by default, and so is `metrics.prometheusRule.enabled`; see [Set up alerts](../monitor/mo4-set-up-alerts.md).

   The chart renders the alert rule only when the `monitoring.coreos.com/v1` API is present, or `metrics.forceEnable` is set.

   Without the rule, no firing alert proves nothing, so read the value of the series itself.

   The alert's rule has `for: 10m`, so a volume that reads 0 shows a pending alert before the alert fires.

5. **Check the claims.**

   ```sh
   kubectl -n acme-apps get pvc orders-db orders-db-dr
   ```

   You should now see `Bound` for both claims.

6. **Check the owners and the pods.** The repoint tool writes an owner's replica count to the annotation `csi.qumulo.com/repoint-quiesced-replicas` in the same patch that scales the owner to 0.

   It scales the owner back and removes the annotation in one patch.

   The owners it scales are Deployments, StatefulSets and ReplicaSets; a Deployment's ReplicaSet is scaled through its Deployment.

   ```sh
   kubectl -n acme-apps get deployments,statefulsets,replicasets -o jsonpath='{range .items[*]}{.kind}/{.metadata.name} {.spec.replicas} {.metadata.annotations.csi\.qumulo\.com/repoint-quiesced-replicas}{"\n"}{end}'
   kubectl -n acme-apps get pods
   ```

   You should now see each owner at its count from before the failover, with no annotation value after it.

   An owner still at 0 with the annotation is one whose scale-back failed; the failback output says `# WARNING: scaling` for it, and the run ends with an error that names it.

   You should now see `Running` for each application pod.

   A bare pod that the tool deleted is not recreated; apply its manifest yourself, as [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md) describes.

7. **Check that the pods use the original Qumulo cluster.** A pod's NFS mount is made when the pod starts, from the PV's server name, and a live mount never follows a DNS change.

   With a Route53 zone, the failback output shows a line such as `# 3/4 DNS: qumulo.acme.example.com -> 203.0.113.10 (TTL 60s)`, and the tool changes the record and waits one TTL before it scales the owners back.

   Without a Route53 hosted zone ID, the output shows `# 3/4 DNS: point ... yourself`, and the tool changes nothing and does not wait.

   On that path the tool scales the owners back straight away, so the pods may have mounted the peer before you changed the record.

   In that case, change the record, wait one TTL, and delete the application pods so that their owners recreate them.

   Then read the server address of each pod's mount.

   ```sh
   kubectl -n acme-apps exec <pod> -- grep qumulo.acme.example.com /proc/mounts
   ```

   You should now see the address of the original Qumulo cluster in the mount's `addr=` option.

   verify: that the `addr=` option in the pod's `/proc/mounts` shows the address the DNS name resolved to on the node when the pod started.

8. **Note what the peer discarded.** The peer's resync reverts its copy to the recovery point, and the Qumulo cluster takes a revert snapshot first.

   The driver sets an expiry on that snapshot from the chart value `sidecars.csiAddons.revertSnapshotRetention`, which is `168h` by default.

   You should now know until when you can copy back writes made on the peer; see [Recover writes a resync discarded](dr18-recover-writes-a-resync-discarded-revert.md).

   The expiry is counted from when the driver stamps the snapshot, not from the revert.

   The controller's driver log says "replication revert snapshot will expire", with the snapshot's `name` and its `expiration`.

   The snapshot's name has the form `<id>_revert_to_<recovery point>_for_<name>`.

   Stamping is best effort: a snapshot that does not appear within the driver's two-minute wait is stamped at the next promote or resync of the volume, or when replication is disabled.

   With a retention of `0s`, the driver sets no expiry, and the snapshot is kept until you delete it.

   The failback's promote of the original side also reverts it to its recovery point, and the driver gives that revert snapshot the same expiry.

   verify: the revert snapshot of the peer's directory exists and carries an expiry, and whether the original Qumulo cluster holds one from the promote.

## If a line does not match

- A mirrored side that stays `Degraded` or `Resyncing` has not finished the reprotect; see [Fail back](dr15-fail-back.md).
- A recovery point age that is absent or too high is read as in [Confirm protection is working](dr6-confirm-protection-is-working.md).
- An owner left at 0 with the annotation: scale it back by hand to the count in `csi.qumulo.com/repoint-quiesced-replicas` and remove the annotation, or run the command again, which restores it.
- A pod that mounts the peer: point the record at the original Qumulo cluster, wait one TTL, and delete the pod.
- A run that stopped part way is covered by [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md).
- A volume that is no longer protected at all is covered by [Re-protect after a plain Disable](dr19-re-protect-after-a-plain-disable.md).

## Where to go next

- [Turn replication off](dr20-turn-replication-off.md) if you no longer want the volumes protected.
- [Rehearse a failover](dr7-rehearse-a-failover-dr-drill.md) to practise the whole cycle.
