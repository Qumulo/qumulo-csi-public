---
title: 'Collect logs for a support case'
description: Gather the logs and object listings of each driver component, the controller, the node DaemonSet, the sidecars and csi-addons, so that a support case carries what each one shows.
type: troubleshooting
areas: [chart, metrics]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 22/32 found; 10 open
---

# Collect logs for a support case

This page is for an on-call SRE who must hand the driver's evidence to Qumulo support.
To read the logs and change the level, see [Read the logs and change the log level](../monitor/mo7-read-the-logs-and-change-the.md).
To list what the driver created on a Qumulo cluster, see [List what the driver created on each Qumulo cluster](../monitor/mo8-list-what-the-driver-created-on.md).
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `qumulo-csi` for the driver and `acme-apps` for the workload.

## Symptom

- A volume, a snapshot or a replication call fails, and you need to send evidence that shows why.

## What to collect first

- The failing object: `kubectl -n acme-apps describe pvc acme-data`.
- The driver pods and the node each runs on: `kubectl -n qumulo-csi get pods -o wide`.
- The values: `helm -n qumulo-csi get values qumulo-csi`.
- Check the values for a credential before you send them.
- The version: the start line `starting qumulo csi driver` names the version and commit.

## The controller

- The Deployment's pods carry the label `app.kubernetes.io/component=controller`.
- The driver container is `qumulo-csi-driver`.
- Its log shows each failed call as `rpc failed`, with the method and the error.
- Command:

```sh
kubectl -n qumulo-csi logs -l app.kubernetes.io/component=controller -c qumulo-csi-driver --prefix
```

## The node pods

- The DaemonSet's pods carry the label `app.kubernetes.io/component=node`.
- Command:

```sh
kubectl -n qumulo-csi logs -l app.kubernetes.io/component=node -c qumulo-csi-driver --prefix
```

- Its log shows the mount and unmount of each volume on that node.
- For a mount fault, collect the log of the node pod on the node that runs the failing workload.

## The sidecars

- The provisioner container is `csi-provisioner`.
- Its log shows why a claim did not provision, as the provisioner sees it.
- The resizer container is `csi-resizer`.
- The snapshotter container is `csi-snapshotter`, present when snapshots are on.
- The health monitor container is `csi-external-health-monitor-controller`.
- The liveness probe container is `liveness-probe`, in both pod types.
- The node registrar container is `node-driver-registrar`.
- Its log shows whether the node registered with the kubelet.
- Command, for one sidecar:

```sh
kubectl -n qumulo-csi logs -l app.kubernetes.io/component=controller -c csi-provisioner --prefix
```
- Each sidecar except `liveness-probe` logs at verbosity 2, set by the chart.

## csi-addons

- The container is `csi-addons`, in the controller pod.
- Command:

```sh
kubectl -n qumulo-csi logs -l app.kubernetes.io/component=controller -c csi-addons --prefix
```
- Its log shows the replication calls it receives and sends.
- verify: which csi-addons objects, such as `VolumeReplication` and `VolumeReplicationClass`, to add to a case: `kubectl get volumereplication -A -o yaml`.

## Before you send

- Raise the driver's level to `debug` only while the fault repeats, as in [Read the logs and change the log level](../monitor/mo7-read-the-logs-and-change-the.md).
- Add the listing of the objects the driver made on the Qumulo cluster, as in [List what the driver created on each Qumulo cluster](../monitor/mo8-list-what-the-driver-created-on.md).
- verify: that a log taken at `debug` holds no token, by searching it for the first characters of your token.
