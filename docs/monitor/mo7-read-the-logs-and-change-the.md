---
title: 'Read the logs and change the log level'
description: Read the driver's logs from the controller and node pods, change controller.logLevel and node.logLevel, and learn which lines each level adds and what the driver keeps out of its log lines.
type: howto
areas: [chart, metrics]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 34/39 found; 3 link-only; 2 open
---

# Read the logs and change the log level

This page is for an on-call SRE who needs to read what the driver did and to turn up its detail while chasing a fault.
It reads the logs of the [controller pod](../glossary.md#controller-pod-driver-kubernetes) and the [node pod](../glossary.md#node-pod-driver-kubernetes), and sets the level for each.
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`.

## What to know first

- The driver container writes its log to standard error, one line of `key=value` text for each entry.
- The driver container is named `qumulo-csi-driver` in both pods.
- The driver's error message names four levels: `debug`, `info`, `warn` and `error`.
- The driver refuses to start on a level it cannot read, and says that it wants `debug`, `info`, `warn` or `error`.
- The chart takes the level from `controller.logLevel` and `node.logLevel`, and both start at `info`.
- The chart's schema allows only those four values for each.
- The two values are separate, so you can raise one pod type and leave the other.
- The level applies to the driver container and not to the sidecars.
- The chart sets verbosity level 2 on the provisioner, resizer, snapshotter, health monitor and csi-addons sidecars on the controller.
- The snapshotter, health monitor and csi-addons sidecars run only when you enable them.
- On the node, the chart sets verbosity level 2 on the node-driver-registrar sidecar.
- The liveness-probe sidecar gets no verbosity flag and takes no `extraArgs`.
- You change the detail of any other sidecar through its `extraArgs`, which the chart appends after its own flags.
- The mount library's messages go through the same logger as the driver's own lines, so a failed mount is one line at level `ERROR`.
- The driver logs one line for every RPC that fails, at level `ERROR`, with the method, the duration and the error.
- The driver logs a line for an RPC that succeeds only at `debug`.

## Steps

1. **Read the controller's log.**

   ```sh
   kubectl -n qumulo-csi logs -l app.kubernetes.io/component=controller -c qumulo-csi-driver --tail=100
   ```

   You should now see lines in the form `time=… level=INFO msg=…`.
   With two controller replicas, the selector returns the lines of both pods.
   With `controller.leaderElection` on, the chart gives the provisioner, resizer, snapshotter and health monitor sidecars each their own leader election.
   verify: which controller pod holds each lease on your Kubernetes cluster, with `kubectl -n qumulo-csi get lease`, and so which pod's log holds a given failing call.

2. **Read a node's log.**

   ```sh
   kubectl -n qumulo-csi logs -l app.kubernetes.io/component=node -c qumulo-csi-driver --tail=100
   ```

   At level `debug`, you should now see the node service's `nodepublishvolume: mounting` and `nodeunpublishvolume: unmounting` lines.
   To read one node, name its pod instead of the selector.

3. **Find the failing calls.**
   Look for `"rpc failed"`, which carries the `method` and the `error`.

   ```sh
   kubectl -n qumulo-csi logs -l app.kubernetes.io/component=controller -c qumulo-csi-driver --tail=-1 | grep 'rpc failed'
   ```

   You should now see each failed call and why it failed.

4. **Raise the level and upgrade the release.**
   Add the pod type that you are chasing to the values file you installed with, and leave the other out.
   This example sets the controller only; to chase a node fault, set `node.logLevel` instead.

   ```yaml
   controller:
     logLevel: debug
   ```

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see the pods roll, and `rpc served` lines for the calls that succeed.
   The chart's values say the node DaemonSet rolls one node at a time by default.
   With `controller.leaderElection` off and no `controller.strategy`, the chart sets the controller Deployment to `Recreate`.
   verify: that the pods roll after a change of `logLevel` alone, and what the roll does to mounts and storage operations meanwhile, with `kubectl -n qumulo-csi get pods`.

5. **Put the level back.**
   Set the value you raised to `info` again, and upgrade.
   You should now see the `rpc served` lines stop.
   `debug` is noisier, so keep it only while you chase the fault.

## What the log holds

- At `info`, the driver logs its start and its stop, and the shutdown that drains in-flight RPCs.
- At `info`, it also logs when it serves the metrics listener, and when capacity reporting or the volume inventory is enabled.
- At `warn`, it logs a setting that weakens a guarantee, such as a disabled TLS check for the Qumulo REST API.
- At `info`, a volume operation logs the decision it took, such as adopting an export that already serves a volume.
- At `debug`, each RPC that succeeds is logged with its method and duration.
- At `debug`, a capacity request logs when the quota under a class's `basePath` is tighter than the free space of the Qumulo cluster.
- The `ERROR` line of a failed RPC carries the error text that the driver returned to the caller.

## What the driver keeps out of the log

- The line for an RPC logs its method, duration and error, and it does not log the request.
- An error about a Secret names the keys that the Secret has, and never their values.
- verify: that no token appears in the logs of your install, by searching a log taken at `debug` for the first characters of your token.

## Where to go next

- [Know what works with no configuration](mo1-know-what-works-with-no-configuration.md)
- [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md)
- [Chart values](../reference/chart-values.md)
