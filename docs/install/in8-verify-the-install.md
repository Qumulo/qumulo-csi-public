---
title: 'Verify the install'
description: Confirm that the controller and node pods run, that every node registered the driver with the kubelet, and that the chart's readiness test passes, and learn what these checks do not prove.
type: howto
areas: [chart]
requires: ['in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 21/24 found; 2 link-only; 1 open
---

# Verify the install

This page is for a platform administrator who has just installed the driver with [Install with Helm](in2-install-with-helm.md).
It checks the driver on the [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes), and it does not call the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`.

## What to know first

- A ready controller does not show that a Qumulo cluster is reachable.
- A ready controller does not show that the token works.
- Neither the controller nor the node contacts a Qumulo cluster to answer a probe.
- The chart does this on purpose: an earlier probe called the cluster and reported healthy while every provision failed.
- One controller serves many Qumulo clusters, chosen per [StorageClass](../glossary.md#storageclass-kubernetes), so there is no single cluster to health-check.
- A failure to reach a Qumulo cluster, or a token that fails, shows as `ProvisioningFailed` events on the claim that named the cluster.
- To prove the path to a Qumulo cluster, continue with [Create a first test volume](in9-create-a-first-test-volume.md).

## Steps

1. **List the pods.**

   ```sh
   kubectl -n qumulo-csi get pods
   ```

   The chart runs two [controller pod](../glossary.md#controller-pod-driver-kubernetes) replicas by default, set by `controller.replicaCount`.
   The [node pods](../glossary.md#node-pod-driver-kubernetes) come from a [DaemonSet](../glossary.md#daemonset-kubernetes), one for each node it selects.
   Pod names start with the release name and the chart name, so the release `qumulo-csi` gives `qumulo-csi-qumulo-csi-driver-`.
   You should now see every pod `Running` with all of its containers ready.
   A pod in `ErrImagePull` or `ImagePullBackOff` never started, and its events give the reason.
   verify: that a sidecar restarts no more than once or twice on a first install while the driver image pulls.

2. **Count the node pods against the nodes.**

   ```sh
   kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
   kubectl get nodes
   ```

   A node that runs no node pod cannot mount this driver's volumes.
   When `node.nodeSelector` is set, only the nodes that it matches run a node pod.
   You should now see one node pod on each node where volumes will be mounted.

3. **Check the CSIDriver object.**

   ```sh
   kubectl get csidriver csi.qumulo.com
   ```

   The chart names the object after `driverName`, which is `csi.qumulo.com` by default.
   The object is cluster-scoped, so a second release needs another `driverName`.
   You should now see the object listed.

4. **Check that every node registered the driver.** This is the check that explains a pod stuck in `ContainerCreating` on one node but not on another.

   ```sh
   kubectl get csinodes -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.drivers[*].name}{"\n"}{end}'
   ```

   The kubelet registers the driver through the registrar sidecar in each node pod.
   The default `kubeletDir` is `/var/lib/kubelet`.
   A Kubernetes distribution that keeps the kubelet directory elsewhere needs `kubeletDir` set to that directory.
   You should now see `csi.qumulo.com` on every node that runs a node pod.
   verify: which nodes show an empty entry on your Kubernetes cluster, and whether `kubeletDir` explains them.

5. **Run the chart's readiness test.**

   ```sh
   helm test qumulo-csi -n qumulo-csi
   ```

   The readiness test is on unless `tests.ready.enabled` is `false`.
   It checks that the controller Deployment is Available with every replica ready.
   It checks that the node DaemonSet rollout is complete, with at least one node pod ready.
   It checks that the kubelet registered the driver in at least as many nodes as run a node pod.
   All three checks share one 240-second budget, and each waits for its condition within it.
   The test provisions nothing and calls no Qumulo cluster.
   Do not add the log option of `helm test`: Helm deletes a passing test pod at once and the command exits 1.
   You should now see `Phase: Succeeded` for the readiness test.
   If the volume test is set in `tests.storageClass`, it runs here too; see [Install with Helm](in2-install-with-helm.md).

6. **Check the images, if you mirror them.**

   ```sh
   kubectl -n qumulo-csi get pods \
     -o custom-columns='POD:.metadata.name,IMAGE:.status.containerStatuses[?(@.name=="qumulo-csi-driver")].imageID'
   ```

   The driver container of both workloads is named `qumulo-csi-driver`.
   You should now see the image that each pod pulled, by digest.
   verify: that the digests match the images that you mirrored.

## On OpenShift

- A wrong security context constraint is a failure that these checks do not show.
- Check which constraint each pod received with the steps of [Install on OpenShift](in5-install-on-openshift.md).

## Where to go next

- [Create a first test volume](in9-create-a-first-test-volume.md)
- [Install with Helm](in2-install-with-helm.md)
