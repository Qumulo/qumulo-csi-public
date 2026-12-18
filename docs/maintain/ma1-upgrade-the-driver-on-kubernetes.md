---
title: 'Upgrade the driver on Kubernetes'
description: Move a running Helm release of the Qumulo CSI driver to a new chart version or new values, check the upgrade against the live Kubernetes cluster first, and confirm that the driver and its volumes still work.
type: howto
areas: [chart]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 42/59 found; 3 link-only; 14 open
---

# Upgrade the driver on Kubernetes

This page is for a platform administrator who moves a running release of the driver to a new chart version, or changes the values of that release.
It uses `helm upgrade` on the [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes) that already runs the release from [Install with Helm](../install/in2-install-with-helm.md).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`, the workload namespace `acme-apps` and the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`.
The chart version at this ref is `0.1.5`.

## When to use this page

- A new chart version is published and you want it.
- You change a value of the release, such as an image, a resource request or a new class.
- To change a parameter of a class that already has volumes, use [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md) first.
- To move workloads to another class, see [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md).

## What to know first

- Pass your values file on every upgrade.
- An upgrade without the values file renders the chart's defaults, which hold no classes.
- The chart refuses an upgrade that leaves out any one class the release manages, unless `allowClassRemoval` is true.
- To remove a class from the values on purpose, set `allowClassRemoval=true` on that upgrade.
- A class that you remove from the values stays on the Kubernetes cluster, because the chart marks each [StorageClass](../glossary.md#storageclass-kubernetes) with `helm.sh/resource-policy: keep`.
- The chart marks each VolumeSnapshotClass and VolumeReplicationClass the same way.
- The chart compares each rendered StorageClass with the live one before it applies anything.
- It fails the render when `provisioner`, `reclaimPolicy`, `volumeBindingMode` or `parameters` would change.
- It runs the same comparison for a VolumeReplicationClass.
- It refuses a change of the node PriorityClass `value`.
- It refuses a CSIDriver whose `attachRequired` or `volumeLifecycleModes` differ from what the chart renders.
- It refuses a change of `driverName` on a release.
- The failure names the object and the field, and it shows the live value and the new value.
- The comparison reads objects on the live Kubernetes cluster, so `helm template` and a client-side dry run do not run it.
- verify: that a server-side dry run of `helm upgrade` runs these comparisons on your Helm version.
- The chart needs a Kubernetes version of `>=1.35.0-0`.
- An upgrade of the images replaces the [controller](../glossary.md#controller-pod-driver-kubernetes) pods and the [node](../glossary.md#node-pod-driver-kubernetes) pods.
- The controller runs `2` replicas by default.
- With `controller.leaderElection` set to false, the chart sets the controller rollout to `Recreate`.
- The chart sets no update strategy on the node [DaemonSet](../glossary.md#daemonset-kubernetes) unless `node.updateStrategy` is set.
- The node DaemonSet waits `10` seconds after a pod is ready by default, set by `node.minReadySeconds`.
- A node pod counts as ready only after the kubelet registered the plugin.
- verify: that a pod that already mounts a volume keeps its mount while the node pod on its node is replaced.

## Before you start

- Keep the values file you installed with, for example `values.yaml`, and read the release notes of the new chart version.
- Check that the Kubernetes cluster is at the floor of the new chart; see [Check the prerequisites](../install/in1-check-the-prerequisites.md).

## Steps

1. **Record the release as it is.**

   ```sh
   helm -n qumulo-csi list
   helm -n qumulo-csi history qumulo-csi
   ```

   You should now see the release `qumulo-csi` with the status `deployed`, and the revision you can return to.

2. **Compare the new chart's values with yours.** Name the version you move to.

   ```sh
   helm show values oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver --version <new-version>
   ```

   You should now know which keys are new.

3. **Render the upgrade against the live Kubernetes cluster.**

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version <new-version> \
     --namespace qumulo-csi \
     --values values.yaml \
     --dry-run=server
   ```

   You should now see the manifests, with no refusal; a refusal is explained under "If the upgrade fails".

4. **Run the upgrade.** Use the same command without the dry run.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version <new-version> \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   An empty image tag uses the chart's `appVersion`.
   A bare release tag is pulled with the policy `Always`.
   You should now see Helm print `STATUS: deployed`.

5. **Wait for both workloads.**

   ```sh
   kubectl -n qumulo-csi rollout status deploy/qumulo-csi-qumulo-csi-driver-controller
   kubectl -n qumulo-csi rollout status ds/qumulo-csi-qumulo-csi-driver-node
   ```

   You should now see each rollout finish.

6. **Run the chart's tests.**

   ```sh
   helm test qumulo-csi -n qumulo-csi
   ```

   You should now see `Phase: Succeeded` for each test.
   The volume test runs only when `tests.storageClass` names a class; see [Install with Helm](../install/in2-install-with-helm.md).

7. **Check the workloads.**

   ```sh
   kubectl -n acme-apps get pods
   kubectl -n acme-apps get pvc
   ```

   You should now see the pods `Running` and the claims `Bound`.
   verify: that a new claim in `acme-apps` binds after the upgrade, as in [Create a first test volume](../install/in9-create-a-first-test-volume.md).

## How to confirm it worked

- `helm -n qumulo-csi list` shows the release as `deployed`, with the new chart version.
- Both rollouts finished, and `helm test` passed.
- The `qumulo-csi-driver` container of the controller carries the tag of the new `appVersion`, unless you set a tag; the sidecar containers keep their own pinned images.

  ```sh
  kubectl -n qumulo-csi get deploy qumulo-csi-qumulo-csi-driver-controller -o jsonpath='{.spec.template.spec.containers[?(@.name=="qumulo-csi-driver")].image}'
  ```


## If the upgrade fails

- A message that a field `cannot change on an existing object` means the render changes a field of a live object; keep the old value, give the class a new name, or delete the old object once nothing uses it, as in [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).
- A message that the upgrade `renders no` class that the release manages means the values file was left out; run it again with your values file.
- A message that `driverName cannot change` means the release would give every PV a driver name it does not know; install a second release for the new name.
- A message that the Kubernetes cluster does not serve `VolumeSnapshotClass` or `VolumeReplicationClass` means the CRD is missing; install the CRD first, or remove those classes from the values.
- A message that a host port is already held by another DaemonSet means the new values collide with a pod on the nodes; give the release its own port.
- A message that a dedicated-export class has no `allowedClients` means the class would give every volume an open export; see [Restrict which machines can mount](../storage-classes/sc7-restrict-which-machines-can-mount.md).
- A rollout that stalls with pods in `ImagePullBackOff` means the nodes cannot pull the image; see [Install in an air-gapped environment](../install/in4-install-in-an-air-gapped-environment.md) for a mirror.
- verify: that `helm rollback qumulo-csi <revision> -n qumulo-csi` returns a failed upgrade to the last `deployed` revision on your Helm version.
- If a StorageClass change seems to have no effect after the upgrade, see [A StorageClass change seems ignored](../fix/fx17-a-storageclass-change-seems-ignored.md).
- For limits that are known and not fixed, see [Known issues and boundaries](../known-issues.md).

## Where to go next

- [Verify the install](../install/in8-verify-the-install.md)
- [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md)
