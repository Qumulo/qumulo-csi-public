---
title: Replication
description: The three layers of replication in the Qumulo CSI driver, the Qumulo relationship, the csi-addons objects and the driver settings that join them, and what the driver does and does not do.
type: concept
areas: [replication, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 56/86 found; 4 link-only; 26 open
---

# Replication

Replication in this driver is three layers that work together.
This page tells a platform administrator or on-call SRE what each layer is and how the layers join.
For the other terms, see the [glossary](../glossary.md).

## The three layers

| Layer | What it is | Who owns it |
|---|---|---|
| Qumulo replication relationship | A copy of one directory from a source Qumulo cluster to a target Qumulo cluster | Qumulo; the driver creates and controls it |
| csi-addons objects | `VolumeReplication` and `VolumeReplicationClass` | Kubernetes, through the csi-addons sidecar |
| Driver settings | The parameters of a `VolumeReplicationClass`, the modes and the secret | The driver, which reads them on every request |

## Layer 1: the Qumulo replication relationship

- A [replication relationship](../glossary.md#replication-qumulo-csi-addons) is Qumulo's own feature.
- It copies a directory tree from a source Qumulo cluster to a target Qumulo cluster.
- The source sends changes and the target receives them.
- The target directory is read-only while the relationship is healthy.
- The relationship has its own state, which the driver reads from both Qumulo clusters.
- The [recovery point](recovery-point.md) belongs to this layer.

## Layer 2: the csi-addons objects

- [csi-addons](../glossary.md#csi-addons-csi-addons) is a set of CSI extensions with a sidecar.
- The Helm value `sidecars.csiAddons.enabled` turns the sidecar on, and it is off by default.
- The sidecar cannot start without the csi-addons CRDs and the csi-addons controller, which an administrator installs once.
- The driver starts with the flag `-enable-replication` to serve the replication calls. verify: the controller pod runs with this flag once the chart enables the sidecar.
- By default, a `VolumeReplication` object protects one volume.
- When its `VolumeReplicationClass` sets `replicationScope` to `group`, it protects a whole shared-subdirectory class with one relationship.
- It names a `VolumeReplicationClass` and a `replicationState`.
- The two values of `replicationState` are `primary` and `secondary`.
- A `VolumeReplicationClass` holds the settings shared by every volume that names it.
- The chart creates classes from the value `volumeReplicationClasses`.
- The chart refuses a class when `sidecars.csiAddons.enabled` is not true.
- The csi-addons controller turns the objects into calls on the driver's socket.
- The calls are enable, disable, promote, demote, resync and a status request.

## Layer 3: the driver settings that join them

- One class describes one direction.
- On each Kubernetes cluster, the class names the peer Qumulo cluster as the target.

### Class parameters

- The `targetServer` parameter is the peer's address, a bare host name or IPv4 address.
- The `targetApiUrl` parameter is the peer's REST endpoint.
- The chart requires `targetApiUrl` when `targetServer` is a DNS name.
- The `apiUrl` parameter is the REST endpoint of the Qumulo cluster the volumes live on.
- The chart requires `apiUrl` when a StorageClass `server` it creates is a DNS name.
- A DNS name can move between Qumulo clusters at failover, so the controller dials a fixed endpoint instead.
- The `targetBasePath` parameter is the directory on the peer that holds the replica.
- By default the replica sits at the same path on both Qumulo clusters.
- The `schedulingInterval` parameter is how often the csi-addons controller polls for status.
- The `allowNonEmptyTarget` parameter lets the peer adopt a directory that already holds data, which the first job overwrites.
- Without it, the peer refuses to authorize a relationship over a directory that holds data.
- The driver rejects a class parameter it does not know.

### Modes

- The `replicationMode` parameter is a [replication mode](../glossary.md#replication-mode-driver): `continuous`, `policy` or `policy+continuous`.
- `continuous` is the default.
- Each value maps to one Qumulo replication mode, and the driver passes it when it creates the relationship.
- The `linkSnapshotPolicy` parameter adds the volume's snapshot policy to the relationship.
- The chart refuses `linkSnapshotPolicy` with `continuous`.
- For the choice of mode, see [Choose a replication mode and the RPO it gives](../evaluate/ev9-choose-a-replication-mode-and-the.md).

### Scope

- The `replicationScope` parameter is `volume` or `group`.
- Leave it unset for the volume form.
- The value `group` protects a shared-subdirectory class as one relationship on its `basePath`.
- A per-volume `VolumeReplication` on a group class is refused.

### The secret

- The class names a Secret with `secretName`, and the csi-addons controller delivers its contents in each call.
- The driver therefore stores no credential.
- The Secret holds a token for each Qumulo cluster, keyed by the host the controller dials.
- verify: the Qumulo privileges a token needs, against the list in the chart values comments.

### Immutability

- The parameters of a `VolumeReplicationClass` cannot be changed after it exists.
- The chart refuses a Helm upgrade that edits them in place.

## What the driver does at enable

- Enable runs when a `VolumeReplication` has `replicationState` `primary` on the source side.
- The driver creates the relationship on the source Qumulo cluster.
- It authorizes the relationship on the peer, which creates the target directory.
- It then copies the volume's quota onto the replica.
- It also creates the volume's NFS export on the peer as read-only.
- A pod that reaches the replica early is refused at mount.
- A first Enable cannot check that the class names the intended peer.
- verify: the first job completes and the recovery point appears on a real Qumulo cluster pair.

## What the driver does at promote, demote and resync

These steps are the overview; failover and failback have their own pages.

### Promote

- A promote runs on the peer when its `VolumeReplication` becomes `primary`.
- A planned promote freezes the source and waits for the peer to hold what the freeze captured.
- It then makes the peer writable and sets its export read-write.
- If the source cannot be reached, the driver asks for force.

### Demote

- A demote runs when a `VolumeReplication` becomes `secondary`.
- It freezes the source so its copy cannot drift.

### Resync

- A resync runs on the old source after a promote.
- It reverses the relationship and applies the class mode again.
- It then reconnects the old source as the target.
- Before the reconnect reverts a target directory, Qumulo snapshots it.
- The driver gives that snapshot an expiry of seven days by default, set by `sidecars.csiAddons.revertSnapshotRetention`.

## What the driver does not do

- The driver does not flip a DNS record.
- The [repoint tool](../glossary.md#repoint-tool-driver) moves workloads onto the promoted copy.
- The driver does not create a PV or PVC on the peer.
- The driver does not delete the replica directory when it deletes a protected volume.
- By default the driver refuses to delete a volume that is the source of a live relationship.
- The driver does not measure the RTO.
- The driver does not stop writes to files that are already open before a planned promote.
- Stop the writers first.
- The driver holds no state between requests, so it cannot stop a second `VolumeReplication` on a group class.

## Where to go next

- [Recovery point](recovery-point.md) says how far behind a replica is.
- [Choose a replication mode and the RPO it gives](../evaluate/ev9-choose-a-replication-mode-and-the.md) picks the mode.
- [Which failover applies to you](../decisions/which-failover-applies.md) picks the procedure.
- [Chart values: classes the chart creates](../reference/chart-values-classes.md) lists the class values.
