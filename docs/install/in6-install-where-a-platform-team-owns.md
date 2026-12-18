---
title: 'Install where a platform team owns SCCs and bindings'
description: Install the driver on OpenShift when a platform team must create the node SCC and every RoleBinding and ClusterRoleBinding, by rendering the bindings, having the team apply them, and installing with the chart's binding check on.
type: howto
areas: [chart]
requires: ['in2-install-with-helm.md', 'in5-install-on-openshift.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 26/39 found; 3 link-only; 10 open
---

# Install where a platform team owns SCCs and bindings

This page is for a platform administrator and an OpenShift cluster admin who share an install.
The administrator runs Helm, and the cluster admin creates the security context constraints (SCCs) and the bindings.
It follows [Install with Helm](in2-install-with-helm.md) and [Install on OpenShift](in5-install-on-openshift.md), and shows only what changes when the chart may not create those objects.
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`.

## What to know first

- `rbac.createBindings` is `true` by default, and then the chart renders its RoleBindings and ClusterRoleBindings itself.
- With `rbac.createBindings` set to `false`, the chart renders no RoleBinding and no ClusterRoleBinding.
- The chart still renders its ServiceAccounts, Roles and ClusterRoles when `rbac.createBindings` is `false`.
- A policy rule that lets only a platform team change bindings is the case that `rbac.createBindings` serves.
- With `openshift.nodeSCC.create` set to `false`, the chart renders no node SCC and no ClusterRole that grants it.
- The [node pods](../glossary.md#node-pod-driver-kubernetes) are then pinned to the SCC named by `openshift.nodeSCC.name`.
- When `openshift.nodeSCC.name` is empty, the node SCC is named `<namespace>-<fullname>-node`, or `<fullname>-node` when the release is named after its namespace.
- For the release `qumulo-csi` in the namespace `qumulo-csi`, that name is `qumulo-csi-qumulo-csi-driver-node`.
- The two options are independent: you can let the chart create the node SCC and still apply the bindings by hand.

## What the platform team must apply

- A ClusterRoleBinding named `<fullname>-controller` binds the service account of the [controller pod](../glossary.md#controller-pod-driver-kubernetes) to the ClusterRole of the same name.
- A RoleBinding named `<fullname>-controller-self` is needed when `sidecars.capacity.enabled` or `sidecars.csiAddons.enabled` is `true`.
- A RoleBinding named `<fullname>-controller` is needed when `controller.leaderElection` or `sidecars.csiAddons.enabled` is `true`.
- A RoleBinding named `<fullname>-controller-secrets` is needed in the namespace of each Secret that a class or `rbac.extraSecrets` names, unless `rbac.clusterWideSecrets` is `true`.
- A RoleBinding named `<fullname>-controller-scc` is needed on OpenShift with `controller.hostNetwork` on; it grants the controller the SCC role named by `openshift.controllerSCCRole`.
- A RoleBinding named `<node SCC name>-use` grants the node service account `use` of the node SCC, when the chart creates the node SCC.
- A RoleBinding named `<fullname>-test` and a ClusterRoleBinding named `<namespace>-<fullname>-test` are needed while `tests.ready.enabled` is `true`.
- The rendered YAML is the list to follow, because it already applies your values to every condition above.

## Steps

1. **Write the values file.** Start from the file in [Install with Helm](in2-install-with-helm.md), and add the two options.

   ```yaml
   # values.yaml (add to the StorageClass entries)
   rbac:
     createBindings: false
   openshift:
     enabled: true
   ```

   Set `openshift.nodeSCC.create: false` too when your cluster admin makes the node SCC, and then name it in `openshift.nodeSCC.name`.
   You should now have a values file that asks the chart to render no binding.

2. **Render the bindings.** Run the command with the values file and the chart version of the install.

   ```sh
   helm template qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml \
     --set rbac.createBindings=true \
     --show-only templates/rbac-bindings.yaml > bindings.yaml
   ```

   The install notes print this command when `rbac.createBindings` is `false`.
   You should now have a file `bindings.yaml` with every binding the release needs.

3. **Render the node SCC.** Do this to review the SCC that the chart makes, or as a model for your own when `openshift.nodeSCC.create` is `false`.

   ```sh
   helm template qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml \
     --set openshift.nodeSCC.create=true \
     --show-only templates/openshift-scc.yaml > node-scc.yaml
   ```

   The file holds the SCC and the ClusterRole that grants `use` of it.
   With `openshift.nodeSCC.create` set to `false`, the bindings file has no grant for the node SCC, so your cluster admin also grants `use` of the SCC to the node service account.
   You should now have a file `node-scc.yaml`.

4. **Hand the files to the cluster admin.** The cluster admin reads the SCC and applies the files.
   The node SCC allows a privileged container, the host network, host ports and host paths, and it forbids host PID, host IPC and added capabilities.
   The cluster admin applies `bindings.yaml` after the namespace exists.

   ```sh
   oc create namespace qumulo-csi
   oc apply -f bindings.yaml
   ```

   You should now see each binding created.
   verify: that the bindings apply cleanly before the first install on your cluster.

5. **Install the chart.** Run the `helm install` command of [Install with Helm](in2-install-with-helm.md), with the values file of step 1.
   With `rbac.checkBindings` left `true`, the install reads each binding before it changes anything.
   The install stops, and names each binding, when a binding is missing or points at another role.
   It also stops when a binding does not name the right service account.
   You should now see Helm print `STATUS: deployed`.

6. **Check the grants.**

   ```sh
   oc -n qumulo-csi auth can-i use securitycontextconstraints/qumulo-csi-qumulo-csi-driver-node --as=system:serviceaccount:qumulo-csi:qumulo-csi-qumulo-csi-driver-node
   oc -n qumulo-csi get pods -o custom-columns='NAME:.metadata.name,SCC:.metadata.annotations.openshift\.io/scc'
   ```

   The install notes print both commands with the names filled in.
   You should now see `yes`, and the node SCC for each node pod.
   verify: the output on your cluster.

## Changes that need care

- A binding that the same release made with `rbac.createBindings` set to `true` fails the check after you switch to `false`.
- Helm deletes what a new revision no longer renders, so the controller would lose its permissions during that upgrade.
- To switch an installed release, have the cluster admin annotate each binding with `helm.sh/resource-policy=keep` first.
- The failure message prints the `kubectl annotate` command for each such binding.
- `rbac.checkBindings: false` skips the whole check, for an install identity that may not read bindings.
- Without that check, a missing binding is not found at install time.
- A policy engine is a separate admission check from the SCC.
  verify: that your policy engine admits the node pod's privileged settings.

## Where to go next

- [Install on OpenShift](in5-install-on-openshift.md)
- [Install behind a proxy, or with a private CA](in7-install-behind-a-proxy-or-with.md)
- [Chart values](../reference/chart-values.md)
