---
title: 'Know what works with no configuration'
description: See which health and usage signals a default install of the driver gives you without turning on its metrics, read them with kubectl, and learn which Qumulo cluster facts stay invisible until you enable the metrics endpoint.
type: howto
areas: [metrics, chart]
requires: ['../install/in8-verify-the-install.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 17/29 found; 3 link-only; 9 open
---

# Know what works with no configuration

This page is for an on-call SRE who runs the driver with the chart's defaults and wants to know what is already watchable.
It lists what you can read from a default install and how to read it.
It also lists what you cannot see until you turn on the metrics, which the chart leaves off by default (`metrics.enabled` is `false`).
To turn them on, see [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `qumulo-csi` and the release `qumulo-csi`.

## What a default install gives you

| Signal | Where you read it | Needs |
|---|---|---|
| Volume usage in bytes and inodes | The [kubelet](../glossary.md#kubelet-kubernetes), which asks the node pod for it | Nothing |
| Pod and container readiness | `kubectl get pods` | Nothing |
| Registration of the driver on each node | The `CSINode` objects | Nothing |
| Failures to provision or mount a volume | The events on the claim or the pod | Nothing |
| The driver's log lines | `kubectl logs` | Nothing |
| Driver metrics from the Qumulo cluster | A Prometheus scrape | `metrics.enabled`, plus a way for your Prometheus to find the Services |
| Volume health conditions such as `MountUnresponsive` | The node service answers a volume-health request | Nothing on the driver side |

## Steps

1. Read the volume usage that the kubelet reports.
   The node pod answers the kubelet's volume statistics request for each mounted volume.
   The answer carries bytes and inodes, each with a total, a used and an available figure.
   Read the kubelet's own series for one node with this command.

   ```sh
   kubectl get --raw "/api/v1/nodes/<node>/proxy/metrics" | grep kubelet_volume_stats
   ```

   You should now see `kubelet_volume_stats_` series for each volume that a pod on that node mounts.
   verify: the series names, and that the capacity series matches the directory quota of the volume, on a real Kubernetes cluster.

2. **Know how the driver bounds that request.**
   The driver waits at most ten seconds for one stat of a volume's mount.
   A wait that runs out answers `DeadlineExceeded`.
   While one stat of a path is still blocked, the next request for that path joins it, so a hung mount does not start a new call each time.
   A path that exists but has nothing mounted on it answers `NotFound`, so the kubelet gets no statistics rather than the node's own disk.
   You should now see no usage for a volume whose NFS mount hangs, and the node pod's log records the first timeout of a path as an error.
   The driver's request log also writes an `rpc failed` line at error level for every request that fails, so each kubelet poll that answers `DeadlineExceeded` adds one.

3. Read the pod state with this command.

   ```sh
   kubectl -n qumulo-csi get pods
   ```

   The node pod's `node-driver-registrar` container reports ready only through its own `/healthz` check, which the chart's probes poll.
   Neither the controller nor the node contacts a Qumulo cluster to answer a probe.
   You should now see every pod `Running` with all containers ready.
   For the full set of install checks, see [Verify the install](../install/in8-verify-the-install.md).

4. Read the events of a claim that is stuck with this command.

   ```sh
   kubectl describe pvc <claim-name> -n acme-apps
   ```

   The chart runs the `csi-provisioner` sidecar in the controller pod, and it is the one that reports provisioning errors on the claim.
   verify: a failure to reach a Qumulo cluster, or a token that fails, shows as a `ProvisioningFailed` event with the driver's error text, on a real Kubernetes cluster.

5. Read the driver log of a controller pod with this command.

   ```sh
   kubectl -n qumulo-csi logs <controller-pod> -c qumulo-csi-driver
   ```

   The driver container of both pods is named `qumulo-csi-driver`.
   The chart runs two controller replicas by default, with leader election on (`controller.leaderElection`).
   Read the log of each controller replica, because the sidecars of the standby replica may not call its driver.
   verify: which replica holds leadership, and that the standby's driver log holds no provisioning calls, on a real Kubernetes cluster.
   The chart sets the log level with `controller.logLevel` and `node.logLevel`, and both start at `info`.
   The accepted levels are `debug`, `info`, `warn` and `error`.
   You should now see key-value log lines on standard error.
   At `info` you see the `rpc failed` line, which carries the method and the error.
   The `rpc served` line is written only at `debug`, so set `controller.logLevel` or `node.logLevel` to `debug` to see it.

## What you cannot see without the metrics

- The reachability of a Qumulo cluster is a metric, `csi_qumulo_api_reachable`, so it needs `metrics.enabled`.
- That gauge is `1` when the last REST call got any HTTP answer, including 401 and 403, and `0` only when the call failed at the transport.
- A refused credential shows in the 401 and 403 counts of `csi_qumulo_api_requests_total`, not in that gauge.
- The reachability gauge is retired after an hour with no call.
- The quota and usage as the Qumulo cluster reports them are metrics too, so they need `metrics.enabled`.
- The recovery point age of a replicated volume is a metric as well, so it needs `metrics.enabled`.
- The starter alerts need `metrics.enabled` and also `metrics.prometheusRule.enabled`, which is `false` by default.
- The dashboard needs `metrics.enabled` and also `metrics.dashboard.enabled`, which is `false` by default.
- A ready controller says nothing about a Qumulo cluster, because the probe is process-only by design.
- For every series, see [Metrics](../reference/metrics.md).

## Where to go next

- [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md)
- [Verify the install](../install/in8-verify-the-install.md)
