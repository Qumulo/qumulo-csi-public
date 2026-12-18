---
title: 'Do planned maintenance on a Qumulo cluster'
description: Plan a maintenance window on a Qumulo cluster that the driver serves, know how the driver retries, pauses and mounts while the Qumulo cluster does not answer, and check that volumes and replication are healthy afterwards.
type: howto
areas: [chart, provisioning, metrics]
requires: ['../install/in8-verify-the-install.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 29/64 found; 4 link-only; 31 open
---

# Do planned maintenance on a Qumulo cluster

This page is for a Qumulo storage administrator and a platform administrator who take a [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) out of service for a while, for example a node reboot or a rolling software upgrade.
It says what the driver does on the [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes) while the Qumulo cluster does not answer, and what to do before and after.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the release `qumulo-csi` in the namespace `qumulo-csi` and the workload namespace `acme-apps`.
What Qumulo Core does during maintenance is outside the driver; see Qumulo's own guides.

## When to use this page

- A Qumulo node or the whole Qumulo cluster restarts, or its network path changes, in a planned window.
- A Qumulo Core upgrade runs; if replication is on, also read [Upgrade Qumulo Core when replication is on](ma6-upgrade-qumulo-core-when-replication-is-on.md).
- You need to know in advance which driver operations fail during the window and which wait.

## What the driver does while the Qumulo cluster does not answer

### Controller calls

- The controller gives each call to the Qumulo REST API a timeout of `10s` by default, set by `qumulo.apiTimeout`.
- An answer of 429 or 503 is tried up to `3` times in all.
- One wait between those tries is capped at 5 seconds, even when the Qumulo cluster sends a longer `Retry-After`.
- Without a `Retry-After`, the first wait is about 250 ms and the second about 1 second, each with up to 50% jitter.
- A POST is not retried unless its call site is marked as safe to repeat.
- After 2 calls in a row that the Qumulo cluster does not answer, later calls to that endpoint fail at once.
- They fail at once for 15 seconds, and then one call is let through alone to probe.
- Any answer closes the pause again, an HTTP error included.
- The pause is kept for each endpoint, so a Qumulo cluster that answers is not held back by one that does not.
- A call that fails at once says that the Qumulo cluster did not answer its last calls.
- A request that reaches no Qumulo cluster ends as `Unavailable`, which the provisioner retries.
- A name that does not resolve, or a certificate that does not verify, ends as `InvalidArgument`, which a retry cannot fix.
- A DNS timeout, a refused connection or an I/O timeout is not treated that way, because a Qumulo cluster that restarts answers like that.
- An answer of 500 or above from the Qumulo cluster is also `Unavailable`.
- A volume expansion and a list of snapshots by source answer an outage with `Unavailable` too.
- verify: how long a `CreateVolume` for a new claim waits during a rolling upgrade of Qumulo Core, and that the claim binds once the Qumulo cluster answers.

### Mounts and unmounts on the nodes

- A class that sets no `mountOptions` gets `hard` and `timeo=600`.
- A class that sets `mountOptions` replaces that default whole, and the chart adds no `hard` to it.
- A `hard` mount blocks I/O until the Qumulo cluster answers, which is what `hard` means.
- verify: that a pod with a mounted volume resumes its I/O after the window, on your Qumulo Core version and mount options.
- A new mount is bounded to 90 seconds per `mount` call, so the kubelet gets an error it can retry.
- A health check of a mount gives up after 10 seconds and reports `MountUnresponsive`.
- A plain unmount is given 30 seconds, and `node.unmountTimeout` changes that when set.
- After that the node plugin tries `umount -f` and then `umount -l`, when the Qumulo cluster fails a bounded check or the error names an unresponsive server.
- verify: on a test Kubernetes cluster, that a pod deleted during an outage leaves no mount on the node.

### Monitoring

- With `metrics.enabled` and the starter alerts, the alert `QumuloCSIArrayUnreachable` fires when `csi_qumulo_api_reachable` is 0 for `5m`.
- The series is about the transport: DNS, TCP, TLS or a timeout.
- A Qumulo cluster that nothing has called for an hour is retired from the series.
- For the alert, see [Set up alerts](../monitor/mo4-set-up-alerts.md).

### Replication, when the Qumulo cluster is a peer

- The driver reports the health of a [VolumeReplication](../glossary.md#volumereplication-csi-addons) as unknown when the Qumulo cluster it must read does not answer.
- It reports a degraded health, naming the peer, when the other Qumulo cluster does not answer.
- A promote asks an unanswering peer again twice before it treats the peer as unreachable.
- The first wait is 3 seconds, and the second doubles it.
- A planned promote with no answer from the source is refused with `FailedPrecondition` and the advice to retry with force.
- Do not start a failover for the sake of the maintenance window; see [Know what a forced failover loses](../site-failure/dr12-know-what-a-forced-failover-loses.md).

## Before you start

- Agree the window with the owners of the workloads that use classes on this Qumulo cluster.
- Make sure that the alert for an unreachable Qumulo cluster will not page for a planned window.
- If replication is on, confirm that protection is healthy first, as in [Confirm protection is working](../site-failure/dr6-confirm-protection-is-working.md).

## Steps

1. **List the classes that name this Qumulo cluster, and their mount options.**

   ```sh
   kubectl get storageclass -o custom-columns='NAME:.metadata.name,SERVER:.parameters.server,MOUNT:.mountOptions'
   ```

   You should now see each class with `qumulo.acme.example.com` as its server, and `hard` and `timeo=600` unless you set your own.
   If a class uses `soft`, decide with the workload owner whether an I/O error during the window is acceptable.

2. **Check that the driver is healthy before the window.**

   ```sh
   kubectl -n qumulo-csi get pods
   kubectl -n acme-apps get pvc
   ```

   You should now see the driver pods `Running` and the claims `Bound`.

3. **Silence the unreachable alert for the window.**
   Create the silence in your Alertmanager for `QumuloCSIArrayUnreachable` on the cluster label that names `qumulo.acme.example.com`.
   verify: that the alert and its labels match your silence, in your Alertmanager.

4. **Hold changes to volumes during the window.**
   Do not create, delete, expand or snapshot volumes on the classes of this Qumulo cluster until the window ends.
   You should now have no claim that is waiting on the Qumulo cluster.

5. **Run the maintenance on the Qumulo cluster.**
   Follow Qumulo's own guide for the task.
   verify: which address of `qumulo.acme.example.com` keeps answering while one Qumulo node restarts, because that decides whether `hard` mounts pause or continue.

6. **Check that the driver can reach the Qumulo cluster again.**
   The first call after the maintenance closes the pause; the controller makes one when a claim or a snapshot needs it.

   ```text
   csi_qumulo_api_reachable
   ```

   You should now see the value `1` for `qumulo.acme.example.com`, once a call has been made.
   verify: the value in your Prometheus after the window.

7. **Check the workloads and the claims.**

   ```sh
   kubectl -n acme-apps get pods
   kubectl -n acme-apps get pvc
   ```

   You should now see the pods `Running` and the claims `Bound`.

8. **If replication is on, confirm protection again.**
   Follow [Confirm protection is working](../site-failure/dr6-confirm-protection-is-working.md) and [Watch replication health and the RPO](../monitor/mo5-watch-replication-health-and-the-rpo.md).
   You should now see the recovery point age fall back within your target.

## How to confirm it worked

- The alert `QumuloCSIArrayUnreachable` is not firing, and you removed your silence.
- Pods in `acme-apps` read and write their volumes, and new claims bind.
- Each `VolumeReplication` reports a healthy status, and the recovery point is recent.

## What can go wrong

- A pod whose I/O does not resume after the window: read the node's log and the mount state before you restart anything.
  verify: with `kubectl -n qumulo-csi logs` on the node pod of that node.
- Claims that stay `Pending` with an event naming `Unavailable` mean the Qumulo cluster did not answer yet; they bind after it does.
- Replication metrics that stay missing or frozen after the window: see [Replication metrics are missing or frozen](../fix/fx21-replication-metrics-missing-or-frozen.md).
- A planned failover that was refused: see [Recover from a half-done failover](../site-failure/dr14-recover-from-a-half-done-failover.md).
- For limits that are known and not fixed, see [Known issues and boundaries](../known-issues.md).

## Where to go next

- [Set up alerts](../monitor/mo4-set-up-alerts.md)
- [Upgrade Qumulo Core when replication is on](ma6-upgrade-qumulo-core-when-replication-is-on.md)
