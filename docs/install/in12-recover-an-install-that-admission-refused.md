---
title: 'Recover an install that admission refused'
description: Find out which pods OpenShift refused and why, then correct the chart's OpenShift values or the cluster admin's security context constraint and grant, and upgrade again.
type: howto
areas: [chart]
requires: ['in5-install-on-openshift.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 11/29 found; 3 link-only; 15 open
---

# Recover an install that admission refused

This page is for a platform administrator, and the OpenShift cluster admin who owns the security context constraints (SCCs), when a Helm install or upgrade on OpenShift finishes but the pods do not run.
It follows [Install on OpenShift](in5-install-on-openshift.md) and assumes that you used that page's values.
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the project `qumulo-csi`.

## What to know first

- The chart pins each pod to one SCC with the annotation `openshift.io/required-scc`, so that admission does not choose another SCC.
- The [controller pods](../glossary.md#controller-pod-driver-kubernetes) are pinned to `openshift.controllerSCC`, which is `restricted-v2` when it is empty.
- When `controller.hostNetwork` is on and `openshift.controllerSCC` is empty, the controller pods are pinned to `hostnetwork-v2`.
- The [node pods](../glossary.md#node-pod-driver-kubernetes) are pinned to the node SCC, named by `openshift.nodeSCC.name` or derived from the release.
- The derived name is `<namespace>-<fullname>-node`, or `<fullname>-node` when the release is named after its namespace.
- The chart leaves the controller's fixed user ID out when its SCC name starts with `restricted` or `hostnetwork`, so that OpenShift assigns one.
- Setting `openshift.assignControllerUID` to `true` leaves the fixed user ID out for any SCC name on OpenShift.
- Setting `openshift.assignControllerUID` to `false` keeps the fixed user ID `65532` for any SCC name.
- When admission refuses a pod, the DaemonSet or Deployment creates no pod, so its events hold the reason and no pod log exists.
- verify: that `helm install` reports success while admission refuses the pods, on your Helm version.

## Steps

1. **Find which pods were refused.**

   ```sh
   oc -n qumulo-csi get pods -o custom-columns='NAME:.metadata.name,SCC:.metadata.annotations.openshift\.io/scc'
   oc -n qumulo-csi get events --sort-by=.lastTimestamp
   ```

   The chart's install notes print the first command with your names filled in.
   You should now see, for each pod that exists, the SCC that admitted it, and for each pod that does not exist, a `FailedCreate` event on the Deployment or the DaemonSet.
   verify: the wording of the event on your OpenShift version.

2. **Match the symptom.**
   - No node pods at all: go to step 3.
   - Node pods refused with `unable to validate against any security context constraint`: go to step 4.
   - Controller pods refused or stuck in `CreateContainerConfigError`: go to step 5.
   - Render fails with `controller.hostNetwork is true`: go to step 6.

3. **No node pods: check that the chart knows it is on OpenShift.**
   The chart treats the cluster as OpenShift when `openshift.enabled` is `true`, or when it is `auto` (the default) and the cluster serves SecurityContextConstraints.
   With `openshift.enabled` set to `false` on a cluster that serves them, the chart adds no `required-scc` annotation and renders no node SCC.
   Its install notes then warn that the node DaemonSet will create no pods.
   A render with no cluster, such as `helm template` or a GitOps tool, cannot detect OpenShift, so set `openshift.enabled: true` there.
   Set the value back to `auto` or `true` and go to step 7.

4. **Node pods refused: check the node SCC and its grant.**
   Ask whether the node service account may use the node SCC.

   ```sh
   oc -n qumulo-csi auth can-i use securitycontextconstraints/qumulo-csi-qumulo-csi-driver-node \
     --as=system:serviceaccount:qumulo-csi:qumulo-csi-qumulo-csi-driver-node
   ```

   You should now see `yes`.
   When the chart creates the node SCC, it also creates the grant, and on a new project the pods can be refused for a few seconds until both are in effect.
   The DaemonSet retries.
   verify: that the node pods are admitted within a minute or two on your cluster.
   When your cluster admin made the SCC (`openshift.nodeSCC.create` set to `false`), the admin must grant `use` of it to the node service account, and `openshift.nodeSCC.name` must name it exactly.
   The node SCC must allow a privileged container, the host network, host ports and host paths.
   The node service account is named `<fullname>-node`.
   See [Install where a platform team owns SCCs and bindings](in6-install-where-a-platform-team-owns.md).

5. **Controller pods refused: check the user ID.**
   When the SCC you named in `openshift.controllerSCC` does not start with `restricted` or `hostnetwork`, the chart keeps the fixed user ID `65532`.
   An SCC that assigns a user ID from the project's range refuses that fixed ID.
   Set `openshift.assignControllerUID: true` so the chart leaves the fixed ID out.
   The `helm test` pods follow the same setting.
   When your cluster uses its own restricted SCC instead of `restricted-v2`, set `openshift.controllerSCC` to its name.
   verify: that the controller pods are admitted after the change on your cluster.

6. **Host networking with a restricted SCC.**
   With `controller.hostNetwork` on, the chart refuses to render when `openshift.controllerSCC` starts with `restricted`, because that SCC refuses host networking.
   Leave `openshift.controllerSCC` empty to use `hostnetwork-v2`, or name an SCC that allows host networking.

7. **Upgrade with the corrected values.**

   ```sh
   helm upgrade qumulo-csi <chart> -n qumulo-csi -f values.yaml
   ```

   You should now see the controller pods and a node pod on each node running, each under the SCC from step 1.
   verify: that an upgrade corrects the objects of a revision that failed part way, on your Helm version.

8. **If the pods still carry the old settings, replace the objects.**
   Delete the controller Deployment, or the node DaemonSet, that still carries the failed revision's settings, and run the upgrade again.
   Deleting the controller Deployment stops provisioning, resize and snapshot calls until the new pods are ready.
   verify: that mounted volumes and running workloads are not affected while the Deployment is gone.

## Where to go next

- [Install on OpenShift](in5-install-on-openshift.md)
- [Install where a platform team owns SCCs and bindings](in6-install-where-a-platform-team-owns.md)
- [Verify the install](in8-verify-the-install.md)
