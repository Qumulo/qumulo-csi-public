---
title: Failover versus failback
description: What failover and failback each do in the Qumulo CSI driver, layer by layer, which copy is writable afterwards, what a forced or planned failover loses, what resync and the revert snapshot are, and how failback differs.
type: concept
areas: [replication, repoint]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 59/80 found; 1 link-only; 20 open
---

# Failover versus failback

Failover moves the writable copy of a protected volume to the peer Qumulo cluster.
Failback moves it back to the Qumulo cluster it started on.
This page tells a platform administrator or on-call SRE what each one does at every layer and what each can lose.
For the other terms, see the [glossary](../glossary.md).
For which procedure moves your workloads, see [Which failover applies to you](../decisions/which-failover-applies.md).

## Four layers, one word

The word [failover](../glossary.md#failover-qumulo-csi-addons-driver) has four meanings, one at each layer.

| Layer | What it does |
|---|---|
| Qumulo make-target-writable | Reverts the target directory to the latest recovery point, disconnects the relationship and makes the directory writable [[Q28]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_make-writable.html "Qumulo: V2 replication target relationships id make writable") |
| The driver's promote | Freezes the source, drains it and then calls make-target-writable on the peer |
| csi-addons promote, demote and resync | Requests that a `VolumeReplication` object sends when its `replicationState` changes |
| `qumulo-csi-repoint failover` | Stops the pods, sets the `replicationState` of both objects, flips the DNS record and waits one TTL only in a Route53 zone, and starts the pods again |

A failover starts when a person or the [repoint tool](../glossary.md#repoint-tool-driver) sets a `VolumeReplication` to `primary`.

## What failover changes

- Before a failover, the source is writable and the target on the peer is read-only.
- After a failover, the copy on the peer is writable.
- The relationship is disconnected, so no changes flow in either direction.
- After a planned failover the old source stays frozen.
- The driver's promote sets the peer's export for the volume to read-write.
- If the peer has no quota for the volume, the promote copies the source's quota when the source answers.
- The driver does not report a promote as done until the Qumulo cluster reports the target writable.

## The driver's promote

The promote runs on the peer side, when its `VolumeReplication` becomes `primary`.
It asks the source Qumulo cluster first, whether or not the request carries [force](../glossary.md#force-csi-addons-driver).
If the source does not answer, the driver asks again, with a growing wait, until the promote's time budget runs out.

### Planned: the source answers

- The driver [freezes](../glossary.md#freeze-driver) the source, so the source directory becomes read-only.
- It takes a marker snapshot of the frozen tree on the source.
- The [drain](../glossary.md#drain-driver) waits until Qumulo reports no difference between that marker and the last snapshot that is fully on the target.
- The drain also waits until the source's policy snapshots have crossed to the target.
- A `policy` relationship is switched to `policy+continuous` for the drain, so the frozen tree is sent without waiting for the next policy run.
- Only then does the driver make the peer writable.
- When the source answers, the driver freezes and drains it even if the request carries force.
- If the drain does not finish in time, the promote returns an error that is retried, and the source stays frozen.

### Forced: the source does not answer

- Without force, the driver refuses the promote and says that a planned promote needs the source.
- The csi-addons controller then sends the promote again with force. verify: the csi-addons controller re-sends a refused promote with force when the source Qumulo cluster is powered off.
- With force and the source still not answering, the driver skips the freeze and the drain and makes the peer writable at its latest recovery point [[Q28]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_make-writable.html "Qumulo: V2 replication target relationships id make writable").
- It logs that the recovery point is the achieved RPO.

### Refusals

- The driver refuses a promote, forced or not, when the peer answers but holds no end of the relationship the class describes.
- It refuses to promote an old source whose peer is already writable, and says to set that side to `secondary` and resync.

## What each kind of failover can lose

| | Planned | Forced |
|---|---|---|
| Source | Answers | Does not answer |
| Freeze and drain | Yes | No |
| Writes that can be lost | Appends the frozen source dropped | Every write made on the source after the recovery point |

- A planned failover is meant to lose nothing that the freeze captured.
- A frozen source drops appends it has already acknowledged, without an error. verify: an append to an open file on a frozen source is acknowledged and then missing from the promoted copy.
- The driver does not stop writers before a planned promote, so stop them first.
- The repoint tool scales the owners of those pods to zero before it promotes, unless told not to.
- A forced failover loses the writes that reached the source after the last [recovery point](recovery-point.md).

## The revert snapshot

- Make-target-writable and reconnect both revert a target directory to its recovery point [[Q28]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_make-writable.html "Qumulo: V2 replication target relationships id make writable") [[Q29]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_reconnect.html "Qumulo: V2 replication target relationships id reconnect").
- Before each revert, the Qumulo cluster takes a [snapshot](../glossary.md#snapshot-qumulo-kubernetes) of the directory as it was.
- That revert snapshot is the only copy of what the revert discarded.
- The driver sets an expiry on each revert snapshot of the volume's directory that has none, from the chart value `sidecars.csiAddons.revertSnapshotRetention`.
- The value `0s` tells the driver to set no expiry.
- The driver leaves alone a revert snapshot that already has an expiry.
- Setting the expiry is best effort; if it fails, the next promote, resync or disable of the volume tries again.
- verify: on a real Qumulo cluster pair, a revert snapshot appears after a promote and after a resync, with an expiry seven days out under the chart's `168h`.

## Demote

- A [demote](../glossary.md#demote-csi-addons-driver) runs when a `VolumeReplication` becomes `secondary`.
- On a source, it freezes the source directory.
- On a `policy` source, it also switches the relationship to `policy+continuous`, so the frozen tree can drain.
- On a promoted copy, it sets the copy's export read-only; the directory stays writable until a resync.
- On a read-only target, it changes nothing.
- A demote does not make a copy writable, delete data or reverse the relationship.
- A demote can run with the peer unreachable, which is the usual case for an old source that has just come back.

## Resync

A resync brings the local copy back into step as the target; see [resync and reconnect](../glossary.md#resync-and-reconnect-csi-addons-qumulo).
The repoint tool sets `autoResync` to true on the side it demotes, so the demote is followed by a resync. verify: the csi-addons controller runs a resync after a demote only when `autoResync` is true [[R2]](https://pkg.go.dev/github.com/csi-addons/kubernetes-csi-addons@v0.15.1/api/replication.storage/v1alpha1 "Go packages: V1alpha1").

### On the old source after a failover

- The resync refuses a writable old source unless it was demoted first or the request carries force.
- It needs both Qumulo clusters to answer.
- It sets the old source's export read-only, so pods there are refused at mount.
- It asks the promoted peer to reverse the relationship, so the peer becomes the source.
- It applies the class's `replicationMode` again, and links the volume's snapshot policy again when `linkSnapshotPolicy` is set.
- It then reconnects the old source as the target.
- The reconnect discards every write made on the old source after the recovery point; the revert snapshot keeps them.
- The resync reports ready once the relationship has a recovery point and the revert snapshot has an expiry, or after two minutes of waiting for it.
- If the peer refuses the reverse, a resync without force stops and names both recovery points.
- With force, the driver deletes both ends, creates a new relationship from the peer and overwrites the old source.

### On a promoted copy

A resync on a promoted copy whose old source is still the source undoes the promote.
It discards everything written to the promoted copy since the recovery point, so it needs force.

## Failback

- Failback is a failover in the other direction, once a resync has made the original Qumulo cluster the target again.
- At the driver layer, failback is the same promote, run on the original side's `VolumeReplication`.
- A failback is planned when the peer answers, with the same freeze and drain, and forced when it does not.
- Stop writers on the peer before a failback, for the same reason as before a failover.
- After the failback, the peer needs its own resync to become the target again.
- That resync discards writes made on the peer after the recovery point, and leaves a revert snapshot on the peer.

### How the repoint tool differs

- `qumulo-csi-repoint failback` runs the same steps as `failover`, with the two sides swapped.
- On a failover, the tool works out the address for the DNS record from the promoted side's PV.
- On a failback, the promoted side's `server` is the record itself, so you give the tool the original Qumulo cluster's address.
- Both subcommands only print a plan unless told to act; see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).
- Both work only within one namespace of one Kubernetes cluster.
- Neither moves a claim whose `server` is an IP address; `qumulo-csi-repoint switch` does that.

## Where to go next

- [Recovery point](recovery-point.md) says how far behind a replica is.
- [Replication](replication.md) describes the three layers of replication.
- [Which failover applies to you](../decisions/which-failover-applies.md) picks the procedure.
- [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md) lists the tool's subcommands and flags.
