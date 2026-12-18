---
title: Frequently asked questions
description: Short answers to the questions an operator asks first about the Qumulo CSI driver v0.1.5, each with a link to the page that owns the fact.
type: reference
areas: [provisioning, replication, metrics]
requires: []
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 14/34 found; 14 link-only; 6 open
---

# Frequently asked questions

This page is for a platform administrator or on-call SRE who has the driver at v0.1.5 in front of them. Each answer is short and
points to the page that owns the fact.

## Install

### Which Kubernetes and Helm versions does the chart need?

The chart needs Kubernetes 1.35.0 or later and Helm 3.13.0 or later.

See [Supported features and limits](reference/supported-features-and-limits.md#platform-floor-and-architectures).

### Why are there two images?

The controller image serves the controller service, and the node image serves the node service and adds an NFS client userland.

See [How the driver works](concepts/how-the-driver-works.md#two-images-two-kinds-of-pod).

### Are metrics on by default?

No, the chart leaves them off.

See [Metrics](reference/metrics.md#turning-metrics-on).

### Does the chart turn on replication?

No, the [csi-addons](glossary.md#csi-addons-csi-addons) sidecar is off by default.

See [Chart values](reference/chart-values.md).

## Addressing and volume layout

### Should the server be a DNS name or an IP address?

Use a [DNS name](glossary.md#dns-name-dns) you control, and an IP address only where a name is not possible.

See [Choose addressing before provisioning](evaluate/ev8-choose-addressing-before-provisioning-dns-name.md).

### Can I change the server of a StorageClass later?

A change affects only new volumes, because each volume's handle holds the `server`, the REST endpoint and the path it was created with.

A volume that already exists keeps the server in its handle, so the driver keeps using that server for it.

See [Choose addressing before provisioning](evaluate/ev8-choose-addressing-before-provisioning-dns-name.md#why-the-choice-is-made-once).

### Which volume layout should I use?

Start with a [shared subdirectory](glossary.md#shared-subdirectory-driver); choose a [dedicated export](glossary.md#dedicated-export-driver) only when you need a per-volume client list, a network tenant or Kerberos.

See [Choose a volume layout](evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md).

### Does the driver create the NFS export?

For a shared-subdirectory class it does not, and an administrator creates the [export](glossary.md#export-qumulo) first.

For a dedicated-export class it creates one export for each volume.

## Replication and failover

### What does replication protect, and what can a failover lose?

Replication copies a volume's directory to a [peer](glossary.md#peer-driver) Qumulo cluster, and a forced failover loses the writes made after the [recovery point](glossary.md#recovery-point-qumulo-driver).

See [Understand what replication, recovery points and failover mean here](site-failure/dr1-replication-recovery-points-failover.md).

### Which failover applies to me?

It depends on whether the StorageClass `server` value is a DNS name or an IP address.

For a DNS name, you flip the DNS record to the peer Qumulo cluster and restart the pods, and no Kubernetes object changes.

For an IP address, you rebind each claim to the peer with the pods stopped.

See [Which failover applies to you](decisions/which-failover-applies.md).

### Does deleting a volume delete its DR copy?

No; the replica on the peer stays and you remove it by hand.

See [Known issues and boundaries](known-issues.md#replication).

### Is the repoint tool in the release?

No, it is not published in a release, and you run it from a source checkout.

See [qumulo-csi-repoint command](reference/qumulo-csi-repoint.md).

## What is not supported

### What does the driver refuse?

It refuses block volumes, cloning a live volume, IPv6 addresses in `server` and any unknown StorageClass parameter.

See [Supported features and limits](reference/supported-features-and-limits.md).

### Do file locks work across nodes?

On an NFSv3 class locks hold within one node only, and the NFSv4.1 protocol is the choice for a workload that shares file locks.

See [Known issues and boundaries](known-issues.md#access-and-locking).

## Reading metrics

### How do I see how old my DR copy is?

Read the series `csi_qumulo_replication_recovery_point_age_seconds`, which is the [RPO](glossary.md#rpo-general).

See [Metrics](reference/metrics.md#series-the-driver-exports).
