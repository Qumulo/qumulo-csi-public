---
title: Rehearse a failover (DR drill)
description: Rehearse a failover with the repoint tool, knowing that a dry run is the only rehearsal that changes nothing and that a real run is a real failover.
type: howto
areas: [repoint]
requires: ['dr5-pre-create-the-dr-objects-with.md', 'dr6-confirm-protection-is-working.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 31/36 found; 2 link-only; 3 open
---

# Rehearse a failover (DR drill)

This page is for a platform administrator and an on-call SRE who want to practise a failover before the primary site is lost.
It separates what is safe to try from what is a real failover.
For what a failover does at each layer, see [Failover versus failback](../concepts/failover-versus-failback.md).
For the flags, see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).
For the terms, see the [glossary](../glossary.md).

## What is safe and what is real

- The `failover` and `failback` subcommands of the [repoint tool](../glossary.md#repoint-tool-driver) print a plan and change nothing unless you pass `-dry-run=false`.
- A dry run against the Kubernetes cluster reads the pairs and the pods and prints the plan from step 0 to step 4.
- The plan shows step 3 only when a DNS record must change.
- The plan shows a step 3b only when a class has an IP address as `server`.
- A dry run also prints a note when the plan, applied as it stands, would stop at step 0 because of a pod the tool does not scale, or a pod with no controller while `-allow-bare-pods` is not given.
- That note does not cover `-restart-pods=false`: with it, a dry run gives no note for a pod that mounts an affected claim, but the real run refuses to promote while one does.
- A dry run proves that the tool finds your pairs; it does not prove that a promote, a DNS change or a pod mount works.
- There is no test mode for the promote: a run with `-dry-run=false` is a real failover.
- A real run scales the owners of the pods to zero, promotes the peer's copy, demotes the old side, handles the DNS record and scales the owners back.
- The promote freezes the source Qumulo cluster's directory, so the drill is a real change for those volumes.
- A real run that stops part way leaves the copies it already promoted promoted, and does not undo them.
- Nothing in the tool simulates the loss of the source Qumulo cluster, so a forced failover is not rehearsed by this page.
- The tool finds no pairs across two Kubernetes clusters, so this drill covers one Kubernetes cluster only.
- The tool runs with your own kubeconfig and your own Kubernetes access.
- verify: which Kubernetes permissions a real run needs, such as patching `VolumeReplication` objects, scaling Deployments and StatefulSets, and listing `VolumeReplicationClass` objects.

## Steps

1. **Pick volumes you can afford to freeze.** For Acme, use the namespace `acme-drill`, which holds claims that are protected and [mirrored](dr5-pre-create-the-dr-objects-with.md).
   The tool stops with an error when the namespace has no mirrored pair.
   The tool can stop only pods whose owner is a Deployment, a StatefulSet or a ReplicaSet; a ReplicaSet under a Deployment is stopped through its Deployment.
   A pod owned by any other kind, such as a DaemonSet, a Job or an operator's own resource, stops the run.
   A pod with no controller also stops the run, unless you pass `-allow-bare-pods`.
   With `-allow-bare-pods`, the tool deletes such a pod and nothing recreates it.
   So pick volumes whose pods all have a Deployment or StatefulSet as owner.
   You should now see a namespace whose claims each have a mirrored claim and a `VolumeReplication` on both sides.

2. **Confirm protection first.** Work through [Confirm protection is working](dr6-confirm-protection-is-working.md).
   You should now see a recovery point for each volume and an age inside your target.

3. **Plan the failover.** Dry run is the default, so this writes nothing.

   ```sh
   go run ./cmd/qumulo-csi-repoint failover -namespace acme-drill
   ```

   You should now see steps 0, 1, 2 and 4, and the line `# dry run: nothing was changed` on the error stream.
   You should see step 3 as well when a DNS record must change.
   If a pod would stop step 0, you should also see a line that starts `# NOTE: applied as it stands, this plan would stop at step 0`.
   If the plan shows a warning that pairs have an IP literal for `server`, and a step `3b` that lists claims `switch` must rebind, `failover` does not move those claims.
   Their pods must move to the mirrored claim, because the PV's `server` cannot be changed.
   By default, step 4 scales the owners back onto their original claims, which still point at the original Qumulo cluster.
   For those volumes, do not go on to step 5 of this page; rehearse with [Fail over: IP addresses (`switch`)](dr9-fail-over-ip-addresses-switch.md) instead, or pick a namespace whose classes use a [DNS name](../glossary.md#dns-name-dns).
   A namespace that mixes both kinds gets a warning that it needs both the record flip and the rebind.

4. **Decide who changes the DNS record.** With `-route53-zone-id`, the tool flips the record and waits one TTL.
   Without it, the tool prints the record change and does not wait, and the next step starts at once.
   With `-route53-zone-id`, the tool runs the `aws` CLI with the profile from `-aws-profile`.
   Without `-aws-profile`, it uses `AWS_PROFILE`, then the CLI's own default profile.
   Before anything changes, a real run reads the hosted zone with that profile.
   The real run then refuses a record that is not under that zone.
   With `-route53-zone-id`, the plan refuses a DNS target that is a name rather than an address.
   It also refuses a DNS target that is an IPv6 address, because it writes only an A record.
   For any other DNS, pass `-restart-pods=false`: the tool then refuses to promote while a pod mounts an affected claim, so you stop the pods yourself first.
   With `-restart-pods=false`, the dry run gives no note about such a pod, so confirm yourself that no pod mounts the claims before step 5.
   With `-restart-pods=false`, the tool scales nothing back, so you start the workloads yourself after the TTL.
   You should now see which of the two ways your drill uses.
   verify: the sequence of scaling down by hand, running with `-restart-pods=false`, changing the record and waiting one TTL, on a real Kubernetes cluster pair.

5. **Run it for real.** Add `-dry-run=false` to the command from step 3.
   You should now see a line for each promote, such as `# 1/4 acme-drill/orders-db-dr-vr: replicationState=primary`.
   verify: that the pods come back mounting the peer's copy with the same claim, with a DNS name as `server`.

6. **Read the summary.** The run ends with a summary that says whether it was a cold run.
   You should now see `COLD RUN` when every promote changed state, and its timings measure a failover.
   You should see `RE-RUN` when no promote changed state, and its timings do not measure a failover.
   You should see `PARTIAL RUN` when only some promotes changed state, such as on a re-run after a stop part way, and its timings measure only the objects that moved.

7. **Check the application.** Write a test file through the workload and read it back.
   verify: that the workload reads the data it had at the recovery point and can write on the peer's copy.

8. **Fail back.** First read the step 2 lines of the run from step 5.
   A line `# WARNING: <object> is Secondary but degraded` means reprotection is not complete; do not fail back until it is.
   A line `# WARNING: <object> has not reached Secondary` means the demote has not landed, and the old copy is writable until it does.
   Neither warning stops the run.
   Then run `failback` for the same namespace and give the original address with `-dns-target`.
   When the namespace uses more than one DNS record, give `-dns-target` as comma-separated `record=address` pairs, because one bare address for several records is refused.
   You should now see the same five steps, with the original side promoted.
   For what the failback discards, see [Failover versus failback](../concepts/failover-versus-failback.md).
   verify: that the original Qumulo cluster is the source again, and the recovery point age is low.

## If a drill stops part way

- A promote that fails after others succeeded names the objects left promoted.
- Fix the failed object and run the command again; a re-run finds the promoted objects already primary.
- A run also stops in step 0 when a pod still mounts an affected claim after `-wait`.
- A run also stops in step 3 when the DNS change or the TTL wait fails.
- In step 4, an owner that fails to scale back does not stop the others, and the run ends with an error that names the workloads still scaled to 0.
- After any of these stops, the owners already scaled to zero stay at zero, and the workloads stay down.
- Each owner's original replica count is in its `csi.qumulo.com/repoint-quiesced-replicas` annotation.
- A re-run of the same command scales those owners back in its step 4, from that annotation.
- After a stop in step 0 nothing was promoted, so a re-run is a full failover; to end the drill instead, scale each owner back by hand to the count in that annotation.

## Where to go next

- [Which failover applies to you](../decisions/which-failover-applies.md)
- [Confirm protection is working](dr6-confirm-protection-is-working.md)
