---
title: 'Install the dashboard'
description: Install the chart's Grafana dashboard as a ConfigMap for Grafana or the OpenShift console, or import it by hand, and read its rows and the panels that stay empty until a feature is on.
type: howto
areas: [metrics, chart]
requires: ['mo2-turn-on-the-driver-s-metrics.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 24/34 found; 2 link-only; 8 open
---

# Install the dashboard

This page is for an on-call SRE or platform administrator whose Prometheus already scrapes the driver, as set up in [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md).
It installs the Grafana dashboard that the chart ships, and says how to read it.
For the chart values, see [Chart values: metrics](../reference/chart-values-metrics.md).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`.

## What to know first

- The dashboard needs `metrics.enabled`, because it reads the driver's series.
- With `metrics.dashboard.enabled` true and `metrics.enabled` false, the chart renders no ConfigMap.
- The chart renders the dashboard as a ConfigMap, and it needs no CRD.
- The ConfigMap name is the chart's full name followed by a hyphen and the word dashboard.
- For the release `qumulo-csi` without `fullnameOverride` or `nameOverride`, that name is `qumulo-csi-qumulo-csi-driver-dashboard`.
- With `fullnameOverride` set, the full name is that value, so use it in the `kubectl` commands.
- A release name that contains `qumulo-csi-driver` is used as the full name, so the ConfigMap is the release name followed by a hyphen and the word dashboard.
- The dashboard JSON is in the ConfigMap under the key `qumulo-csi.json`.
- The dashboard has a `datasource` variable, so it names no particular Prometheus.
- The dashboard refreshes every minute and opens on the last six hours.

## Steps

1. **Turn the dashboard on.** Put this in your values file, next to `metrics.enabled`.

   ```yaml
   metrics:
     enabled: true
     dashboard:
       enabled: true
   ```

   Then run `helm upgrade` as in [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md).
   `metrics.dashboard.enabled` is `false` by default.
   You should now see the ConfigMap in the release namespace, unless step 3 moves it.

   ```sh
   kubectl -n qumulo-csi get configmap qumulo-csi-qumulo-csi-driver-dashboard
   ```

2. **Let Grafana find it, if you run kube-prometheus-stack.**
   The ConfigMap carries the label `grafana_dashboard: "1"` by default, and the chart takes more labels from `metrics.dashboard.labels`.
   Add a folder name through `metrics.dashboard.annotations`, such as `grafana_folder`, if your Grafana sidecar reads one.
   The ConfigMap is created in the release namespace unless `metrics.dashboard.namespace` is set.
   verify: that the Grafana sidecar of your installation watches the namespace `qumulo-csi` and the label `grafana_dashboard`.

3. **Or put it in the OpenShift console.**
   Set `metrics.dashboard.namespace` to `openshift-config-managed`.
   Set `metrics.dashboard.labels` to `{console.openshift.io/dashboard: "true"}`.
   The chart's `values.yaml` comments say the Helm user then needs the right to create ConfigMaps in that namespace.
   The ConfigMap is then in that namespace, so change `-n qumulo-csi` to it in the `kubectl` commands.
   The chart adds your labels to its default labels, so the ConfigMap can carry `grafana_dashboard: "1"` as well.
   verify: that the dashboard appears under Observe, then Dashboards, in the console of your OpenShift cluster.

4. **Or import it by hand into any other Grafana.**
   Install it once with `metrics.dashboard.enabled`, and read the JSON from the ConfigMap.

   ```sh
   kubectl -n qumulo-csi get configmap qumulo-csi-qumulo-csi-driver-dashboard \
     -o jsonpath='{.data.qumulo-csi\.json}' > qumulo-csi.json
   ```

   Import the file in Grafana.
   The dashboard has a `Datasource` variable, so pick your Prometheus in its drop-down.
   The dashboard title is `Qumulo CSI driver`.
   verify: that Grafana accepts the file on import and shows the dashboard.

5. **Choose the Qumulo cluster to show.**
   The dashboard has a multi-select variable labelled `Qumulo array`, named `cluster`.
   Its list is the values of the `cluster` label on `csi_qumulo_array_info` and `csi_qumulo_api_requests_total`.
   It starts on All.
   The reachability, REST API calls and array capacity panels filter on this variable.
   `Volumes nearest their quota` does not filter on it.
   The `csi_qumulo_array_info` series holds one entry for each Qumulo cluster that a StorageClass names, so the list can fill before the first call.
   The controller re-reads the StorageClasses at start and every 5 minutes, so a new class can appear up to 5 minutes late.
   A StorageClass whose parameters `CreateVolume` would refuse is left out of `csi_qumulo_array_info`.
   If the controller cannot build its StorageClass client at start, `csi_qumulo_array_info` stays empty and the list shows only arrays the driver has already called.
   verify: that restarting the controller restores `csi_qumulo_array_info` once it can reach the Kubernetes API, because the code starts this loop only at start.
   If a later listing fails, the driver keeps the arrays already exported and tries again after 5 minutes.
   You should now see each of your Qumulo clusters in the list.

6. **Read the rows from the top.**
   The dashboard has six rows, in the order an operator asks the questions.
   The first row is `Is anything broken right now`, with the panels `Arrays reachable`, `Failing RPCs` and `Build`.
   The second row is `CSI RPCs`, with the rate and the latency by method.
   The third row is `Qumulo REST API -- is the array slow, or is Kubernetes?`, with the calls by status, the errors and transport failures, and the latency by endpoint.
   The fourth row is `Capacity and quotas`, with `Array free space` and `Volumes nearest their quota`.
   The fifth row is `Replication -- RPO`, with the recovery point age, the reported state, the queued snapshots and `Volumes without protection`.
   The sixth row is `Sidecars and process`, with the sidecars' latency, the driver's memory and its goroutines.
   `Arrays reachable` shows the lowest value over the selected Qumulo clusters.
   The series `csi_qumulo_api_reachable` is 1 when the last REST call to a cluster got any HTTP answer, and 0 when it failed at the transport.
   A cluster that answers but refuses the driver's credential still reads 1.
   That failure shows in the 401/403 rate under `API calls by status`.
   The series appears only after the driver has called that cluster, and the driver retires it after an hour with no call.
   A new or idle install therefore shows `no data` on `Arrays reachable`, and a healthy one shows `all reachable`.
   You should now see no failing RPCs on a healthy install.

## Panels that stay empty until you turn something on

- `Array free space` reads `csi_qumulo_cluster_free_bytes`, which only a `GetCapacity` call sets, so it needs `sidecars.capacity.enabled`.
- `GetCapacity` fails for a StorageClass whose provisioner Secret name or namespace is templated with `${`.
- An array whose every class is templated that way has no `Array free space` line.
- The replication row needs [csi-addons](../glossary.md#csi-addons-csi-addons) and a protected volume, because the replication series exist only on a controller with replication enabled.
- `Volumes nearest their quota` shows a volume only after a call has read that volume's quota since the controller started.
- A `ListVolumes` call reads the quota of each volume in the page it returns.
- `ControllerExpandVolume` and `CreateSnapshot` also record the quota of the volume they name.
- `ListVolumes` needs `controller.inventory.enabled`.
- The chart deploys no caller of `ListVolumes`.
- verify: that no sidecar in the chart's default install calls `ListVolumes`, because the code read finds none.
- The panel reads `csi_qumulo_volume_used_bytes` divided by `csi_qumulo_volume_quota_bytes`.
- The driver's help text for `csi_qumulo_volume_used_bytes` says it is absent for a volume whose quota the array reported without `capacity_usage`.
- The reachability and capacity panels show the last value a call produced, and not a sample.

## Where to go next

- [Set up alerts](mo4-set-up-alerts.md)
- [Metrics](../reference/metrics.md)
