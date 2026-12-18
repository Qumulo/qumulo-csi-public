---
title: Fail over with DNS outside Route53
description: Move the workloads of one namespace to the peer Qumulo cluster when the StorageClass server is a DNS name whose record you change yourself, because the repoint tool changes DNS only in a Route53 zone.
type: howto
areas: [repoint, replication]
requires: ['dr5-pre-create-the-dr-objects-with.md', 'dr6-confirm-protection-is-working.md', 'dr8-fail-over-one-kubernetes-cluster-dns.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 22/31 found; 1 link-only; 5 open; 3 unchecked
---

# Fail over with DNS outside Route53

This page is for a platform administrator or on-call SRE whose [DNS name](../glossary.md#dns-name-dns) for the Qumulo cluster is not in a Route53 hosted zone.
The [repoint tool](../glossary.md#repoint-tool-driver) changes a record only in Route53.
Without a hosted zone it prints the record change, changes nothing and does not wait.
So you stop the workloads, change the record and bring the workloads back yourself, around one run of `failover`.
The steps the tool performs are the same as on [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md); this page does not repeat them.
For an IP address instead of a name, see [Fail over: IP addresses (`switch`)](dr9-fail-over-ip-addresses-switch.md).
For every flag, see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).

verify: the whole sequence on this page, on a real Kubernetes cluster and a real DNS service outside Route53. The code proves each command's behaviour, not that the sequence as a whole works.

## What the code proves, and what it leaves to you

- With `-restart-pods=false` the tool scales nothing down and nothing back up.
- With that setting it refuses to promote while a pod still mounts an affected claim.
- Without a hosted zone, step 3 prints the record, the target and the TTL, and returns without a wait.
- With the default restart setting, step 4 scales the owners back right after that print, before you could change the record.
- The tool does not set the TTL of your record, because the code that changes a record runs only with a Route53 zone.

## Steps

1. **Confirm the path.** Follow steps 1 and 2 of [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md).
   You should now see a DNS name as the `server` of each StorageClass the namespace uses, and a recovery point age for each volume.

2. **Stop the writers yourself.** For Acme, scale each owner of a pod that mounts the namespace's claims to zero, and write down each replica count.

   ```sh
   kubectl -n acme-apps scale deployment orders-db --replicas=0
   kubectl -n acme-apps get pods
   ```

   You should now see no pod of the namespace that mounts one of the claims.
   Wait until the pods are gone, because a pod that is still terminating counts as mounting its claim.

3. **Plan the failover, with the tool's restart setting off.** A dry run is the default.
   Add `-restart-pods=false`, and `-dns-target` with the peer Qumulo cluster's address when the tool cannot derive it.
   When the namespace's classes use more than one DNS record, one bare address is refused; give each record its own address, such as `-dns-target qumulo.acme.example.com=203.0.113.60,files.acme.example.com=203.0.113.61`.
   A `-dns-target` record that no volume in the namespace uses is also refused.

   ```sh
   go run ./cmd/qumulo-csi-repoint failover -namespace acme-apps \
     -restart-pods=false -dns-target 203.0.113.60
   ```

   You should now see a list headed `3. DNS records to flip, then wait one TTL`, with the record and its target.
   You should also see that no Route53 zone was given, so nothing touches DNS.
   Under step 0 you should see `no pod mounts an affected claim; nothing to quiesce and nothing to restore`.
   If you see a `scale` line with `pod` lines under it instead, those pods still mount a claim.
   With `-restart-pods=false` the plan says `nothing is scaled`, so stop those owners yourself before the real run.
   If a line starting `# NOTE: applied as it stands, this plan would stop at step 0` appears, a pod still mounts a claim; stop it first.
   That note appears only for a pod with no controller, or one whose controller the tool will not scale.

4. **Run it for real.** Add `-dry-run=false` to the command from step 3.
   You should now see `# 0/4 -restart-pods=false, and no pod mounts an affected claim: nothing to quiesce`.
   You should then see the promote and demote lines that [step 5 and step 6 of the DNS page](dr8-fail-over-one-kubernetes-cluster-dns.md#steps) describe.
   Read the demote lines the same way; an old Qumulo cluster that is down gives a warning and the run goes on.
   Before that warning, a demote that does not land can spend several `-wait` periods, 5 minutes each by default.
   The whole run stops when `-timeout` runs out, 30 minutes by default for `failover`.

5. **Read the DNS line.** You should now see a line that tells you to point the record at the target yourself, and then wait one TTL, with `nothing was changed` at its end.
   You should then see `# 4/4 -restart-pods=false: nothing was scaled down, so nothing is brought back`.
   The command then prints a summary headed `===== failover summary =====`.
   It ends with a line starting `qumulo-csi-repoint-summary:`, without waiting for anything.
   The record is still unchanged at this point.

6. **Change the record.** Point the record from step 5 at the target from step 5, in your own DNS service.
   verify: that the record resolves to the peer Qumulo cluster from a node of the Kubernetes cluster, for example with `getent hosts qumulo.acme.example.com` on a node.

7. **Wait one TTL, then bring the workloads back.** The tool's own count is the value of `-dns-ttl`, 60 seconds unless you set it.
   Wait at least as long as the record's TTL before you changed it, because a resolver may hold the old answer that long.
   verify: the TTL your DNS service gives the record, and whether resolvers on the nodes keep the old address for longer.
   Then scale each owner back to the replica count you wrote down in step 2.
   You should now see the pods start again.
   verify: that a pod started after the wait mounts the peer Qumulo cluster through the same claim.

8. **Check the result.** Read the state of the promoted object as in the last step of [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md#steps).
   You should now see `Primary`.
   In the summary from step 5, no transition should end in `DID NOT COMPLETE`.

## If something goes wrong

- If a pod mounts a claim when you run with the restart setting off, the tool refuses and changes nothing.
- If the promote fails after others succeeded, the tool does not undo them; see [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md#if-the-run-stops-part-way).
- If you let the tool restart the pods without a zone, it scales the owners back before you change the record, so the pods can start before the name points at the peer.
- verify: what a pod that starts before the record change mounts, and whether the mount follows the later change.
- If an earlier run stopped before its step 4, the plan lists a workload left at zero replicas by that run.
- With `-restart-pods=false` the tool counts that workload as still to be stopped, and refuses even though the refusal names no pod.
- That workload carries the `csi.qumulo.com/repoint-quiesced-replicas` annotation, whose value is the replica count to restore.
- To clear the refusal, note that count and remove the annotation, for example with `kubectl -n acme-apps annotate deployment orders-db csi.qumulo.com/repoint-quiesced-replicas-`, then bring the workload back to that count in step 7.
- If a demote does not land, the warning says to keep pods away from the old Qumulo cluster and re-run the command when it answers.
- Every run starts with the step 0 check, so a re-run with `-restart-pods=false` refuses while the workloads you brought back in step 7 mount the claims.
- To finish the demote, stop the writers again before the re-run, or re-run without `-restart-pods=false` so the tool scales them down and back itself.

## Where to go next

- [Failover versus failback](../concepts/failover-versus-failback.md) says what the old side does when it answers again.
- [Choose addressing before provisioning](../evaluate/ev8-choose-addressing-before-provisioning-dns-name.md) says what changes after a flip.
- [Understand what replication, recovery points and failover mean here](dr1-replication-recovery-points-failover.md)
