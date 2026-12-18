---
title: 'Fail over: one Kubernetes cluster, DNS name'
description: Move the workloads of one namespace to the peer Qumulo cluster with the repoint tool, when both sides live in one Kubernetes cluster and the StorageClass server is a DNS name.
type: howto
areas: [repoint, replication]
requires: ['dr5-pre-create-the-dr-objects-with.md', 'dr6-confirm-protection-is-working.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 54/66 found; 1 link-only; 11 open
---

# Fail over: one Kubernetes cluster, DNS name

**Stop writers first.** A promote freezes the source, and a frozen source drops appends it has already acknowledged, without an error.
The [repoint tool](../glossary.md#repoint-tool-driver) stops them for you: before it promotes, it scales the owner of every pod that mounts an affected claim to zero and waits until those pods are gone.
It refuses to promote while such a pod is still there.

This page is for a platform administrator or on-call SRE who must move the workloads of one namespace to the [peer](../glossary.md#peer-driver) Qumulo cluster.
It fits when both sides of every pair live in one namespace of one Kubernetes cluster, and the StorageClass `server` is a [DNS name](../glossary.md#dns-name-dns).
For an IP address, or to check which case is yours, see [Which failover applies to you](../decisions/which-failover-applies.md).
For why a DNS name is the choice, see [Choose addressing before provisioning](../evaluate/ev8-choose-addressing-before-provisioning-dns-name.md).
To practise first, see [Rehearse a failover](dr7-rehearse-a-failover-dr-drill.md).

## Before you start

- The protected volumes have mirrored pairs, written as in [Pre-create the DR objects](dr5-pre-create-the-dr-objects-with.md).
- Without a mirrored pair in the namespace, the tool stops with an error and changes nothing.
- On two Kubernetes clusters the tool finds no pairs at all, so this page does not apply; see [Choose the DR topology](../evaluate/ev7-choose-the-dr-topology-one-or.md).
- You run the tool from a source checkout, against the current context of your kubeconfig; see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).
- If your zone is in Route53, the machine needs the `aws` CLI with a profile that can read the hosted zone and change its records.
- The kubeconfig context must list PersistentVolumes and `VolumeReplicationClass` objects, which are cluster-scoped, so a role limited to the namespace stops at the first read.
- In the namespace, the context must list pods and claims, get, list and patch `VolumeReplication` objects, and list and patch Deployments, StatefulSets and ReplicaSets.
- The driver's API token needs `PRIVILEGE_SNAPSHOT_READ` and `PRIVILEGE_SNAPSHOT_WRITE`, or every planned promote fails; see [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).

## What the tool does and what you do

| Step | Done by | What happens |
|---|---|---|
| 0, quiesce | The tool | Scales the owners of the affected pods to zero and records each original replica count on the owner. |
| 1, promote | The tool, then the driver | Sets the mirrored side's `VolumeReplication` to primary and waits up to `-wait`, 5 minutes by default, until it reports Primary and Completed. |
| 2, demote | The tool | Sets the old side to secondary with `autoResync` true, which is not offered as a choice. |
| 3, DNS | The tool in Route53, otherwise you | With a Route53 hosted zone, the tool changes the record with a TTL of `-dns-ttl`, 60 seconds by default, and waits that long. |
| 3, DNS | You, outside Route53 | Without a hosted zone, the tool prints the record change, changes nothing and does not wait. |
| 4, restore | The tool, unless `-restart-pods=false` | Scales each owner back to the count it recorded. |
| After | You | Re-run the command once the old Qumulo cluster answers, if its demote did not complete. |

## Planned or forced: the driver decides

- You do not choose between a planned and a forced failover; the driver's promote asks the source Qumulo cluster first.
- If the source does not answer at once, the driver asks again with a growing wait before it treats the source as unreachable.
- When the source answers, the driver freezes and drains it before making the peer writable, even when the request carries [force](../glossary.md#force-csi-addons-driver).
- When the source stays silent, the driver refuses an unforced promote and says that a planned promote needs the source.
- A forced promote skips the final sync and logs that the recovery point is the achieved RPO. verify: the csi-addons controller re-sends a refused promote with force by itself when the source Qumulo cluster is powered off.
- A forced failover loses every write made on the source after the last [recovery point](../concepts/recovery-point.md); for the layers in detail, see [Failover versus failback](../concepts/failover-versus-failback.md).

## Steps

1. **Confirm the path.** Read the `server` of each StorageClass the namespace uses.

   ```sh
   kubectl get storageclass <class> -o jsonpath='{.parameters.server}'
   ```

   You should now see a DNS name, such as `qumulo.acme.example.com`.
   If you see an IP address, stop and follow [Which failover applies to you](../decisions/which-failover-applies.md) instead.

2. **Know what you will lose.** Read each volume's recovery point age as in [Confirm protection is working](dr6-confirm-protection-is-working.md).
   You should now see an age for each volume, which bounds what a forced failover loses.
   verify: the age you read just before the failover matches the writes missing on the peer after a forced failover.

3. **Choose who changes the DNS record, and the time limits.**
   - In Route53, you add `-route53-zone-id` with the hosted zone id, and `-aws-profile` when the zone is not in your default AWS profile.
   - The tool writes an A record, so the target must be an IPv4 address. If the mirrored PV's `server` is a name, add `-dns-target` with the peer Qumulo cluster's address, such as `203.0.113.60`.
   - When the namespace uses more than one record, one bare address is refused; name each, such as `-dns-target qumulo.acme.example.com=203.0.113.60,files.acme.example.com=203.0.113.61`.
   - When one record serves volumes whose writable copies are on different Qumulo clusters, the run is refused whatever `-dns-target` says; give each Qumulo cluster its own record, or fail those volumes over separately.
   - In any other DNS, the default run scales the owners back right after it prints the record change, before you have made it.
   - So in any other DNS, scale the owners of the workloads in the namespace to zero yourself, note their replica counts, and add `-restart-pods=false`.
   - Wait until those pods are gone before the real run, because a pod that is still terminating counts as mounting its claim.
   - With `-restart-pods=false` the tool scales nothing, and it refuses to promote while a pod still mounts an affected claim.
   - The whole run stops when `-timeout` runs out, 30 minutes by default for `failover`.
   - Each wait on one object is bounded by `-wait`, 5 minutes by default: the quiesce, each promote, and each demote.
   - With the old Qumulo cluster down, each demote waits up to `-wait`, toggles a spec field once, then waits up to `-wait` again.
   - So allow one `-wait` for the quiesce, one for each promote, two for each demote, and `-dns-ttl` for each record; for three pairs at the defaults that is just over 50 minutes, so pass `-timeout=60m`.
   - A shorter `-wait` also shortens the promote wait, and a promote that misses it stops the run.

   You should now know which flags your run carries.
   verify: the sequence of scaling down by hand, running with `-restart-pods=false`, changing the record and waiting one TTL, on a real Kubernetes cluster.

4. **Plan the failover.** A dry run is the default and changes nothing. For Acme, with Route53:

   ```sh
   go run ./cmd/qumulo-csi-repoint failover -namespace acme-apps \
     -route53-zone-id Z0123456789ABC -dns-target 203.0.113.60
   ```

   You should now see the five steps, from step 0 to step 4, and the line `# dry run: nothing was changed` on the error stream.
   If a line starting `# NOTE: applied as it stands, this plan would stop at step 0` appears, stop the pods it names yourself first.
   Such pods are bare pods and pods whose owner is a kind the tool will not scale.
   With `-restart-pods=false` that note does not cover Deployments, StatefulSets or ReplicaSets: if step 0 of the plan lists any owner or pod, the real run refuses to promote.
   A warning that the address is not derivable from the objects means the run needs `-dns-target`.

5. **Run it for real.** Add `-dry-run=false` to the command from step 4.
   In Route53, the tool first reads the hosted zone and refuses a record outside it, before anything is changed.
   You should now see a line for each owner it scales down, such as `# 0/4 acme-apps/Deployment/orders-db: 3 -> 0 replicas`.
   You should then see a line for each promote, such as `# 1/4 acme-apps/orders-db-dr-vr: replicationState=primary`.
   If the source is down, the promote takes longer, because the driver asks the source again, with a growing wait, before it refuses an unforced promote.

6. **Read the demote lines.** For each pair the tool prints a line such as `# 2/4 acme-apps/orders-db-vr: replicationState=secondary, autoResync=true`.
   If the old Qumulo cluster is down, you should see a warning that the object has not reached Secondary, telling you to keep pods away from the old Qumulo cluster and re-run when it answers.
   The run goes on after that warning.
   Once the old Qumulo cluster answers, `autoResync` makes it the target again; for what that resync discards, see [Failover versus failback](../concepts/failover-versus-failback.md#on-the-old-source-after-a-failover).
   verify: the csi-addons controller runs the resync on the old side once the old Qumulo cluster answers, with no action from you.

7. **Point the record at the peer and bring the workloads back.**
   In Route53, you should see `# 3/4 DNS: qumulo.acme.example.com -> 203.0.113.60 (TTL 60s)` and then a wait of `-dns-ttl` seconds.
   You should then see a line for each owner scaled back, such as `# 4/4 acme-apps/Deployment/orders-db: 0 -> 3 replicas`.
   In any other DNS, the tool prints `# 3/4 DNS: point` with the record and the target and changes nothing. Change the record yourself, wait at least one TTL, then scale the owners back to the counts you noted.
   That wait is `-dns-ttl`, not the TTL the old record carried, so pass a `-dns-ttl` at least as long as the old one.
   verify: a pod recreated after the TTL mounts the peer Qumulo cluster through the same PVC and PV.
   verify: whether resolvers that cached the old record under a longer TTL than `-dns-ttl` keep pods on the old Qumulo cluster.

8. **Check the result.** The run ends with a summary.
   You should now see `COLD RUN` when every promote changed state.
   A line that says a step did not complete means the failover is not finished.
   A re-run reads `PARTIAL RUN` or `RE-RUN` instead; see [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md).
   A demote that is Secondary but degraded also counts as not complete, and the tool warns not to fail back until it is.
   Read the state of the promoted object:

   ```sh
   kubectl get volumereplication orders-db-dr-vr -n acme-apps -o jsonpath='{.status.state}'
   ```

   You should now see `Primary`.
   verify: the workload reads the data it had at the recovery point and can write on the peer's copy.

## If the run stops part way

- A promote that fails, or misses `-wait`, stops the run before step 2, and every owner scaled down in step 0 stays at zero.
- That includes a promote whose driver is still draining a source that answers; raise `-wait` and re-run.
- A promote that fails after others succeeded leaves those promoted, and the tool does not undo them.
- Fix the failed object and run the same command again; a re-run finds the promoted objects already primary.
- If an owner cannot be scaled back, the run ends with an error that names it, and its original count is in the `csi.qumulo.com/repoint-quiesced-replicas` annotation.
- A run interrupted after step 0 leaves owners at zero; the next run brings back every owner that still carries that annotation.
- A run with `-restart-pods=false` refuses to promote while any owner carries that annotation, so scale it back and remove the annotation first, or re-run without that flag.
- When `-timeout` runs out, the steps still to come fail at once: in Route53 the record is not changed, and every owner scaled down in step 0 stays at zero.
- A re-run with a larger `-timeout` resumes, and it waits again on each demote that has not landed; see [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md).
- A planned promote that fails after the freeze can leave the source frozen, and a frozen source drops acknowledged appends, so do not bring the workloads back on the old side.
- A later promote of that side lifts that freeze once the peer can be read.
- A resync on the DR side, after you set it back to secondary, also lifts it while the freeze marker has not expired; see [There is no rollback](dr14-recover-from-a-half-done-failover.md#there-is-no-rollback).
- A bare pod the tool deleted with `-allow-bare-pods` is not recreated; apply its manifest yourself.

## After the failover

- After the flip, some operations on these volumes can be refused, depending on how the class names the REST endpoint; see [After a DNS flip](../evaluate/ev8-choose-addressing-before-provisioning-dns-name.md#after-a-dns-flip).
- To move back later, run `failback`; see [Failover versus failback](../concepts/failover-versus-failback.md#failback).

## Where to go next

- [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md) lists every flag and refusal.
- [Recovery point](../concepts/recovery-point.md) explains the age you read in step 2.
- [Understand what replication, recovery points and failover mean here](dr1-replication-recovery-points-failover.md)
