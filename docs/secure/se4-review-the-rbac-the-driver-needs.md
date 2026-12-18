---
title: 'Review the RBAC the driver needs'
description: List the Roles, ClusterRoles, bindings and ServiceAccounts the chart renders, their verbs and resources, which part of the driver each serves, and how rbac.extraSecrets and rbac.clusterWideSecrets widen what the controller may read.
type: howto
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 60/71 found; 2 link-only; 9 open
---

# Review the RBAC the driver needs

This page is for a security reviewer, and for the OpenShift platform team that applies bindings, who must approve what the chart grants.
It lists each object the chart renders, what it allows, and what turns it on.
For the Secret that holds the token, see [Check how the API token is stored and scoped](se1-check-how-the-api-token-is.md).
For a platform team that owns the bindings, see [Install where a platform team owns the bindings](../install/in6-install-where-a-platform-team-owns.md).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`, so the chart names every object `qumulo-csi-qumulo-csi-driver-` followed by a suffix.
Where the table says "the chart says", the reason is a comment in the chart and not something the code proves.

## The identities

- The chart renders a ServiceAccount for the [controller pod](../glossary.md#controller-pod-driver-kubernetes), named with the suffix `-controller`.
- It renders a ServiceAccount for the [node pod](../glossary.md#node-pod-driver-kubernetes), named with the suffix `-node`.
- The chart says that the node ServiceAccount has an identity for auditing and no permissions at all.
- The Roles and ClusterRoles are always rendered, and the bindings are rendered unless `rbac.createBindings` is `false`.

## The controller ClusterRole

The ClusterRole has the suffix `-controller`.
Each row is one rule.

| Resource | Verbs | Rendered when | What the chart says |
|---|---|---|---|
| `persistentvolumes` | `get`, `list`, `watch`, `create`, `delete`, `patch` | always. | Nothing. |
| `persistentvolumeclaims` | `get`, `list`, `watch`, `update` | always. | Nothing. |
| `persistentvolumeclaims/status` | `patch` | always. | Nothing. |
| `storageclasses` | `get`, `list`, `watch` | always. | Nothing. |
| `volumeattributesclasses` | `get`, `list`, `watch` | always. | The provisioner reads the class a claim names. |
| `events` | `list`, `watch`, `create`, `update`, `patch` | always. | The event recorder of client-go uses it. |
| `nodes` | `get`, `list`, `watch` | always. | Nothing. |
| `csinodes` | `get`, `list`, `watch` | always. | Nothing. |
| `secrets` | `get` | only with `rbac.clusterWideSecrets`. | The provisioner and the resizer read the Secret a class names. |
| `csistoragecapacities` | `get`, `list`, `watch`, `create`, `update`, `patch`, `delete` | only with `sidecars.capacity.enabled`, which is `false` by default. | The provisioner keeps one object per StorageClass. |
| `tokenreviews` | `create` | only with `sidecars.csiAddons.enabled`, which is `false` by default. | Only for the csi-addons sidecar. |
| `subjectaccessreviews` | `create` | only with `sidecars.csiAddons.enabled`. | Only for the csi-addons sidecar. |
| `volumesnapshots` | `get`, `list`, `watch`, `update` | only with `sidecars.snapshotter.enabled`, which is `false` by default. | A restore needs it on the provisioner. |
| `volumesnapshotclasses` | `get`, `list`, `watch` | only with `sidecars.snapshotter.enabled`. | Only for the snapshotter. |
| `volumesnapshotcontents` | `get`, `list`, `watch`, `update`, `patch` | only with `sidecars.snapshotter.enabled`. | Only for the snapshotter. |
| `volumesnapshotcontents/status` | `update`, `patch` | only with `sidecars.snapshotter.enabled`. | Only for the snapshotter. |

- The chart says that the controller has no `volumeattachments` rule, because the driver has no attacher.
- The chart says that the controller has no cluster-wide access to pods.

## The Roles in the release namespace

- The Role with the suffix `-controller-self` is rendered with `sidecars.capacity.enabled` or `sidecars.csiAddons.enabled`.
- It allows `get` on `pods`.
- The chart says that the provisioner and the csi-addons sidecar read their own pod and walk up to its owner.
- It allows `get` on `replicasets`, and on `deployments` with `sidecars.csiAddons.enabled`.
- With `sidecars.csiAddons.enabled` it also allows `get`, `list`, `watch`, `create`, `update`, `patch` and `delete` on `csiaddonsnodes`.
- The Role with the suffix `-controller` allows `get`, `watch`, `list`, `delete`, `update` and `create` on `leases`.
- It is rendered with `controller.leaderElection` or `sidecars.csiAddons.enabled`, and `controller.leaderElection` is `true` by default.
- The Role with the suffix `-controller-secrets` allows `get` on `secrets`, limited by `resourceNames`.
- The chart renders one such Role in each namespace that holds a Secret of the release, and none with `rbac.clusterWideSecrets`.
- With `tests.ready.enabled`, which is `true` by default, the chart renders a ServiceAccount, a Role and a ClusterRole for the readiness test.
- The Role allows `get` on the controller Deployment and on the node DaemonSet, each by name.
- The ClusterRole allows `list` on `csinodes`.

## OpenShift

- With the node SCC rendered, the chart adds a ClusterRole that allows `use` on that SCC by name.
- With `controller.hostNetwork`, the controller ServiceAccount gets its own binding for its SCC, apart from the node's.
- The node binding is a RoleBinding, so the node ServiceAccount may use the SCC for pods in the release namespace only.

## The bindings

- A ClusterRoleBinding binds the controller ClusterRole to the controller ServiceAccount.
- A RoleBinding binds the `-controller-self` Role, with `sidecars.capacity.enabled` or `sidecars.csiAddons.enabled`.
- A RoleBinding binds the `-controller` Role, with `controller.leaderElection` or `sidecars.csiAddons.enabled`.
- A RoleBinding in each Secret namespace binds the `-controller-secrets` Role.
- With `rbac.createBindings` set to `false`, the chart renders none of them.
- With `rbac.createBindings` set to `false`, the install is refused while a binding is missing or wrong, unless `rbac.checkBindings` is `false`, which is `true` by default.
- The chart says that switching an installed release to `rbac.createBindings` `false` makes Helm delete the bindings it made.

## Which Secrets the controller may read

- The value `rbac.clusterWideSecrets` is `false` by default.
- By default the controller may read the Secrets that the release names, through one Role for each namespace.
- The Roles name the Secrets of `storageClasses`, `volumeSnapshotClasses`, `volumeReplicationClasses` and `rbac.extraSecrets`.
- A Secret with no `secretNamespace` is in the release namespace.
- The value `rbac.extraSecrets` is an empty list by default, and an entry looks like `{secretName: legacy-token, secretNamespace: storage}`.
- The chart says that `rbac.extraSecrets` is for Secrets the classes do not name, such as the deletion Secret of a static PV.
- verify: that a deletion Secret that a PV or an imported snapshot names is read with the permissions of the controller ServiceAccount.
- With `rbac.clusterWideSecrets` set to `true`, the ClusterRole allows `get` on all Secrets, and the per-namespace Roles are not rendered.
- The chart says that a compromise of any of the six containers could then read any Secret it could name.
- The namespace of each Secret must exist when the chart is installed, because the Role lives in it.
- A Secret the controller may not read gives the message `is not readable by this controller: add it to rbac.extraSecrets`, and then `or set rbac.clusterWideSecrets=true`.

## Steps

1. **Render the Roles and ClusterRoles for your values.**

   ```sh
   helm template qumulo-csi <chart> -n qumulo-csi -f values.yaml --show-only templates/rbac.yaml
   ```

   You should now see only the rules of the tables above that your values turn on.

2. **Read the live objects.**

   ```sh
   kubectl get clusterrole qumulo-csi-qumulo-csi-driver-controller -o yaml
   kubectl -n qumulo-csi get role,rolebinding
   ```

   You should now see the same rules as in step 1, and a Role and a RoleBinding for each suffix that your values turn on.

3. **Check what the controller may read, name by name.**

   ```sh
   kubectl auth can-i get secret/qumulo-api-token -n qumulo-csi --as system:serviceaccount:qumulo-csi:qumulo-csi-qumulo-csi-driver-controller
   kubectl auth can-i get secret/unrelated -n qumulo-csi --as system:serviceaccount:qumulo-csi:qumulo-csi-qumulo-csi-driver-controller
   ```

   You should now see `yes` for the Secret of a class and `no` for another Secret.
   verify: the two answers on your Kubernetes cluster, with `rbac.clusterWideSecrets` set to `false`.

4. **Check that the node ServiceAccount has no permission, except `use` on the node SCC on OpenShift.**

   ```sh
   kubectl auth can-i --list -n qumulo-csi --as system:serviceaccount:qumulo-csi:qumulo-csi-qumulo-csi-driver-node
   ```

   You should now see only the default permissions of every ServiceAccount, and on OpenShift also `use` on the node SCC.
   verify: the list on your Kubernetes cluster, including what an OpenShift cluster adds to each ServiceAccount.

5. **Get the bindings a platform team applies.** The chart gives this command in its values file.

   ```sh
   helm template qumulo-csi <chart> -n qumulo-csi -f values.yaml --set rbac.createBindings=true --show-only templates/rbac-bindings.yaml
   ```

   You should now see every RoleBinding and ClusterRoleBinding that the release needs.

## How to confirm it worked

- Each rule on the Kubernetes cluster appears in the tables above, and each rule that your values turn off is absent.
- Unless `rbac.clusterWideSecrets` is `true`, the controller may read the Secrets that the release names and no other.

## Where to go next

- [Check how the API token is stored and scoped](se1-check-how-the-api-token-is.md)
- [Install where a platform team owns the bindings](../install/in6-install-where-a-platform-team-owns.md)
