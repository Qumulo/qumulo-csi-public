---
title: 'Install csi-addons for replication'
description: Install the csi-addons CRDs and controller on the Kubernetes cluster before you enable the driver's csi-addons sidecar, with the versions the driver was measured against and what the driver's repository does not say.
type: howto
areas: [chart, replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 13/35 found; 1 link-only; 21 open
---

# Install csi-addons for replication

This page is for a platform administrator who wants to turn replication on.
It shows how to install [csi-addons](../glossary.md#csi-addons-csi-addons) on the Kubernetes cluster, so that the driver's csi-addons [sidecar](../glossary.md#sidecar-kubernetes) can start.
For the other terms, see the [glossary](../glossary.md).
Do this on each Kubernetes cluster that will run a `VolumeReplication`.

## Why this comes first

- The chart does not install the csi-addons CRDs or the csi-addons controller.
- An administrator installs them once, for all CSI drivers.
- The sidecar cannot start without them.
- A container that will not start takes the whole controller pod with it.
- Replication is therefore off by default, and `sidecars.csiAddons.enabled` is `false` until you set it.
- With `volumeReplicationClasses` set and the Kubernetes cluster serving no `VolumeReplicationClass` at `replication.storage.openshift.io/v1alpha1`, the chart refuses the install and tells you to install the csi-addons CRDs first.
- That check runs only when Helm can look the Kubernetes cluster up; `helm template` and a client dry run skip it.

## Which version

- The repository records a lab deployment with the csi-addons controller v0.15.0.
- It also records a measurement with the csi-addons controller v0.15.1.
- The chart's sidecar image is a Qumulo rebuild of upstream v0.15.1.
- An earlier build of that rebuild, tagged `-qumulo.1`, was re-measured on kind against a lab pair of Qumulo clusters.
- That measurement used controller v0.15.1, and failover, failback, forced failover and the old-primary cases passed.
- The chart's image, tagged `-qumulo.2`, is built from the same source, Containerfile and toolchain as `-qumulo.1`.
- The repository holds no installation manifest for the csi-addons controller.
- The repository states no range of controller versions that work, and no minimum or maximum.
- Choose v0.15.1 or v0.15.0, the two versions the repository records, and stay with one version for the CRDs, the RBAC and the controller.

## Steps

1. **Check whether csi-addons is already installed.**

   ```sh
   kubectl get crd | grep csiaddons
   kubectl get pods -A | grep csi-addons-controller
   kubectl get deploy -A -o wide | grep csi-addons-controller
   kubectl api-resources --api-group=replication.storage.openshift.io
   ```

   You should now see the CRDs, a controller pod, the controller's image in the `IMAGES` column, and `volumereplicationclasses` at `replication.storage.openshift.io/v1alpha1`, or nothing if csi-addons is missing.
   The chart's check looks for `VolumeReplicationClass` at `replication.storage.openshift.io/v1alpha1`, a name the `csiaddons` filter does not match.
   If all four answer and the controller image is v0.15.0 or v0.15.1, go to step 5.

2. **Choose the release.** Set the release name for the commands below.

   ```sh
   export RELEASE="v0.15.1"
   ```

   You should now see the variable set in your shell.

3. **Install the CRDs, the RBAC and the controller from the release files.** The csi-addons project documents three files for a versioned install. [[R7]](https://github.com/csi-addons/kubernetes-csi-addons/blob/f7f0778d4f532ebfdbade80b693b0c8161520e9c/docs/deploy-controller.md "GitHub: Deploy controller")

   ```sh
   kubectl create -f https://github.com/csi-addons/kubernetes-csi-addons/releases/download/${RELEASE}/crds.yaml
   kubectl create -f https://github.com/csi-addons/kubernetes-csi-addons/releases/download/${RELEASE}/rbac.yaml
   kubectl create -f https://github.com/csi-addons/kubernetes-csi-addons/releases/download/${RELEASE}/setup-controller.yaml
   ```

   The csi-addons project calls this the recommended way to deploy the controller, and an install from the `main` branch is not pinned. [[R7]](https://github.com/csi-addons/kubernetes-csi-addons/blob/f7f0778d4f532ebfdbade80b693b0c8161520e9c/docs/deploy-controller.md "GitHub: Deploy controller")
   You should now see `kubectl` print each created resource.
   verify: that the v0.15.1 release files exist at these addresses and install on your Kubernetes cluster.

4. **Check that the controller runs and the CRD the chart needs is served.** Run the four commands from step 1 again.
   You should now see the CRDs, a controller pod, and `volumereplicationclasses` at `replication.storage.openshift.io/v1alpha1`.
   verify: that the controller pod is `Running`, and that the release's CRDs include `VolumeReplication` and `VolumeReplicationClass` at `v1alpha1` in the group `replication.storage.openshift.io`.

5. **Enable the sidecar in the chart values.** Put this in your values file and run `helm upgrade` or `helm install`.

   ```yaml
   sidecars:
     csiAddons:
       enabled: true
   ```

   Before you run it, review `sidecars.csiAddons.revertSnapshotRetention`.
   It sets how long the Qumulo cluster keeps the snapshot it takes of a replication target before each revert.
   Its default is `168h`.
   That snapshot is the only copy of what the revert threw away.
   The value `0s` leaves those snapshots without an expiry.
   With `rbac.createBindings` set to `false`, the chart creates no bindings.
   Turning the sidecar on then needs the RoleBinding `<fullname>-controller-self` in the release namespace.
   It also needs the RoleBinding `<fullname>-controller`, which the sidecar requires itself and which `controller.leaderElection` requires too.
   The chart refuses the upgrade until the platform team has applied them, when `rbac.checkBindings` is true (the default) and Helm can look the bindings up.
   Print them with this command, and have them applied as in [Install where a platform team owns SCCs and bindings](in6-install-where-a-platform-team-owns.md).

   ```sh
   helm template <release> <chart> -n <release namespace> -f values.yaml \
     --set rbac.createBindings=true --show-only templates/rbac-bindings.yaml
   ```

   With `controller.leaderElection` off and no `controller.strategy`, the controller Deployment uses the `Recreate` strategy.
   The old controller pod then stops before the new one starts, so plan the upgrade for a quiet period.
   You should now see a container named `csi-addons` in the controller pod.
   The driver starts with the flag `-enable-replication`, so it serves the replication calls.
   verify: the container list of the controller pod after the upgrade.

6. **Check that the csi-addons controller can reach the sidecar.** The csi-addons controller reaches the sidecar on the port `sidecars.csiAddons.controllerPort`.
   The default of that port is `9070`.
   The sidecar registers a `CSIAddonsNode` for its pod.
   The `CSIAddonsNode` tells the csi-addons controller where to send replication calls.
   The sidecar registers it in the controller pod's namespace, which is the release namespace.

   ```sh
   kubectl get csiaddonsnode -n <release namespace>
   ```

   You should now see a `CSIAddonsNode` for the controller pod, and it stays.
   If the csi-addons controller cannot authenticate to the sidecar, it deletes the `CSIAddonsNode` after three attempts and the sidecar recreates it.
   A `CSIAddonsNode` that appears and disappears is that failure, measured with controller and sidecar v0.15.0.
   With `controller.hostNetwork` on, `sidecars.csiAddons.controllerPort` is a port on the node.
   The chart refuses the install when that port is one the node pods' health ports or the controller's liveness probe already use.
   verify: no network rule blocks the port between the csi-addons controller and the controller pod, or the node with `controller.hostNetwork` on.

7. **Declare the classes.** First create the replication Secret ([Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md)), then continue with [Create one replication class per direction](../site-failure/dr3-create-one-replication-class-per-direction.md).

## What the repository does not say

- Neither the chart nor the repository's own docs say in which namespace the csi-addons controller must run.
- They do not say whether the controller and the sidecar must be the same version.
- verify: the namespace in which the controller runs on your Kubernetes cluster, and that a controller v0.15.1 serves a sidecar built from upstream v0.15.1.

## Where to go next

- [Add the five replication privileges on both Qumulo clusters](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md)
- [Turn replication off](../site-failure/dr20-turn-replication-off.md), which says when csi-addons may be removed
