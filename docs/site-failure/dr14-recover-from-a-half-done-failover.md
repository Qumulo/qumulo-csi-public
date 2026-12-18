---
title: 'Recover from a half-done failover'
description: Find where a failover run of the repoint tool stopped, what it left promoted, frozen or scaled down, and how to finish it, knowing that the tool undoes nothing and the code offers no rollback command.
type: howto
areas: [repoint, replication]
requires: ['dr8-fail-over-one-kubernetes-cluster-dns.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 70/88 found; 3 link-only; 15 open
---

# Recover from a half-done failover

This page is for an on-call SRE whose `failover` run of the [repoint tool](../glossary.md#repoint-tool-driver) ended with an error.

The tool undoes nothing it did, and the code offers no rollback command.

Its own advice is to fix the cause and run the same command again, which finishes the failover.

For the run itself, see [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md).

For the flags and refusals, see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).

For the terms, see the [glossary](../glossary.md).

## Where a run can stop

| Where | What stops it | What it leaves |
|---|---|---|
| Before step 0 | With a Route53 zone, the zone or a record fails the DNS preflight | Nothing changed; the error starts `DNS preflight (nothing was changed)` |
| Step 0, quiesce | A refusal, pods still mounting a claim after the wait, or an owner that cannot be scaled | Nothing promoted; owners already scaled stay at zero; bare pods deleted under `-allow-bare-pods` are gone, and nothing recreates them |
| Step 1, promote | A promote that fails or does not reach Primary with `Completed` within the wait | Copies already promoted by this run stay promoted; steps 2 to 4 do not run |
| Step 2, demote | Nothing: a demote that does not land prints a warning and the run goes on | The old side may still be writable |
| Step 3, DNS | With a Route53 zone, a record change or its TTL wait that fails | Copies promoted and demotes attempted; owners at zero |
| Step 4, restore | An owner that cannot be scaled back | The other owners restored; the error names the ones still at zero |

The run's overall timeout, 30 minutes by default for `failover`, can stop it in any step.

Each owner scaled down keeps its original replica count in the annotation `csi.qumulo.com/repoint-quiesced-replicas`.

Every run prints its summary, including a run that stopped.

## What already-promoted copies mean

- Each copy the run promoted is writable on the [peer](../glossary.md#peer-driver) Qumulo cluster.
- If the run stopped at step 1, the old side of each promoted pair was not yet [demoted](../glossary.md#demote-csi-addons-driver); from step 2 on the demote was attempted and may not have landed.
- When the tool's change to the failed object went through, that object's spec stays primary, because the tool sets it before it waits and nothing sets it back.
- verify: the csi-addons controller keeps retrying that promote on its own after the run has stopped.
- After a planned promote the old source is [frozen](../glossary.md#freeze-driver), so only the promoted copy is writable.
- After a forced promote made while the old source was unreachable, that source was not frozen, and when it comes back it is writable beside the promoted copy.
- Two writable copies is [split brain](../glossary.md#split-brain-driver), and the driver grades it `ERROR` when it can see both ends.
- The driver refuses to promote an old source whose peer holds the writable copy, and says to set that side to secondary and resync.
- A promote whose [drain](../glossary.md#drain-driver) did not finish leaves its source frozen while the promote is retried, so neither copy is writable.
- With the run stopped before step 4, the tool brought no pod back onto a promoted copy.
- For a DNS-named class, the record still points at the old Qumulo cluster, because step 3 did not run.

## What is safe to re-run

- Running the same `failover` command again is the path the tool is built for.
- A re-run sets each object to primary again, and one that is already Primary with `Completed` is reported `already primary, no change`.
- It then promotes the copies that failed and demotes the old side of every pair.
- With `-route53-zone-id`, it then flips the DNS record and waits one TTL before it restores the owners.
- Without `-route53-zone-id`, step 3 only prints the record to flip and changes nothing.
- Without `-route53-zone-id`, step 3 also does not wait a TTL, so step 4 scales the owners back at once, onto whatever the record still names.
- So without `-route53-zone-id`, flip the record by hand and wait one TTL before you re-run.
- For a pair whose class names the Qumulo cluster by IP address, `failover` does not move the claim, and step 4 brings the owners back on their original claims; run `qumulo-csi-repoint switch` for those pairs.
- A re-run keeps the replica count the first run recorded, so it does not record the zero that run wrote.
- An owner left at zero by an interrupted run is restored in step 4 of the next run, even when none of its pods is left to find it by.
- A re-run with `-restart-pods=false` refuses at step 0 while any owner still carries the annotation, because that owner is still part of the plan.
- That refusal names no pod; restore the annotated owners by hand, as in step 7, before such a re-run.
- The summary says `COLD RUN` only when every promote changed state.
- A promote that did not complete also counts as changed, so the run that stopped can itself read `COLD RUN`; read its transitions, not its first line.
- A re-run after a half-done run reads `PARTIAL RUN` when some promotes changed state and `RE-RUN` when none did, and its timings do not measure a failover.
- A re-run sets a demote that did not land again, so re-run once the old Qumulo cluster answers.

## There is no rollback

- The tool does not undo a promote, by design: an undo is a second change to which copy is writable, made by a tool that has just seen a step fail.
- The driver has a path that undoes one promote: set the promoted copy's `VolumeReplication` back to secondary, then resync it.
- That demote sets the promoted copy's export read-only, and its directory stays writable until a [resync](../glossary.md#resync-and-reconnect-csi-addons-qumulo).
- The resync of a writable copy needs force, because it reconnects the copy under its source and discards everything written to it since the [recovery point](../glossary.md#recovery-point-qumulo-driver).
- verify: how to send a resync with force through the csi-addons controller, and whether the controller sends force on its own after a demote.
- Once the reconnected copy reads read-only, the driver lifts the freeze its own promote put on the source, and it leaves a freeze that a demote made.
- When the driver holds a source frozen with no copy writable, its log names the remedy: set the source's `VolumeReplication` to secondary and back to primary once the DR side reads as a read-only target.

## Steps

1. **Read the summary of the run that stopped.** The tool prints it just before its last line, which starts `qumulo-csi-repoint:` and gives the error.

   You should now see a `run:` line that classifies the run.

   A run that stopped before any promote reads `run: NONE -- this plan contained no promote at all`.

   For each promote or demote that did not reach its state, you should also see a warning that it `did not complete; this run is not a finished failover`.

   A promote whose change to the object itself failed gets no such warning; the error line names it instead.

   If a promote stopped the run after earlier promotes of the same run had succeeded, you should also see a line such as `# 1/4 STOPPED: 2 already promoted by this run and left promoted (not undone): acme-apps/orders-db-dr-vr, acme-apps/orders-files-dr-vr`.

2. **Read the state of every `VolumeReplication` in the namespace.** For Acme, the namespace is `acme-apps`.

   ```sh
   kubectl -n acme-apps get volumereplication \
     -o custom-columns=NAME:.metadata.name,SPEC:.spec.replicationState,STATE:.status.state
   ```

   You should now see `Primary` on each promoted copy, and `primary` in the spec of the object whose promote failed.

   verify: the state the csi-addons controller shows on an object whose promote the driver refused.

3. **Read why the promote failed.** The driver's message names the cause and, where it can, the remedy.

   ```sh
   kubectl -n acme-apps describe volumereplication orders-db-dr-vr
   ```

   You should now see a message such as "a planned promote needs the source", "still draining", or "has no replication relationship".

   verify: where the csi-addons controller shows the driver's error on the `VolumeReplication`.

4. **Fix the cause.** A drain that is still running is answered with an error that says the source stays frozen and the call is retried.

   A message that the volume has no replication relationship ends "enable replication first, retrying", and the promote is retried without force.

   With the old Qumulo cluster unreachable, the driver refuses a planned promote with a message that says "a planned promote needs the source" and asks for force.

   verify: the csi-addons controller then repeats that promote with force on its own, so a re-run while the old Qumulo cluster is down becomes a forced promote that loses the writes since the recovery point.

   For what a forced promote loses, see [Know what a forced failover loses](dr12-know-what-a-forced-failover-loses.md).

   A class that does not describe the relationship is refused whether or not force is set, so correct the class.

   The same refusal can instead say the relationship is ENDED because its other end was deleted; then delete the `VolumeReplication` and enable replication again from the side whose copy is to be kept.

   You should now see the failed object reach `Primary`, or know why it cannot.

5. **Plan the re-run.** Run the same command as before, without the real-run setting, so it only prints the plan.

   You should now see each owner the first run left at zero, with a line that says it was `left there by an earlier run that did not reach step 4`.

6. **Run it again for real.**

   You should now see `already primary, no change` for each copy the first run promoted, and a `PARTIAL RUN` or `RE-RUN` summary.

   You should also see a line for each owner scaled back, such as `# 4/4 acme-apps/Deployment/orders-db: 0 -> 3 replicas`.

7. **Scale back an owner the run could not.** Read its count from the annotation and scale it yourself.

   ```sh
   kubectl -n acme-apps get deployment orders-db \
     -o jsonpath='{.metadata.annotations.csi\.qumulo\.com/repoint-quiesced-replicas}'
   kubectl -n acme-apps scale deployment orders-db --replicas=3
   kubectl -n acme-apps annotate deployment orders-db csi.qumulo.com/repoint-quiesced-replicas-
   ```

   You should now see the owner at its old count, with no annotation on it.

   With the annotation gone, the next failover records the owner's count afresh.

8. **Stand down without failing over, only if nothing was promoted.** When the run stopped before step 1, scale each owner back to its annotated count as in step 7.

   Re-apply the manifest of each bare pod that step 0 deleted, because nothing recreates it.

   You should now see the workloads running on the original Qumulo cluster, which this run did not freeze.

   When the first promote stopped the run, its object's spec still says `primary`, so set that `VolumeReplication` back to `secondary` first.

   If that promote's drain had started, the old source stays frozen, so keep the owners at zero until the freeze is lifted.

   The DR side's resync lifts a freeze that an unfinished drain left, once that side is back to secondary and reads as a read-only target, as long as the drain's freeze marker has not expired.

   verify: the csi-addons controller resyncs the DR side after it is set back to secondary, and the freeze lifts within minutes.

   If the freeze holds, use the remedy the driver logs, described in [There is no rollback](#there-is-no-rollback), then scale the owners back.

   If any copy was promoted, finish the failover instead, or read [There is no rollback](#there-is-no-rollback) first.

## Where to go next

- [Fail back](dr15-fail-back.md) moves the workloads home after a finished failover.
- [Rehearse a failover](dr7-rehearse-a-failover-dr-drill.md) practises the run before an incident.
