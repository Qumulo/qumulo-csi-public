---
title: 'Know what a forced failover loses'
description: Read how much a forced failover can lose before you fail over, tell afterwards whether the driver took the planned or the forced path, and find the writes it left on the old source.
type: howto
areas: [replication, metrics, repoint]
requires: ['dr6-confirm-protection-is-working.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 57/81 found; 2 link-only; 22 open
---

# Know what a forced failover loses

This page is for an on-call SRE or an architect who must say how much data a failover of a protected volume can lose.

A forced [failover](../glossary.md#failover-qumulo-csi-addons-driver) loses every write the source Qumulo cluster took after the last [recovery point](../glossary.md#recovery-point-qumulo-driver).

The driver tells you that window as a time, not as an amount of data.

For what each layer of failover does, see [Failover versus failback](../concepts/failover-versus-failback.md).

For the terms, see the [glossary](../glossary.md).

## Planned or forced: the driver decides

You do not choose between a planned and a forced failover; the driver's promote decides from whether the source Qumulo cluster answers.

The promote asks the source first, whether or not the request carries [force](../glossary.md#force-csi-addons-driver).

If the source does not answer, the driver asks up to two more times, 3 seconds and then 6 seconds apart, while the promote's time budget allows.

Only a source that stays silent through every ask counts as unreachable.

Without force, the driver then refuses the promote and says that a planned promote needs the source.

verify: the csi-addons controller re-sends a refused promote with force by itself when the source Qumulo cluster is down.

| | The source answers | The source stays silent |
|---|---|---|
| Path | Planned | Forced |
| Freeze and drain | Yes, even when the request carries force | Skipped |
| What the peer holds when it becomes writable | The frozen source's tree | The latest recovery point [[Q28]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_make-writable.html "Qumulo: V2 replication target relationships id make writable") |
| What is lost | Acknowledged appends that writers made after the freeze | Every write the source took after the recovery point |
| Where the lost writes are | Nowhere: the frozen source drops them without an error | On the old source until a resync reverts it, then in a revert snapshot, if a resync runs |
| Controller log | "forced promote, but the source answers; freezing and draining it", when force arrived | "forced promote with the source unreachable; skipping the final sync. The recovery point is the achieved RPO" |

A source that answers but holds no end of the relationship the class describes is not unreachable, so the driver refuses the promote, with or without force.

A planned promote whose [drain](../glossary.md#drain-driver) does not finish in time returns an error that is retried, and the source stays frozen.

A source that answers but whose end of the relationship is not `ESTABLISHED` is not frozen; the promote returns an error and is retried.

A source whose last replication job failed makes the drain return an error instead of a promote.

A promote [freezes](../glossary.md#freeze-driver) the source, and a frozen source drops acknowledged appends silently.

By default the [repoint tool](../glossary.md#repoint-tool-driver) scales to zero the owner of every pod that mounts an affected claim, and waits for those pods to go, before it promotes; see [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md).

It refuses to promote while a pod whose owner it will not scale, such as a DaemonSet or a Job, mounts an affected claim.

A bare pod also stops `qumulo-csi-repoint` unless `-allow-bare-pods` is given.

With `-restart-pods=false`, `qumulo-csi-repoint` scales nothing and refuses to promote while any pod mounts an affected claim.

The tool does not stop writers outside the Kubernetes cluster; stop those yourself.

## What the recovery point age says

With `metrics.enabled`, the series `csi_qumulo_replication_recovery_point_age_seconds` is the seconds since the recovery point, measured on the Qumulo cluster's own clock.

Its labels are `relationship_id` and `role`.

A forced failover loses the writes the source took inside that window.

A volume that took no writes in the window loses nothing, because the age is a time and not an amount of data.

The driver reads a new recovery point only when a replication call runs, not on a timer.

The age is computed at each scrape from the last recovery point the driver read, so it keeps growing when nothing refreshes it.

Once the source stops, the age goes on growing, so it then overstates the window: the writes lost are those between the recovery point and the moment the source stopped.

The series is absent until the relationship has completed one job.

verify: what a forced promote of a relationship that has never completed a job leaves on the peer.

The controller pod drops a relationship end that no replication call has refreshed for 30 minutes.

verify: whether the series of a relationship whose source Qumulo cluster is down stays exported during a long outage.

The age says nothing about whether an application's files are consistent at the recovery point.

For the alert on the age and its thresholds, see [Metrics](../reference/metrics.md).

## Steps

1. **Read the age before an incident.** Query the series in Prometheus for every protected volume.

   Scrape every controller pod, because a relationship's series comes from the replica that serves its replication calls.

   ```promql
   max by (relationship_id) (csi_qumulo_replication_recovery_point_age_seconds)
   ```

   You should now see one age per relationship, within the target you set for its [replication mode](../evaluate/ev9-choose-a-replication-mode-and-the.md).

2. **Match each relationship to its volume.** Search the controller log for "relationship assessed"; each such line names the volume and the relationship.

   The driver logs that line at Info level the first time and whenever the relationship's status changes, and at Debug level otherwise.

   The `VolumeReplication` reports a last sync time but no relationship ID; see [Confirm protection is working](dr6-confirm-protection-is-working.md).

   You should now have, for each relationship ID from step 1, the volume it protects, such as Acme's `orders-db` in `acme-apps`.

3. **Note the age when the source fails.** Read the same query at the time of the incident, before you fail over.

   You should now see the upper bound of the window whose writes a forced failover loses, as long as no writer reaches the old source after it comes back.

   After a forced failover the old source comes back writable, and it stays writable until its demote lands.

   The demote can land minutes after the old Qumulo cluster answers, because the csi-addons controller backs off between failed demotes.

   Keep every writer away from the old source until its `VolumeReplication` reports secondary, because the resync discards what they write too.

   verify: the age read at the failure matches the writes missing on the peer after a forced failover.

4. **Fail over.** Follow the procedure that fits your setup; see [Which failover applies to you](../decisions/which-failover-applies.md).

   The driver takes the planned or the forced path for each volume on its own.

5. **Read which path ran.** Search the log of the `qumulo-csi-driver` container in the controller pods.

   ```sh
   kubectl -n <driver-namespace> logs <controller-pod> -c qumulo-csi-driver | grep "forced promote"
   ```

   You should now see no line for a planned promote that arrived without force, or one of the two log lines in the table for each forced call that made a read-only target writable.

   The line "skipping the final sync" carries the volume and its recovery point, which is the boundary of what was lost.

   verify: which controller pod's log holds the promote when leader election runs two replicas.

6. **Treat the recovery point as the boundary.** Writes the source took after it are not on the promoted copy.

   verify: the workload reads the data it had at the recovery point, tested with your application.

7. **Know where the lost writes go.** They stay on the old source while it is down.

   The repoint tool sets the old side to secondary with `autoResync` true, and offers no way to skip it.

   The repoint tool works only when both sides are in one namespace of one Kubernetes cluster.

   A failover done another way must set the old side to secondary with `autoResync` true; without it the old side is demoted and nothing reprotects the pair.

   Once the old source answers, its [resync](../glossary.md#resync-and-reconnect-csi-addons-qumulo), run when `autoResync` is true, reverses the relationship and reconnects it as the target, which discards its writes made after the recovery point [[Q29]](https://docs.qumulo.com/rest-api-guide/replication-v2/v2_replication_target-relationships_id_reconnect.html "Qumulo: V2 replication target relationships id reconnect").

   Before that revert, the Qumulo cluster takes a [revert snapshot](../glossary.md#revert-snapshot-qumulo-driver) of the directory as it was.

   You should now know that the revert snapshot on the old source is the only copy of those writes.

   verify: the csi-addons controller runs the resync after the demote only when `autoResync` is true [[R2]](https://pkg.go.dev/github.com/csi-addons/kubernetes-csi-addons@v0.15.1/api/replication.storage/v1alpha1 "Go packages: V1alpha1").

8. **Recover them before the revert snapshot expires.** The driver gives each revert snapshot an expiry from the chart value `sidecars.csiAddons.revertSnapshotRetention`, which is `168h` by default.

   The value `0s` tells the driver to set no expiry.

   The expiry counts from when the driver stamps the snapshot, not from the revert.

   After a resync, the driver waits up to 2 minutes for the revert snapshot to appear.

   A revert snapshot that appears later has no expiry until the next promote, resync or failback of the volume, or until replication is disabled.

   The promote also leaves a revert snapshot of the promoted directory on the peer Qumulo cluster, so tell the two apart by the Qumulo cluster that holds each.

   To copy files back from it, see [Recover writes a resync discarded](dr18-recover-writes-a-resync-discarded-revert.md).

   You should now see, on the old source, a snapshot of the volume's directory whose name contains `revert_to_`.

   verify: the name and expiry of the revert snapshot on a real Qumulo cluster after a forced failover and a resync.

## Where to go next

- [Recovery point](../concepts/recovery-point.md) explains the age in full.
- [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md) covers a run that stopped part way.
- [Fail back](dr15-fail-back.md) moves the workloads home.
