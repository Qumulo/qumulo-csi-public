---
title: Understand what replication, recovery points and failover mean here
description: What the driver means by replication, a recovery point and a failover, and how much data each kind of failover can lose.
type: concept
areas: [replication, repoint, metrics]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 45/64 found; 19 open
---

# Understand what replication, recovery points and failover mean here

This page defines three words for a platform administrator or on-call SRE planning for the loss of the site that
holds the primary Qumulo cluster, and says how much data you can expect to lose.

## Replication

**Replication** copies a volume's directory (for a shared-subdirectory class, the whole class directory) from the Qumulo cluster it lives on to a second Qumulo cluster, the
peer. The driver uses Qumulo's own directory replication for this.

- It is off by default. The Helm value `sidecars.csiAddons.enabled` turns it on, with the csi-addons sidecar.
- The csi-addons CRDs and the csi-addons controller must already be installed on the Kubernetes cluster: without them the sidecar cannot start, and it takes the whole controller pod down with it. See [Install csi-addons for replication](../install/in11-install-csi-addons-for-replication.md).
- An install against a Kubernetes cluster that does not serve the `VolumeReplicationClass` CRD fails when the chart sets `volumeReplicationClasses`.
- It is chosen per volume, by a `VolumeReplication` object that names a `VolumeReplicationClass`. The StorageClass
  does not change. The class names the peer cluster, so on each Kubernetes cluster it points at the other site.
- A shared-subdirectory class is protected as one group: its `VolumeReplicationClass` sets `replicationScope: group`, and turning replication on for one volume of such a class is refused.
- Group protection is refused when the class directory has no NFS export at its root.
- The class names a Secret, and the driver keeps no fallback credential: a call whose Secret lacks a token for either Qumulo cluster is refused.
- The peer's token is keyed by the host of the peer's REST endpoint; the local Qumulo cluster's token may also sit under the plain `token` key. See [Create the replication Secret](dr2-create-the-replication-secret-one-token.md) and [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).
- By default the replica sits at the same path on the peer, so the path does not change on promotion. The volume handle also carries the array's API URL, which differs on the
  peer; the repoint tool substitutes it. verify: the handle fields a promoted volume changes.
- Turning replication on also prepares the replica's NFS export and quota on the peer in advance.
- The driver creates that export read-only and makes it read-write at promote, so a pod that reaches the replica early is refused at mount.
- When the peer already has a read-write export at that path that the driver did not make, turning replication on reports an error and leaves the export as it is; set it read-only on the peer and retry.

The class sets one of three modes: `continuous`, the default, sends changes as they land; `policy` sends only
the snapshots that linked snapshot policies take; `policy+continuous` sends both.

- In `continuous` mode the recovery point moves on the Qumulo cluster's own replication cycle, measured at 60 seconds on Qumulo Core 7.9.2.2, and freezing the source starts no extra job. verify: the cycle length on your Qumulo Core version, and how far behind a healthy continuous relationship runs.
- A snapshot policy is linked only when the class sets `linkSnapshotPolicy: "true"`, and the driver refuses that setting together with `continuous` mode.
- When the volume has no snapshot policy, the driver links nothing and only logs a warning. verify: that the recovery point of a `policy` relationship with no linked policy never moves. See [Create one replication class per direction](dr3-create-one-replication-class-per-direction.md).

## Recovery point

A **recovery point** is the start time of the last replication job that completed, by the Qumulo cluster's own
clock. It marks the newest complete copy of the volume that the peer holds.

- A new relationship has no recovery point until its first job completes; until then the replica is an empty
  directory. Until then a failover has nothing to restore. The driver reports a volume as protected once a relationship exists, and a missing recovery point only lowers its grade. verify: the state shown before the first job completes.
- In `policy` mode the recovery point moves in steps of the policy interval. In `continuous` mode it moves as
  jobs complete. verify: how often the recovery point moves for an idle and for a busy continuous relationship.

**Recovery point age** is how far behind the replica is. The driver exports it as
`csi_qumulo_replication_recovery_point_age_seconds`, measured on the Qumulo cluster's clock, and describes it as the RPO:
how much data a failover would lose. The series is absent until one job has completed, and the age grows with time, recomputed at each metrics scrape, while the recovery point behind it is refreshed when a
replication call runs. verify: how often the csi-addons controller makes those calls in your
installation, which bounds how stale the metric can be.

- With the Helm chart, the controller serves this metric only when `metrics.enabled` is set. See [Watch replication health and the RPO](../monitor/mo5-watch-replication-health-and-the-rpo.md).
- The series carries only the `relationship_id` and `role` labels, with no volume or claim label.
- A healthy `policy` relationship's age climbs to about `csi_qumulo_replication_policy_interval_seconds` before each step.

The driver also grades each relationship HEALTHY, DEGRADED or ERROR. HEALTHY can need, among other things, a recovery
point younger than the class's scheduling interval, but the age is not graded where the interval is unknown or a blackout
window applies, and the only caller in this release passes no class interval. An age above three intervals is ERROR. The interval
is five minutes when the class sets none. The request csi-addons uses to read status does not carry the
class's interval, so on the `VolumeReplication` object the age is reported but not graded. Alert on the
metric, not on the object's condition.

## Failover

**Failover** makes the peer's copy the writable one, so workloads can run at the second site. In csi-addons terms it
is a *promote* of the `VolumeReplication` on the peer side.

### Planned failover: the peer gets the frozen source

When both clusters answer, a promote is planned. The driver freezes the source, waits until the frozen source has
drained to the peer, checks that policy snapshots crossed, and only then makes the peer writable.

- On the planned path the driver does not promote a copy that differs from the frozen source.
- A forced promote while the source still answers is treated as planned: it still freezes and drains.
- Stop the workloads first: a frozen source drops writes it has already acknowledged, without an error.
- Each promote call waits up to about 45 seconds for the drain, then returns an error and leaves the source frozen, so neither copy is writable until a retried promote succeeds.
- If that promote is abandoned, two things lift the freeze. A promote of the frozen source side lifts it once the peer reads as a read-only target. A resync of the DR side lifts it once that side is back to secondary and reads as a read-only target, as long as the drain's freeze marker has not expired. See [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md).

### Forced failover: you lose the writes after the recovery point

When the source Qumulo cluster stays silent through the driver's retries, about 40 seconds, a planned promote fails, and the csi-addons controller (v0.15.0, as measured) calls it again at once with force, on its own.
The forced call asks the source again the same way, and if it is still silent the planned failover becomes a forced one that no one confirmed. verify: the length of outage that turns a planned failover into a forced one.

With force, the driver skips the final sync and promotes the replica as it stands; the recovery point at that moment is the data loss you
actually get.

- On a promote, *force* matters only when the peer cannot be reached; the driver still asks the peer first. On a resync, force has another meaning: it confirms that a writable copy may be overwritten.
- Expect to lose about the recovery point age at the moment the site failed. verify: on a real pair of Qumulo clusters, that
  the writes after the recovery point are the only ones missing after a forced failover.

### After failover: demote, resync and failback

- **Demote** freezes the old source so its copy cannot drift. It never makes a copy writable, deletes data or
  reverses the relationship.
- On a promoted, writable copy, demote sets only its NFS export read-only; the directory stays writable on the Qumulo cluster until a resync.
- On a `policy` relationship, demote also switches the mode to `policy+continuous`, which the status read reports as drift until the resync puts the class's mode back.
- **Resync** brings a copy back into step as the target. On a writable copy, it discards everything
  written since the recovery point, so the driver asks for force to confirm, even if nothing was written.
- Before each revert the Qumulo cluster snapshots the data it discards, and the driver gives that snapshot the expiry `sidecars.csiAddons.revertSnapshotRetention`, `168h` by default.
- Until it expires, that snapshot is the only copy of the discarded writes. See [Recover writes a resync discarded](dr18-recover-writes-a-resync-discarded-revert.md).
- After a reconnect, a resync reports ready only once that snapshot has its expiry, which takes up to 2 minutes.
- A resync that reverses the relationship needs both Qumulo clusters to answer, and fails while the peer is unreachable.
- When the peer refuses to reverse, force rebuilds the relationship from the peer and overwrites this copy. See [Fail back](dr15-fail-back.md).
- Writes an old source took after the recovery point, and that never drained, are discarded by its resync.
- Two writable copies at once is split brain, and the driver grades it ERROR only when it can read both ends.
- The status read carries no class, so the driver looks for the peer only from a source end, at the address that end reports, and only when the Secret holds a token keyed by that address.
- So after a forced failover the promoted copy's `VolumeReplication` never checks for split brain; only the old primary's side can report it.
- By default the driver refuses to delete a volume that is the source of a live relationship, and it never deletes
  the DR copy as a side effect of a PVC delete.

### Moving the workloads

Promoting a volume does not move the pods. The driver source includes a separate tool, `qumulo-csi-repoint`, which
is not published in any release: you build it from source. It changes nothing unless run with
`-dry-run=false`.

- When the StorageClass `server` is a DNS name such as `qumulo.acme.example.com`, switching sites is a DNS record
  flip and a pod restart, with no Kubernetes object change.
- With a DNS-named `server`, the `VolumeReplicationClass` must set `apiUrl` unless the StorageClass set one, or every replication call but the status read is refused.
- With a DNS-named `targetServer`, the class must set `targetApiUrl`.
- Class parameters cannot change once the class exists, so set both before you create it.
- When `server` is an IP address, the `switch` subcommand moves each claim instead: it deletes the source PVC and binds a replacement claim to the mirrored PV, and refuses while any pod still mounts the claim. See [Fail over: IP addresses](dr9-fail-over-ip-addresses-switch.md).
- `failover` and `failback` act only on mirrored pairs, so run the `mirror` subcommand before the incident to write the DR-side PV and PVC for each protected volume. See [Pre-create the DR objects with `mirror`](dr5-pre-create-the-dr-objects-with.md).
- `mirror` and `switch` need `-peer-server`, and `failover` and `failback` need `-namespace`.
- `failover` and `failback` pair both sides within one namespace of one Kubernetes cluster; with a Kubernetes cluster at each site they find no pairs at all. See [Fail over: two Kubernetes clusters](dr11-fail-over-two-kubernetes-clusters.md).
- Their steps are: quiesce the pods, promote one side, demote the other, change the DNS record and scale the pods
  back.
- They change the DNS record only when given `-route53-zone-id`, as a Route53 UPSERT through the `aws` CLI; without it they print the change and you make it yourself. See [Fail over with DNS outside Route53](dr10-fail-over-with-dns-outside-route53.md).
- By default a pod with no controller stops the command before anything is promoted; with `-allow-bare-pods` the command deletes it, and nothing recreates it.
- With `-restart-pods=false` nothing is scaled, and the command refuses to promote while any pod mounts an affected claim.
