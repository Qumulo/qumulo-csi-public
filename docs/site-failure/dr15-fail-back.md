---
title: 'Fail back'
description: Move the workloads of one namespace back to the original Qumulo cluster with the repoint tool's failback, once the reprotect that the failover started is healthy, and know which steps the tool already runs and what each side discards.
type: howto
areas: [repoint, replication, metrics]
requires: ['dr8-fail-over-one-kubernetes-cluster-dns.md', 'dr6-confirm-protection-is-working.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 66/90 found; 2 link-only; 22 open
---

# Fail back

This page is for a platform administrator and an on-call SRE who failed over with the [repoint tool](../glossary.md#repoint-tool-driver) and now want the workloads back on the original Qumulo cluster.

Failback is a [failover](../glossary.md#failover-qumulo-csi-addons-driver) in the other direction.

The tool's `failback` runs the same five steps as `failover`, promoting the original side and demoting the mirrored side.

It fits the same case as [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md): both sides of every pair in one namespace of one Kubernetes cluster.

For what failback does at each layer, see [Failover versus failback](../concepts/failover-versus-failback.md#failback).

For the terms, see the [glossary](../glossary.md).

## What the tool already does and what is left to you

| Action | Done by | When |
|---|---|---|
| [Resync](../glossary.md#resync-and-reconnect-csi-addons-qumulo) of the original side, which makes it the target of the peer | The csi-addons controller, because `failover` set the original side to secondary with `autoResync` true | Once the original Qumulo cluster answers after the failover |
| Stop the writers on both sides' claims | `failback`, step 0 | Before the promote |
| Promote the original side | `failback`, step 1 | After step 0 |
| Demote the mirrored side, with `autoResync` true | `failback`, step 2 | After the promote |
| Point the DNS record back at the original Qumulo cluster | `failback` with a Route53 zone; otherwise you | Step 3 |
| Scale the owners back | `failback`, step 4 | After the DNS step |
| Check that the reprotect is healthy and that nothing was lost on the original side | You | Before the failback |

verify: the csi-addons controller runs a resync after a demote only when `autoResync` is true [[R2]](https://pkg.go.dev/github.com/csi-addons/kubernetes-csi-addons@v0.15.1/api/replication.storage/v1alpha1 "Go packages: V1alpha1").

- You do not set a resync or a promote by hand: `failover` demoted the original side with automatic resync, so csi-addons resyncs it, and `failback` promotes it and demotes the peer the same way.
- The reprotect cannot finish by itself when the peer refuses to reverse the relationship.
- In that case a resync without [force](../glossary.md#force-csi-addons-driver) stops and names both recovery points.
- With force, the driver deletes both ends, creates a new relationship from the peer and overwrites the original side's copy.
- The failback promote is planned when the peer answers: the driver [freezes](../glossary.md#freeze-driver) the peer's copy and drains it to the original side before it makes the original writable.
- If the peer does not answer, the failback promote takes the forced path; see [Know what a forced failover loses](dr12-know-what-a-forced-failover-loses.md).

verify: how to make the csi-addons controller send a resync with force for one `VolumeReplication`.

## What healthy means here

The original side is ready to be promoted when the reprotect has finished, and four signals show whether it has.

- **The tool's demote check.** An object counts as demoted when it reads `Secondary` with `Completed` true and `Degraded` not true.
- If it reads `Secondary` but degraded, the failover printed that reprotection is not complete and not to fail back until it is.
- **The driver's resync.** The resync of the original side reports ready once the relationship has a [recovery point](../glossary.md#recovery-point-qumulo-driver) and its [revert snapshot](../glossary.md#revert-snapshot-qumulo-driver) has an expiry, or at most two minutes after its reconnect.
- **The driver's grade.** The grade is `HEALTHY` only when the relationship is `ESTABLISHED`, its last job has no error, it has a recovery point, no snapshots are queued and no other check below fails.
- From the source end, the relationship grades `DEGRADED` when the replica's export on the peer is missing or has a different export path; a read-write replica export the driver set read-only on the spot does not count.
- It also grades `DEGRADED` when the replica's quota is missing or below the source's; a larger replica quota does not count.
- A peer that the driver asks and cannot reach grades the relationship `DEGRADED`.
- Two writable copies grade `ERROR`, but only when the driver can see both ends.
- The status request carries no class parameters, so the grade does not judge the recovery point age.
- **The recovery point age.** With `metrics.enabled`, `csi_qumulo_replication_recovery_point_age_seconds` for the relationship shows the time since the original side's last recovery point; compare it with the normal range of the replication mode.

verify: which `VolumeReplication` conditions and fields the csi-addons controller sets from the driver's resync and grade.

If you run `failback` while the original side is still a source whose peer holds the writable copy, the driver refuses to promote it and says to set it to secondary and resync.

The run then stops at that promote, and step 0 has already scaled the workloads to zero; see [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md).

## What can be lost on the original side

- The original side's resync discards every write made there after the recovery point [[Q29]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_reconnect.html "Qumulo: V2 replication target relationships id reconnect").
- Those writes can be ones the original took after the recovery point and before it failed, in a forced failover.
- They can also be writes made while the original was writable after the failover, until its demote froze it.
- The failover run printed a warning for each demote that did not land, saying the old copy is writable until it is frozen.
- The csi-addons controller runs that resync only after the original side's demote succeeds, and only with `autoResync` true.
- So once step 1 shows the reprotect healthy, those writes are already discarded.
- Before the revert, the original Qumulo cluster took a revert snapshot of the directory as it was, and that snapshot is the only copy.
- The driver gives it an expiry from the chart value `sidecars.csiAddons.revertSnapshotRetention`, which is `168h` by default.
- The expiry is counted from when the driver stamps the snapshot, not from when the Qumulo cluster took it.
- With a retention of `0s`, the driver sets no expiry.
- To copy files back from it, see [Recover writes a resync discarded](dr18-recover-writes-a-resync-discarded-revert.md).

## Steps

1. **Confirm the reprotect is healthy.** For Acme, the original claim's object is `orders-db-vr` in `acme-apps`.

   ```sh
   kubectl -n acme-apps get volumereplication orders-db-vr \
     -o jsonpath='{.status.state}{"\n"}{range .status.conditions[*]}{.type}={.status}{"\n"}{end}'
   ```

   You should now see `Secondary`, `Completed=True` and no `Degraded=True`.

2. **Check that the original has caught up.** Read the recovery point age as in [Confirm protection is working](dr6-confirm-protection-is-working.md).

   You should now see an age for the relationship within the normal range of its [replication mode](../evaluate/ev9-choose-a-replication-mode-and-the.md).

   verify: the relationship's series keeps its `relationship_id` after the reverse, with the original Qumulo cluster's end reported as the target.

3. **Check that nothing was lost on the original side.** Read the summary of the failover run for a demote that `DID NOT COMPLETE`, and recall whether the failover was forced.

   If either is true, look on the original Qumulo cluster for a snapshot of the volume's directory whose name contains `revert_to_`.

   You should now know whether writes were discarded, and, if a revert snapshot exists, have until it expires to recover them (it never expires when `revertSnapshotRetention` is `0s`).

   Read the snapshot's own expiration rather than counting the retention from the failover.

   verify: how to list and read a revert snapshot on a real Qumulo cluster, and whether it holds any change against the recovery point.

4. **Decide who points the DNS record back.** The tool cannot derive the original's address, because on a failback the promoted side's `server` is the record itself.

   With a Route53 zone, give the original Qumulo cluster's IPv4 address with the DNS target setting, or the plan refuses before anything changes.

   When the namespace's volumes use more than one DNS record, one bare address is refused; give `-dns-target` as `record=address` pairs, comma-separated.

   The plan also refuses a record that serves volumes whose writable copies are on different Qumulo clusters.

   With a Route53 zone, `qumulo-csi-repoint` runs the `aws` CLI, which needs credentials that can read the hosted zone and change its records.

   The profile comes from `-aws-profile`, then `AWS_PROFILE`, then the CLI's own default.

   Without working credentials the run stops at the DNS preflight, before anything changes.

   Without a zone, the tool prints the record change, changes nothing and does not wait.

   On that path the tool still scales the owners back straight away, so the pods can mount through the record that still names the mirrored Qumulo cluster.

   So without a zone, change the record as in [Fail over with DNS outside Route53](dr10-fail-over-with-dns-outside-route53.md) with the sides swapped, wait one TTL, then delete the application pods so that their owners recreate them.

   To see which Qumulo cluster a pod mounts, read its `/proc/mounts` as in [Confirm everything is back to normal](dr16-confirm-everything-is-back-to-normal.md).

   You should now know which settings your run carries; see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).

5. **Plan the failback.** A dry run is the default and changes nothing. For Acme, with Route53:

   ```sh
   go run ./cmd/qumulo-csi-repoint failback -namespace acme-apps \
     -route53-zone-id Z0123456789ABC -dns-target 203.0.113.10
   ```

   You should now see step 1 promoting `orders-db-vr`, step 2 demoting `orders-db-dr-vr`, and the line `# dry run: nothing was changed` on the error stream.

   If the error stream also shows `# NOTE: applied as it stands, this plan would stop at step 0`, the real run would refuse to promote.

   That happens when a pod whose controller is a kind the tool will not scale mounts a claim, or a bare pod does without `-allow-bare-pods`.

   Stop those pods yourself before step 6; nothing recreates a bare pod that the tool deletes.

   For an IP-named class, the plan lists the claims `switch` must rebind and does not move them.

   verify: how to move pods from the mirrored claim back to the original claim for an IP-named class.

6. **Run it for real.** Add `-dry-run=false` to the command from step 5.

   You should now see a line such as `# 1/4 acme-apps/orders-db-vr: replicationState=primary`.

   You should then see `# 2/4 acme-apps/orders-db-dr-vr: replicationState=secondary, autoResync=true`.

7. **Read the summary.** The run ends with a summary.

   You should now see `COLD RUN` when every promote changed state.

   The demote waits for `Secondary` with `Completed` true and `Degraded` not true, and each of its waits lasts at most `-wait`, which is `5m` by default.

   If the peer's resync takes longer, the summary marks the demote `DID NOT COMPLETE` and warns that reprotection is not complete; keep reading `orders-db-dr-vr` as in step 8.

   `-timeout`, `30m` by default for `failback`, bounds the whole run.

   If the run stopped part way, see [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md).

8. **Confirm you are back to normal.** Read `orders-db-vr` as in step 1, and `orders-db-dr-vr` the same way.

   You should now see `Primary` on `orders-db-vr`, and `Secondary` with `Completed=True` on `orders-db-dr-vr` once the peer's resync has finished.

   The peer's resync discards writes made there after the recovery point and leaves a revert snapshot on the peer.

   verify: a pod recreated after the TTL mounts the original Qumulo cluster through the same claim, and the recovery point age returns to its normal range.

## Where to go next

- [Know what a forced failover loses](dr12-know-what-a-forced-failover-loses.md)
- [Rehearse a failover](dr7-rehearse-a-failover-dr-drill.md), which ends with a failback.
