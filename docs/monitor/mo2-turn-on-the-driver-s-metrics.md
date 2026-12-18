---
title: "Turn on the driver's metrics"
description: Turn on the driver's Prometheus endpoint with the chart, check that the controller and node pods serve it, point Prometheus at it with a ServiceMonitor or Service annotations, and limit who can scrape it.
type: howto
areas: [metrics, chart]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 62/76 found; 3 link-only; 11 open
---

# Turn on the driver's metrics

To see what a default install already gives you, see [Know what works with no configuration](mo1-know-what-works-with-no-configuration.md).
For every series, see [Metrics](../reference/metrics.md).
For every chart value, see [Chart values: metrics](../reference/chart-values-metrics.md).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`.

## What to know first

- The driver starts no HTTP listener and registers no collectors unless it is given a metrics address.
- The chart gives it one only when `metrics.enabled` is `true`, and the chart leaves that value `false`.
- The driver's Qumulo cluster figures are the last value a call produced, and nothing polls the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes).
- An idle driver's gauges are therefore as old as its last request.
- The driver treats a Qumulo endpoint as idle once nothing has called it for an hour.
- The driver looks for idle endpoints every 5 minutes.
- For an idle endpoint it deletes the reachability, capacity, API request, API latency, restore-staging and replication series.
- Those series are then gone, not stale, so an alert on them has nothing to evaluate.
- The per-volume series (`csi_qumulo_volume_quota_bytes`, `csi_qumulo_volume_used_bytes`, `csi_qumulo_volume_replication_protected`) have no cluster label and are not deleted, so they keep their last value.
- The listener serves `/metrics` and `/healthz`, over plain HTTP with no authentication.
- `/healthz` answers `ok` while the process runs, and says nothing about any Qumulo cluster.

## Steps

1. **Choose the ports.**
   - The defaults are `metrics.port.controller` 29654 and `metrics.port.node` 29655.
   - The node pod runs on the host network, so `metrics.port.node` is a port on every node.
   - The chart refuses two metrics ports that are alike.
   - The chart refuses a metrics port that equals a liveness probe port.
   - The chart refuses a metrics port that equals `node.registrarHealthPort`.
   - Against a live Kubernetes cluster, the chart refuses a `metrics.port.node` that another DaemonSet already holds as a host port, and names that DaemonSet.
   - That live check does not compare the other DaemonSet's node selector, so a DaemonSet that holds the port only on other nodes still makes the chart refuse.
   - That live check does not run under `helm template`.
   - The check cannot see host processes that are not DaemonSets.
   - verify: that nothing on your workers listens on 29655, by listing the listening TCP ports on a node.

2. **Turn the endpoint on, then upgrade the release.**
   - Add this block to the values file you used at install.

   ```yaml
   metrics:
     enabled: true
   ```

   - Pass that file to `helm upgrade` as its values file, or tell Helm to reuse the release's values.
   - A values file that holds only this block makes the chart refuse the upgrade, because the upgrade then renders none of the classes the release manages.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   - With `metrics.enabled`, the controller pod listens on all interfaces at `metrics.port.controller`.
   - The node pod binds its own pod IP at `metrics.port.node`.
   - The chart renders the Services `qumulo-csi-qumulo-csi-driver-controller-metrics` and `qumulo-csi-qumulo-csi-driver-node-metrics` only with `metrics.enabled`.
   - The controller Service publishes the ports `metrics.port.controller`, `metrics.port.provisioner` and `metrics.port.resizer`.
   - The controller Service also publishes `metrics.port.snapshotter` when `sidecars.snapshotter.enabled` is `true`.
   - The node Service publishes `metrics.port.node`.
   - With `controller.hostNetwork` on, the chart's comments say the controller's metrics ports become ports on its node.
   - verify: that the pods are replaced after the upgrade, with `kubectl -n qumulo-csi get pods`.

3. **Check the controller endpoint.**

   ```sh
   POD=$(kubectl -n qumulo-csi get pod -l app.kubernetes.io/component=controller -o name | head -1)
   kubectl -n qumulo-csi port-forward "$POD" 29654:29654 &
   curl -s localhost:29654/metrics | grep csi_qumulo_build_info
   ```

   You should now see one `csi_qumulo_build_info` line with the labels `driver_name`, `version`, `commit`, `build_date` and `go_version`.
   The series that need a call to a Qumulo cluster, such as `csi_qumulo_api_reachable`, are absent until the driver has made one.
   The same series are absent again after an hour with no call to that endpoint.

4. **Check a node endpoint.**
   Request `/metrics` on a node's address at `metrics.port.node`.
   You should now see `csi_qumulo_build_info` and the `csi_qumulo_rpc_` series, and no `csi_qumulo_api_` series, because the node service never calls the Qumulo REST API.
   verify: from a host that can reach the node, with `curl -s http://<node-address>:29655/metrics`.

5. **Point Prometheus at the Services.**
   - If you run the Prometheus Operator, set `metrics.serviceMonitor.enabled` to `true`.
   - The chart renders the ServiceMonitor only when the `monitoring.coreos.com/v1` CRD exists, or when `metrics.forceEnable` is `true`.
   - When neither holds, the chart skips the ServiceMonitor.
   - Set `metrics.forceEnable` when you render with `helm template`, because the render sees no Kubernetes cluster.
   - The ServiceMonitor is named `qumulo-csi-qumulo-csi-driver-metrics`.
   - It scrapes `/metrics` on each published port every `metrics.serviceMonitor.interval`, which is `30s` by default.
   - Its scrape timeout is `metrics.serviceMonitor.scrapeTimeout`, which is `10s` by default.
   - If your Prometheus selects ServiceMonitors by label, add that label under `metrics.serviceMonitor.labels`.
   - Without the Operator, put the annotations your Prometheus discovers by under `metrics.service.annotations`.
   - The chart copies that same map onto both Services.
   - A single port annotation such as `prometheus.io/port` can therefore match only one of the Services' ports.
   - verify: that the targets are `up`, in the Prometheus targets page.

6. **Limit who can scrape the controller.**
   - Set `metrics.networkPolicy.enabled` to `true`.
   - List the allowed peers under `metrics.networkPolicy.from`.
   - The default peer is the namespace `monitoring`.
   - On OpenShift, when `metrics.networkPolicy.from` still equals that default, the chart allows `openshift-user-workload-monitoring` and `openshift-monitoring` instead.
   - The NetworkPolicy is named `qumulo-csi-qumulo-csi-driver-controller-metrics`.
   - It admits the controller, provisioner and resizer metrics ports from the listed peers, and the snapshotter port when `sidecars.snapshotter.enabled` is `true`.
   - It opens port 29652 to every source.
   - It opens `sidecars.csiAddons.controllerPort` to every source only when `sidecars.csiAddons.enabled` is `true`.
   - It selects the controller pods only, so it does not cover the node pods.
   - The chart's values comments say a NetworkPolicy changes nothing without a network plugin that enforces it.
   - The chart's values comments say a wrong label on the monitoring namespace breaks scraping.
   - The chart's values comments say a NetworkPolicy does not cover host-network ports.
   - verify: that your network plugin enforces NetworkPolicy, and that a pod outside the peers cannot reach the port.
   - verify: that the sidecar probes on the provisioner and resizer ports still pass under the policy on your network plugin.

## On OpenShift

- The ServiceMonitor selects only the release namespace.
- verify: that user-workload monitoring is on in your OpenShift cluster before you expect the ServiceMonitor to be scraped.

## If the listener does not start

- A listener that fails to start is logged and does not stop the driver's other services.
- The log line says that the metrics listener stopped and that every other service is unaffected.
- The driver logs `serving prometheus metrics` at INFO even when the listener then fails to bind, so that line does not show the endpoint is up.
- To recover, pick a free port and upgrade again.
- verify: that the pods stay Ready when the listener fails to bind.

## Where to go next

- [Install the dashboard](mo3-install-the-dashboard.md)
- [Set up alerts](mo4-set-up-alerts.md)
- [Watch replication health and the RPO](mo5-watch-replication-health-and-the-rpo.md)
