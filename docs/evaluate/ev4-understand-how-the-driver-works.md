---
title: Understand how the driver works
description: Read how the Qumulo CSI driver runs in a Kubernetes cluster and reaches the Qumulo cluster, in the order that matters when you evaluate it.
type: howto
areas: [chart, provisioning]
requires: []
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 1/7 found; 2 link-only; 4 open
---

# Understand how the driver works

This page is for the architect or platform administrator who wants the shape of the driver before installing it.
[How the driver works](../concepts/how-the-driver-works.md) owns the detail; this page gives the reading order. For the terms, see the [glossary](../glossary.md).

## Steps

1. **Learn the two kinds of pod.** The chart runs the controller as a [Deployment](../glossary.md#deployment-kubernetes) and the node as a [DaemonSet](../glossary.md#daemonset-kubernetes).
   Read [Two images, two kinds of pod](../concepts/how-the-driver-works.md#two-images-two-kinds-of-pod).

2. **Read what each pod does.** See [What runs in the controller pods](../concepts/how-the-driver-works.md#what-runs-in-the-controller-pods)
   and [What runs in the node pods](../concepts/how-the-driver-works.md#what-runs-in-the-node-pods).

3. **Learn how the controller reaches the Qumulo cluster.** This decides which network paths you must open.
   Read [How the controller reaches the Qumulo cluster](../concepts/how-the-driver-works.md#how-the-controller-reaches-the-qumulo-cluster).

4. **Follow a volume through its life.** Read
   [Create a volume](../concepts/how-the-driver-works.md#create-a-volume),
   [Publish a volume to a pod](../concepts/how-the-driver-works.md#publish-a-volume-to-a-pod),
   [Expand a volume](../concepts/how-the-driver-works.md#expand-a-volume),
   [Snapshot and restore](../concepts/how-the-driver-works.md#snapshot-and-restore) and
   [Delete a volume](../concepts/how-the-driver-works.md#delete-a-volume).

5. **See where replication fits.** Replication is a separate feature. Read
   [Where replication fits](../concepts/how-the-driver-works.md#where-replication-fits) and then [Replication](../concepts/replication.md).

6. **Take the settings from the references.** The StorageClass settings are in
   [StorageClass parameters](../reference/storageclass-parameters.md) and the chart settings in [Chart values](../reference/chart-values.md).
