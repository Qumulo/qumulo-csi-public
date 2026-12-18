---
title: 'Check the applications on the DR site'
description: After a failover, read what the VolumeReplication objects, the PV, the pods and the node metrics show about workloads that mount the peer's copy, and which checks only the application itself can make.
type: howto
areas: [replication, repoint, metrics]
requires: ['dr8-fail-over-one-kubernetes-cluster-dns.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 42/71 found; 1 link-only; 28 open
---

# Check the applications on the DR site

This page is for a platform administrator or on-call SRE who has just failed over and wants to know whether the applications run on the copy held by the [peer](../glossary.md#peer-driver) Qumulo cluster.

Run it after any of the failover pages: [DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md), [IP addresses](dr9-fail-over-ip-addresses-switch.md), [DNS outside Route53](dr10-fail-over-with-dns-outside-route53.md) or [two Kubernetes clusters](dr11-fail-over-two-kubernetes-clusters.md).

The driver sees volumes, mounts and replication.

It does not see the application, so the last step lists what only the application can show.

For the terms, see the [glossary](../glossary.md).

## What a running pod shows

- Before a pod starts with a read-write mount, the node creates and removes a hidden file in the mount's root directory.
- A read-only file system error from that probe fails the mount with `FailedPrecondition`.
- A probe that does not finish within the node's time limit fails the mount with `Unavailable`, and the message says the Qumulo cluster may be hung.
- A stale file handle fails the mount with `Unavailable`, and the message says to delete a pod already running on the stale mount so that it is rescheduled.
- Any probe error other than those three is logged as a warning, and the mount goes ahead.
- A read-only file system error on a mount that the node did not just make is also refused with `FailedPrecondition`, but the node leaves the mount in place, because a pod may be running on it.
- A full quota or a directory mode that the pod's user cannot write is such an error, so it does not fail the mount.
- A read-only mount skips the probe: the pod's or the PV's `readOnly: true`, or `ro` in the StorageClass mount options.
- A `ReadOnlyMany` claim without `readOnly: true` is mounted read-write, probed, and refused on a replica.
- A running pod with a read-write mount therefore shows only that the probe did not meet a read-only file system.
- It does not show that the application can write.

## What a refused mount says

- The node refuses a read-write mount of a volume that the Qumulo cluster serves read-only.
- The refusal has the code `FailedPrecondition`.
- Its message starts "replica is read-only; promote before publishing".
- If the [VolumeReplication](../glossary.md#volumereplication-csi-addons) already reads `Primary`, the message says to check the read-only flag of the volume's export on the Qumulo cluster and set it read-write there.
- The message says not to toggle the `VolumeReplication` through `secondary` with `autoResync`, because that resync discards every write made since the failover.
- The message also says to publish the volume read-only if the export is read-only on purpose.
- If the node could not unmount the read-only mount, the message says so, and every retry is refused until that mount is removed or the volume is promoted.
- A mount already in place that turned read-only under a running pod is refused but left mounted, and the message says so.
- The refusal marks a missing step, not a fault: once the export is writable, a retry of the same mount succeeds with no change to any Kubernetes object.

## What the promoted copy's grade says

- After a promote, the end of the relationship on the promoted copy reads `DISCONNECTED`.
- The driver grades a `DISCONNECTED` end `ERROR` with a message that starts "state DISCONNECTED", followed by the recovery point note and any other findings.
- The one exception is a source end whose peer reads as an established read-only target, which the driver grades `DEGRADED` unless its last job reported an error.
- The driver grades `UNKNOWN` when it cannot reach the Qumulo cluster that holds the volume.
- The driver also grades `ERROR` when it sees both copies writable, and it calls that [split brain](../glossary.md#split-brain-driver).
- The promoted copy is the target end of the relationship, and from a target end the driver cannot identify the peer, so it skips the split-brain check.
- A grade without split brain therefore does not prove that the old side is read-only; step 6 makes that check.
- verify: that the `Replicating` condition on the promoted `VolumeReplication` shows the grade and its message.

## Steps

1. **Read the promoted side's state.** For Acme, the promoted object is `orders-db-dr-vr` in `acme-apps`.

   ```sh
   kubectl -n acme-apps get volumereplication orders-db-dr-vr \
     -o jsonpath='{.status.state}{"\n"}{range .status.conditions[*]}{.type}={.status} {.message}{"\n"}{end}'
   ```

   You should now see `Primary` and `Completed=True`.

   Read the message on the `Replicating` line as "What the promoted copy's grade says" above describes.

   verify: whether the state can read `Primary` before the promote has finished on the Qumulo cluster.

2. **Read which Qumulo cluster the claim's PV names.** First find the PV of the claim the pods mount.

   ```sh
   kubectl -n acme-apps get pvc orders-db -o jsonpath='{.spec.volumeName}{"\n"}'
   kubectl get pv <pv-name> -o jsonpath='{.spec.csi.volumeAttributes.server}{"\n"}'
   ```

   You should now see the `server` of the PV: a DNS name such as `qumulo.acme.example.com`, or the peer's host on a [mirrored PV](../glossary.md#mirrored-pv-driver).

   The object cannot say which Qumulo cluster a DNS name now resolves to.

   verify: from a node, that the DNS name resolves to the peer Qumulo cluster's address after the flip.

3. **Check that the pods are running.**

   ```sh
   kubectl -n acme-apps get pods
   ```

   You should now see `Running` for each application pod.

   For what that proves, see "What a running pod shows" above.

4. **Read the events of a pod that is not running.** A pod that stays in `ContainerCreating` may have a refused mount.

   ```sh
   kubectl -n acme-apps describe pod <pod-name>
   ```

   You should now see, in the events, a message that starts "replica is read-only; promote before publishing".

   Read the rest of the message, as "What a refused mount says" above describes.

   verify: the event reason and the full text of the message on a real Kubernetes cluster.

   verify: the Qumulo step that sets an existing NFS export read-write, on a real Qumulo cluster.

5. **Count the refused mounts in the node metrics.** The node pods serve the series `csi_qumulo_rpc_total`, as [Metrics](../reference/metrics.md) describes.

   The endpoint is off by default; the chart value `metrics.enabled` turns it on.

   The node pod serves it on the port in the chart value `metrics.port.node`, `29655` by default.

   Read the series with the label `method` set to `/csi.v1.Node/NodePublishVolume` and the label `code` set to `FailedPrecondition`.

   You should now see a count that stops rising once the pods have started.

   verify: that kubelet retries a refused mount and that the count stops rising after the promote.

6. **Check that the old side is not writable as well.** For Acme, the old side is `orders-db-vr`.

   ```sh
   kubectl -n acme-apps get volumereplication orders-db-vr \
     -o jsonpath='{.status.state}{"\n"}{range .status.conditions[*]}{.type}={.status}{"\n"}{end}'
   ```

   You should now see `Secondary` and `Completed=True` once the old Qumulo cluster answers.

   If the old Qumulo cluster did not answer, the failover printed a warning for the demote; see [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md).

   The old copy stays writable until its demote lands, and its resync discards what was written there after the recovery point.

7. **Know what the failover lost.** A [forced](../glossary.md#force-csi-addons-driver) promote whose source still answers freezes and drains the source like a planned promote.

   Only a forced promote with the source unreachable skips the final sync, and it loses every write the source took after the last [recovery point](../glossary.md#recovery-point-qumulo-driver).

   For that case, the controller pod's driver log says "The recovery point is the achieved RPO".

   You should now know whether the promote was forced; see [Know what a forced failover loses](dr12-know-what-a-forced-failover-loses.md).

8. **Check the application itself.** The driver cannot show any of these, so make each check with the application's own tools.

   - Query the application's own health endpoint or readiness check, and confirm that it reports healthy.
   - Compare the newest record the application holds with the recovery point, to see how much the failover lost.
   - Write a test record through the application and read it back, because a full quota or an unwritable directory still lets the pod start.
   - Read the application's logs since the failover for write or permission errors.

## Where to go next

- [Fail back](dr15-fail-back.md) moves the workloads back to the original Qumulo cluster.
- [Confirm everything is back to normal](dr16-confirm-everything-is-back-to-normal.md) is the checklist after a failback.
- [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md) covers a run that stopped part way.
