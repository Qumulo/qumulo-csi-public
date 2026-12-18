---
title: 'Monitor on OpenShift'
description: Scrape the driver's metrics with the OpenShift user-workload monitoring stack through a ServiceMonitor, admit it through the metrics NetworkPolicy, and place the driver's dashboard in the OpenShift console.
type: howto
areas: [metrics, chart]
requires: ['mo2-turn-on-the-driver-s-metrics.md', '../install/in5-install-on-openshift.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 26/54 found; 3 link-only; 19 open; 6 unchecked
---

# Monitor on OpenShift

This page covers the driver's metrics, alerts and dashboard on an OpenShift [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes).

It covers only what OpenShift changes from [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md) and [Install the dashboard](mo3-install-the-dashboard.md).

For the install, see [Install on OpenShift](../install/in5-install-on-openshift.md).

For the series, see [Metrics](../reference/metrics.md).

For the terms, see [the glossary](../glossary.md).

The examples use the release `qumulo-csi` in the project `qumulo-csi`.

## What to know first

- The chart's own comments name `openshift-user-workload-monitoring` as the namespace of the stack that scrapes the driver on OpenShift.
- verify: that the user-workload stack scrapes the driver's namespace.
- The chart renders a ServiceMonitor only when `metrics.enabled` and `metrics.serviceMonitor.enabled` are `true` and the `monitoring.coreos.com/v1` CRD exists, or `metrics.forceEnable` is `true`.
- The ServiceMonitor selects the driver's two metrics Services in the release's own namespace.
- The chart applies the OpenShift default for `metrics.networkPolicy.from` only when it sees OpenShift: `openshift.enabled` is `true`, or it is `auto` and the cluster serves the `security.openshift.io/v1` SecurityContextConstraints API at render time.
- With that default, the chart admits `openshift-user-workload-monitoring` and `openshift-monitoring` to the controller's metrics ports.
- The chart swaps in those two namespaces only when `from` equals the chart default exactly.
- Any other `from`, even the default plus one entry, is used as you set it, without the two OpenShift namespaces.
- When `metrics.dashboard.namespace` is `openshift-config-managed`, the chart creates the dashboard ConfigMap in that namespace.
- The node pod keeps its metrics endpoint on the host network, so `metrics.port.node` is a port on every node.
- Turning on `metrics.enabled` adds the metrics address, the port and the `POD_IP` variable to the node pod template, so the upgrade restarts the node pods.
- The chart creates the node SCC only when it renders for OpenShift and `openshift.nodeSCC.create` is `true`; it renders for OpenShift when `openshift.enabled` is `true`, or when it is `auto` and the Kubernetes cluster serves SecurityContextConstraints.
- If the platform team supplies the node SCC, nothing in the chart makes it allow the host port; see [Install on OpenShift](../install/in5-install-on-openshift.md).

## Steps

1. **Check that user-workload monitoring is on, with `oc -n openshift-user-workload-monitoring get pods`.**

   ```sh
   oc -n openshift-user-workload-monitoring get pods
   ```

   verify: that an empty result means user-workload monitoring is off.
   If it is off, a cluster admin turns it on first, with `enableUserWorkload: true` in the ConfigMap `cluster-monitoring-config`.
   With it off, the chart still creates the ServiceMonitor and the PrometheusRule, and OpenShift ignores them with no error, so the later checks for those objects pass while nothing is scraped.

2. **Turn on the metrics, the ServiceMonitor and the rules, then upgrade the release.** Put this in your values file.

   ```yaml
   metrics:
     enabled: true
     serviceMonitor:
       enabled: true
     prometheusRule:
       enabled: true
   ```

   Upgrade the release as in [Turn on the driver's metrics](mo2-turn-on-the-driver-s-metrics.md).

   If you render the chart with `helm template` for a GitOps repository, add `metrics.forceEnable: true`.

   The render sees no Kubernetes cluster, so the chart cannot find the `monitoring.coreos.com/v1` CRD.

   For the same reason the chart does not detect OpenShift in an offline render, so also set `openshift.enabled: true`.

   Without it, a `metrics.networkPolicy.from` left at the default admits only a namespace named `monitoring`.

   Alternatively, set `metrics.networkPolicy.from` to the two `openshift-*` monitoring namespaces.

   Check the objects in the project with this command.

   ```sh
   oc -n qumulo-csi get servicemonitor,prometheusrule
   ```

3. **Let the metrics NetworkPolicy admit the stack.**
   If you set `metrics.networkPolicy.enabled` to `true`, leave `metrics.networkPolicy.from` at its default.

   The chart then renders a NetworkPolicy named `qumulo-csi-qumulo-csi-driver-controller-metrics`, which admits the two monitoring namespaces when the chart sees OpenShift.

   The policy selects the controller pods only, not the node pods.

   verify: that the user-workload Prometheus reaches the controller on port 29654.

4. **Check the targets.** In the console, open Observe, then Metrics, and run a query on a series that exists without a driver call.

   ```text
   csi_qumulo_array_info
   ```

   The controller exports this series with one value for each Qumulo cluster that a StorageClass of the driver names, from the moment it starts.

   The series `csi_qumulo_api_reachable` is absent until the driver has called an array, and the driver retires it after an hour with no call.

   verify: that the driver's targets are `up`.

5. **Put the dashboard in the console, then upgrade the release.** Put this in your values file, next to `metrics.enabled`.

   ```yaml
   metrics:
     dashboard:
       enabled: true
       namespace: openshift-config-managed
       labels:
         console.openshift.io/dashboard: "true"
   ```

   The chart's values comments say the Helm user then needs to be able to create ConfigMaps in `openshift-config-managed`.

   The chart adds your `labels` to the labels that every object of the chart carries.

   verify: that the dashboard shows under Observe, then Dashboards.

6. **Read the alerts.**
   The rules are in [Set up alerts](mo4-set-up-alerts.md).

   The chart puts `metrics.prometheusRule.labels` on the PrometheusRule object only, not on each alert.

   Each alert carries only its own `severity` label.

   verify: that the user-workload stack loads the rule from the project `qumulo-csi`.

## If nothing is scraped

- If user-workload monitoring is off, OpenShift ignores the ServiceMonitor and the PrometheusRule with no error; turn it on as in step 1.
- If the ServiceMonitor is missing, check that `metrics.enabled` and `metrics.serviceMonitor.enabled` are both `true`.
- If both are `true` and the ServiceMonitor is still missing, the CRD did not exist when you rendered, so set `metrics.forceEnable`.
- verify: whether your user-workload Prometheus selects ServiceMonitors by a label, which you set under `metrics.serviceMonitor.labels`.
- If the targets are down and the NetworkPolicy is on, check what `metrics.networkPolicy.from` names.
- The default admits the two OpenShift monitoring namespaces only on a render that sees OpenShift, and only while `from` is unchanged.

## Where to go next

- [Set up alerts](mo4-set-up-alerts.md)
- [Watch replication health and the RPO](mo5-watch-replication-health-and-the-rpo.md)
- [Install on OpenShift](../install/in5-install-on-openshift.md)
