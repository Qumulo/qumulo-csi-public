---
title: 'Upgrade the driver on OpenShift'
description: Upgrade a running Helm release of the Qumulo CSI driver on OpenShift, and check what OpenShift adds to the upgrade, which is the security context constraints, the proxy and trusted CA settings and the image registry.
type: howto
areas: [chart]
requires: ['ma1-upgrade-the-driver-on-kubernetes.md', '../install/in5-install-on-openshift.md']
---

# Upgrade the driver on OpenShift

This page is for a platform administrator who upgrades the driver on an OpenShift [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes).
It covers only what OpenShift changes from [Upgrade the driver on Kubernetes](ma1-upgrade-the-driver-on-kubernetes.md); the guards, the rollout and the rollback notes there apply here too.
For the first install, see [Install on OpenShift](../install/in5-install-on-openshift.md).
For the metrics side, see [Monitor on OpenShift](../monitor/mo9-monitor-on-openshift.md).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the project `qumulo-csi` and the workload namespace `acme-apps`.

## When to use this page

- You upgrade a release that runs on OpenShift to a new chart version.
- You change an `openshift.*` value, a `controller.proxy.*` value or an image of that release.

## What to know first

- The chart decides again on every render whether it renders for OpenShift.
- `openshift.enabled` is `auto` by default, and then the chart looks for the `security.openshift.io/v1` SecurityContextConstraints resource on the live Kubernetes cluster.
- A render that sees no Kubernetes cluster, such as `helm template` for GitOps, needs `openshift.enabled: true`.
- Without it, the render leaves the node security context constraint (SCC) out.
- An upgrade that reuses the values of a release made before the chart had OpenShift support does not fail on the missing `openshift` key.
- The chart creates the node SCC and its grant unless `openshift.nodeSCC.create` is `false`.
- With `openshift.nodeSCC.create` set to `false`, the chart renders no SCC and no grant, and pins the node pods to the SCC named by `openshift.nodeSCC.name`; when that value is empty, the name is derived from the release and the namespace.
- The SCC and the grant that the chart made carry no `helm.sh/resource-policy: keep`, so an upgrade that sets `openshift.nodeSCC.create` to `false` deletes them.
- Before that upgrade, either set `openshift.nodeSCC.name` to a name other than the chart's SCC, and have the cluster admin create an SCC with that name and grant its use to the node service account; or annotate the chart's node SCC and its ClusterRole and RoleBinding with `helm.sh/resource-policy=keep`.
- With an empty `openshift.nodeSCC.name`, the derived name is the one the chart's own SCC has, so an SCC made under that name is the one the upgrade deletes.
- With `rbac.createBindings` set to `false`, the chart renders no grant of the node SCC, even when `openshift.nodeSCC.create` is `true`.
- For a release named after its namespace, the derived node SCC name changed: an earlier chart named it `qumulo-csi-qumulo-csi-qumulo-csi-driver-node`, and this chart names it `qumulo-csi-qumulo-csi-driver-node`. The upgrade moves the node pods onto the new name, and an `openshift.nodeSCC.name` you set is used as it is.
- So if the cluster admin made the node SCC, or the platform team made its grant, under the old name, set `openshift.nodeSCC.name` to the old name before the upgrade, or have them make the SCC and its grant under the new name first; compare the SCC recorded in step 1 with the new name.
- The controller pods and the node pods carry the annotation `openshift.io/required-scc`, so the chart names the SCC that admits each of them.
- The controller pods use `restricted-v2` when `openshift.controllerSCC` is empty and `controller.hostNetwork` is off.
- With `controller.hostNetwork` on and `openshift.controllerSCC` empty, the controller pods use `hostnetwork-v2`.
- An upgrade that turns on `controller.hostNetwork` replaces one controller replica at a time, with a rolling update of `maxSurge: 0`, unless you set `controller.strategy`.
- On OpenShift, the chart refuses an `openshift.controllerSCC` that starts with `restricted` together with `controller.hostNetwork`.
- When an upgrade switches `rbac.createBindings` from true to false, the chart refuses each binding that this release made, unless it carries `helm.sh/resource-policy: keep`.
- With `rbac.createBindings` false and `rbac.checkBindings` true, the chart stops before it applies anything and names each binding that is missing or wrong.
- With `openshift.trustedCABundle` on, the chart renders the trusted CA ConfigMap with no data, so that Helm never overwrites what OpenShift injects.
- The controller pod waits in `ContainerCreating` until that ConfigMap is filled.
- The controller pods do not inherit the proxy settings of the OpenShift cluster; you copy them into `controller.proxy.httpsProxy`, `controller.proxy.httpProxy` and `controller.proxy.noProxy`.
- An upgrade without your values file resets those proxy values to empty, because the chart's defaults leave them empty.
- An empty image tag uses the chart's `appVersion`, and a bare release tag is pulled with the policy `Always`.
- The sidecar images are pinned by tag and by digest.

## Before you start

- Keep the values file you installed with, and read the release notes of the new chart version.
- Check that the OpenShift version ships Kubernetes 1.35 or later, because the chart's `kubeVersion` is `>=1.35.0-0`.
- If the proxy of the OpenShift cluster changed since the install, read it again.

  ```sh
  oc get proxy cluster -o jsonpath='{.status}'
  ```

  You should now know the proxy values to copy into `controller.proxy`.

## Steps

1. **Record the release and the SCC of each pod.**

   ```sh
   helm -n qumulo-csi history qumulo-csi
   oc -n qumulo-csi get pods -o custom-columns='NAME:.metadata.name,SCC:.metadata.annotations.openshift\.io/scc'
   ```

   You should now see the revision to return to, and the SCC of each pod before the upgrade.

2. **Render the upgrade against the live OpenShift cluster.**
   For a render that sees no cluster, put `openshift.enabled: true` in the values file.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version <new-version> \
     --namespace qumulo-csi \
     --values values.yaml \
     --dry-run=server
   ```

   You should now see the manifests with no refusal.

3. **Run the upgrade.**

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version <new-version> \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.

4. **Wait for both workloads.**

   ```sh
   oc -n qumulo-csi rollout status deploy/qumulo-csi-qumulo-csi-driver-controller
   oc -n qumulo-csi rollout status ds/qumulo-csi-qumulo-csi-driver-node
   ```

   You should now see each rollout finish.

5. **Check which SCC each pod got.**

   ```sh
   oc -n qumulo-csi get pods -o custom-columns='NAME:.metadata.name,SCC:.metadata.annotations.openshift\.io/scc'
   oc -n qumulo-csi auth can-i use securitycontextconstraints/qumulo-csi-qumulo-csi-driver-node --as=system:serviceaccount:qumulo-csi:qumulo-csi-qumulo-csi-driver-node
   ```

   You should now see `restricted-v2` for the controller pods and the node SCC for the node pods, and `yes` from the second command.

6. **Run the chart's tests.**

   ```sh
   helm test qumulo-csi -n qumulo-csi
   ```

   You should now see `Phase: Succeeded` for each test.
   The test pods are pinned to the SCC named by `openshift.testSCC`.

7. **Check the workloads.**

   ```sh
   oc -n acme-apps get pods
   oc -n acme-apps get pvc
   ```

   You should now see the pods `Running` and the claims `Bound`.

## How to confirm it worked

- `helm -n qumulo-csi list` shows the release as `deployed`, with the new chart version.
- Both rollouts finished, and `helm test` passed.
- The controller pods and the node pods name the SCC that you expect.

## Downgrades

- Downgrading OpenShift is not supported, by Red Hat or by this driver; for an OpenShift update that fails, Red Hat's guidance is to contact Red Hat support.
- To go back to an earlier driver release, roll the Helm release back:

  ```sh
  helm history qumulo-csi -n qumulo-csi
  helm rollback qumulo-csi <revision> -n qumulo-csi
  ```

- A rollback changes only the driver's pods and objects. Volumes, their data and running workloads are not affected, and pods keep their mounts.
- A rollback cannot repair an upgrade that failed part-way; see [Recover an upgrade that failed part-way](ma3-recover-an-upgrade-that-failed-part-way.md).

## If the upgrade fails

- A node DaemonSet that creates no pods, while the OpenShift cluster serves SCCs and `openshift.enabled` is `false`, is warned about in the install notes of the chart.
  Set `openshift.enabled` to `auto` or `true`, and upgrade again.
- A message that `controller.hostNetwork` is true but `openshift.controllerSCC` refuses host networking means the controller pods would never be admitted.
  Set `openshift.controllerSCC` to `hostnetwork-v2`, leave it empty, or name an SCC of your own.
  With `controller.hostNetwork` on, the chart grants the controller service account the ClusterRole `system:openshift:scc:<controllerSCC>` unless `openshift.controllerSCCRole` names another; OpenShift ships that ClusterRole only for its own SCCs, so for an SCC of your own, set `openshift.controllerSCCRole` to a ClusterRole that grants its use.
  With `controller.hostNetwork` off, the chart renders no grant for the controller SCC, so an SCC of your own is granted to the controller service account outside the chart.
- A message that `rbac.createBindings` is false and some bindings are not right names each binding; the platform team applies or fixes them first.
- A controller pod that stays in `ContainerCreating` after a trusted CA bundle was turned on is waiting for the ConfigMap to be filled.
- An upgrade that stopped part-way needs the repair in [Recover an upgrade that failed part-way](ma3-recover-an-upgrade-that-failed-part-way.md).
- For limits that are known and not fixed, see [Known issues and boundaries](../known-issues.md).

## Where to go next

- [Monitor on OpenShift](../monitor/mo9-monitor-on-openshift.md)
- [Recover an upgrade that failed part-way](ma3-recover-an-upgrade-that-failed-part-way.md)
