---
title: 'Install from rendered manifests (GitOps)'
description: Render the driver's Helm chart into plain manifests, apply them without Helm against the cluster, and know which install-time checks a render cannot run.
type: howto
areas: [chart]
requires: ['in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 17/27 found; 3 link-only; 7 open
---

# Install from rendered manifests (GitOps)

This page is for a platform administrator whose pipeline stores or reviews rendered YAML, or cannot hold credentials for the [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes).
It renders the chart on a machine without cluster access, and applies the result with `kubectl`.
Do [Install with Helm](in2-install-with-helm.md) first for the values file and the Secret; this page covers only what a render changes.
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`.

## What a render cannot check

- Several chart checks read the live Kubernetes cluster, and they run only against a live API server.
- `helm template` and a client dry run skip them, and render as if they passed.
- A refused change of an immutable field, such as the `provisioner`, `reclaimPolicy`, `volumeBindingMode` or `parameters` of a StorageClass, is therefore not found by a render.
- A change of `driverName` on an installed release is not found by a render either.
- A host port that another DaemonSet already holds on the nodes is not found by a render.
- With `rbac.createBindings` set to `false`, the check that each binding exists is skipped by a render.
- A class that names a CRD the cluster does not serve is accepted by a render.
- A server-side dry run of `helm upgrade` runs the checks.
- verify: that a server-side dry run of `helm upgrade` against your Kubernetes cluster runs them.
- A `ServiceMonitor` or a `PrometheusRule` renders only when the `monitoring.coreos.com/v1` CRD is present, or when `metrics.forceEnable` is `true`.
- `helm template` has no cluster to ask, so it leaves those two objects out unless `metrics.forceEnable` is `true`.

## Steps

1. **Set the values that a render cannot detect.** Start from the values file of [Install with Helm](in2-install-with-helm.md).
   The Secret named by `secretName` is not in the output, because the chart renders no Secret; create it as in [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
   Add `metrics.forceEnable: true` only when you enable a `ServiceMonitor` or a `PrometheusRule` and the target cluster has the Prometheus Operator CRDs.
   On OpenShift, add `openshift.enabled: true`; see [Install on OpenShift](in5-install-on-openshift.md).
   You should now have a values file that you keep in your repository.

2. **Render the chart.** Name the chart version, the namespace and the Kubernetes version of the target cluster.

   ```sh
   helm template qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --kube-version 1.35.0 \
     --namespace qumulo-csi \
     --values values.yaml \
     --skip-tests \
     > qumulo-csi.yaml
   ```

   The chart's `kubeVersion` is `>=1.35.0-0`, so a render for a lower Kubernetes version is refused.
   The chart's own notes say that Helm v3.19 defaults to 1.34, below that floor, so a bare render on that Helm fails.
   The release name and the namespace in the command decide the object names and the default namespace of each class's Secret.
   Render the published chart, not the chart folder of a source checkout, so that the manifests come from a release.
   You should now have a file `qumulo-csi.yaml`.
   verify: that the render finishes on the Helm version your pipeline pins.

3. **Review and commit the output.** The rendered set holds the controller Deployment, the node DaemonSet, the CSIDriver, the RBAC objects, a PriorityClass, and one StorageClass for each class in the values.
   Each StorageClass, VolumeSnapshotClass and VolumeReplicationClass carries the annotation `helm.sh/resource-policy: keep`.
   You should now see the manifests in the change that your process reviews.

4. **Create the namespace and the Secret.** The render does not create them.

   ```sh
   kubectl create namespace qumulo-csi
   ```

   You should now see `namespace/qumulo-csi created`, and then the Secret in it.

5. **Apply the manifests.**

   ```sh
   kubectl -n qumulo-csi apply -f qumulo-csi.yaml
   ```

   The PriorityClass is cluster-scoped, and installing or upgrading the chart with Helm needs `get`, `create` and `update` on `priorityclasses`.
   Without those rights, set `node.priorityClass.create` to `false` in the values and render again.
   You should now see each object created.
   verify: which rights `kubectl apply` needs on `priorityclasses`, and that your pipeline's identity holds them.

6. **Check both workloads.**

   ```sh
   kubectl -n qumulo-csi rollout status deploy/qumulo-csi-qumulo-csi-driver-controller
   kubectl -n qumulo-csi rollout status ds/qumulo-csi-qumulo-csi-driver-node
   ```

   A ready controller does not show that the Qumulo cluster is reachable or that the token works.
   You should now see each rollout finish.
   verify: the pod list, and a claim on a class that binds and mounts; see [Install with Helm](in2-install-with-helm.md).

7. **Render again on every upgrade, and compare.** Use the same values file and the same command, write the result to a new file, and compare the two.

   ```sh
   diff -u qumulo-csi.yaml qumulo-csi.new.yaml
   ```

   A StorageClass that you stop rendering stays on the cluster, because of the annotation in step 3 and because `kubectl apply` does not delete what a manifest no longer holds.
   Delete such a class with `kubectl` once nothing uses it.
   A change to the `parameters` of an existing StorageClass is refused by the API server, and a render cannot warn you; give the class a new name instead.
   You should now see only the changes that you intended.

## Where to go next

- [Install with Helm](in2-install-with-helm.md)
- [Install on OpenShift](in5-install-on-openshift.md)
- [Chart values](../reference/chart-values.md)
