---
title: Protect selected volumes
description: Protect chosen PVCs by creating one VolumeReplication for each, with a two-PVC example and the provisioning model each scope needs.
type: howto
areas: [replication, provisioning]
requires: ['dr2-create-the-replication-secret-one-token.md', 'dr3-create-one-replication-class-per-direction.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 29/42 found; 3 link-only; 10 open
---

# Protect selected volumes

This page is for a platform administrator and for an application team that owns the claims.
It shows how to choose which PVCs are copied to the peer Qumulo cluster.
For the terms, see the [glossary](../glossary.md).
Create the [replication Secret](dr2-create-the-replication-secret-one-token.md) and the [replication class](dr3-create-one-replication-class-per-direction.md) first.

## How protection is chosen

- Replication is opt-in: the driver protects nothing until a `VolumeReplication` asks for it.
- A [VolumeReplication](../glossary.md#volumereplication-csi-addons) names a class and one PVC.
- On a class that leaves `replicationScope` unset or sets it to `volume`, one `VolumeReplication` protects one PVC.
- On such a class, a PVC that no `VolumeReplication` names stays unprotected.
- On a class with `replicationScope: group`, the `VolumeReplication` of one PVC protects every volume under the class's `basePath`, including PVCs that no `VolumeReplication` names.
- Creating a class changes no StorageClass and protects nothing by itself.
- A `VolumeReplication` with `replicationState` `primary` on the source side makes the driver run Enable; see [Replication](../concepts/replication.md) for what Enable does.

## Which scope each provisioning model allows

| Provisioning model | Scope you can protect | What you set |
|---|---|---|
| `dedicated-export` | One PVC at a time | A `VolumeReplication` for each PVC, and the class leaves `replicationScope` unset. |
| `shared-subdirectory` | The whole class as one unit | `replicationScope: group` on the class. |

- On a `shared-subdirectory` class, Enable for a single PVC is refused with a `FailedPrecondition` error that says the volume has no NFS export of its own.
- The reason is that the only relationship possible is the one on the class's `basePath`, and driving it from one PVC would freeze every other volume in the class at a promote.
- The driver tells the two models apart by whether the volume has an NFS export of its own.
- A group is rooted at the deepest NFS export that covers the volume, which should be the export at the class's `basePath`; see [Scope](dr3-create-one-replication-class-per-direction.md#scope).
- Enable for a group is refused with a `FailedPrecondition` error when no export covers the volume.
- It is also refused when the covering export is the root export `/`.
- It is also refused when the covering export is more than two levels above the volume.
- Until every volume in the group has finished its first copy to the peer, Enable for a group returns an `Aborted` error that counts the volumes staged so far, and the csi-addons controller retries it.
- verify: that the `VolumeReplication` shows `FailedToPromote` while a group's first copy is still running.
- For the choice of layout, see [Choose a volume layout](../evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md).

## Steps

1. **Confirm the PVCs are on a `dedicated-export` class.** For Acme, the claims `orders-db` and `orders-files` in the namespace `acme-apps` come from such a class.
   If they come from a `shared-subdirectory` class, use the group form instead, or provision the volumes again from a `dedicated-export` class.
   You should now see that each PVC's StorageClass sets `provisioningModel: dedicated-export`.

2. **Confirm the class exists on this Kubernetes cluster.** The class `acme-to-dr` names the DR Qumulo cluster as the peer.
   You should now see `acme-to-dr` listed as a `VolumeReplicationClass`.

3. **Write one `VolumeReplication` for each PVC.**
   Both objects name the same class and are in the namespace of their claim.

   ```yaml
   apiVersion: replication.storage.openshift.io/v1alpha1
   kind: VolumeReplication
   metadata:
     name: orders-db-vr
     namespace: acme-apps
   spec:
     volumeReplicationClass: acme-to-dr
     replicationState: primary
     dataSource:
       kind: PersistentVolumeClaim
       name: orders-db
   ---
   apiVersion: replication.storage.openshift.io/v1alpha1
   kind: VolumeReplication
   metadata:
     name: orders-files-vr
     namespace: acme-apps
   spec:
     volumeReplicationClass: acme-to-dr
     replicationState: primary
     dataSource:
       kind: PersistentVolumeClaim
       name: orders-files
   ```

   You should now see two `VolumeReplication` objects, one for each claim, and none for any other claim.
   verify: that the `VolumeReplication` must be in the same namespace as its PVC, and that these field names match the installed csi-addons version.

4. **Apply the objects.**
   For each PVC the driver creates a replication relationship on the primary Qumulo cluster and authorizes it on the peer.
   The replica sits under the class's `targetBasePath`, or by default at the same path as the volume on the primary.
   It also creates the replica's NFS export on the peer as read-only, and copies the quota when the volume has one on the primary.
   You should now see, on the peer, a read-only export and a quota for each volume.
   If the peer's directory already holds data, Enable is refused with a `FailedPrecondition` error unless the class sets `allowNonEmptyTarget`; see [Polling and adoption](dr3-create-one-replication-class-per-direction.md#polling-and-adoption).
   If the peer already holds a writable copy at that path, Enable is refused with a `FailedPrecondition` error.
   If the peer already has a read-write export at that path that this driver did not make, Enable is refused until you set that export read-only.
   If the peer has an ancestor export and NFSv4 enabled, the export cannot be created and Enable is refused.
   verify: the export and quota on the DR Qumulo cluster for `orders-db` and `orders-files`.

5. **Wait for the first recovery point.**
   Enable does not wait for the first copy, so a volume is not protected until a recovery point exists.
   Until then the driver grades the relationship `DEGRADED` with the note "initial sync: no recovery point yet".
   With `metrics.enabled`, you should now see `csi_qumulo_replication_recovery_point_age_seconds` appear once a relationship has completed one job, and then stay low.
   Its series carry the labels `relationship_id` and `role`, not the PVC name.
   It is updated when a replication call runs, not on a timer.
   Without `schedulingInterval` on the class, the csi-addons controller asks for status only at Enable, so the metric may never appear; see [Polling and adoption](dr3-create-one-replication-class-per-direction.md#polling-and-adoption).
   verify: how long the first job takes for the Acme volumes.
   For how to read the number, see [Recovery point](../concepts/recovery-point.md).

6. **Leave every other PVC alone.**
   On a `dedicated-export` class, a claim with no `VolumeReplication` stays unprotected, and it is not copied.
   You should now see that only `orders-db` and `orders-files` have a relationship.

## Deleting a protected PVC

- By default, the driver refuses to delete a volume that is the source root of a replication relationship, and the error names the relationship.
- A volume inside a group is not refused on that account, because the group's relationship is rooted at the class's `basePath`.
- verify: that deleting a member of a group removes its copy on the peer at the next replication job.
- The reason is that deleting the source directory would end the relationship on both Qumulo clusters and leave the replica orphaned.
- To delete such a volume, disable replication first by deleting the PVC's `VolumeReplication` object, as the refusal message says.
- verify: that deleting the `VolumeReplication` makes the csi-addons controller run Disable from its finalizer.
- The delete Secret is the Secret the StorageClass names in `csi.storage.k8s.io/provisioner-secret-name`.
- The delete Secret can instead set `replicationDeletePolicy` to `disable`, which removes the relationship on both Qumulo clusters and then deletes the volume.
- For the peer token that `disable` needs, and for the `disable-orphan` value, see [One Secret for other calls](dr2-create-the-replication-secret-one-token.md#one-secret-for-other-calls).
- If the peer's end cannot be removed under `disable`, the delete is refused with a `FailedPrecondition` error and nothing is changed.
- A misspelled `replicationDeletePolicy` key in the delete Secret is ignored without an error, so the delete is refused as by default.
- Disable removes the relationship and leaves the replica directory, its export and its quota on the peer.
- When the peer's copy has been promoted and is writable, Disable removes only this side's end, and the peer's end reads `ENDED` while its copy stays writable.

## Where to go next

- [Understand what replication, recovery points and failover mean here](dr1-replication-recovery-points-failover.md)
- [Which failover applies to you](../decisions/which-failover-applies.md)
