---
title: 'Audit what the chart''s SCC allows'
description: Read the OpenShift SecurityContextConstraints the chart renders for the node pods, field by field, see why the node needs each privilege, and compare it with the SCC the controller pods are pinned to.
type: howto
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 19/23 found; 4 open
---

# Audit what the chart's SCC allows

This page is for a security reviewer and for the OpenShift platform team that approves what the driver may do.
It lists each privilege in the SecurityContextConstraints (SCC) the chart renders for the [node pod](../glossary.md#node-pod-driver-kubernetes), and says what the [controller pod](../glossary.md#controller-pod-driver-kubernetes) uses instead.
The reasons marked "the chart says" are comments in the chart, not something the code enforces.
For the install itself, see [Install on OpenShift](../install/in5-install-on-openshift.md).
For the Roles and bindings, see [Review the RBAC the driver needs](se4-review-the-rbac-the-driver-needs.md).
For a pod that admission refused, see [Recover an install that admission refused](../install/in12-recover-an-install-that-admission-refused.md).
The commands use the namespace `acme-apps`.

## 1. Render the SCC

The chart renders the node SCC only on OpenShift, and only when `openshift.nodeSCC.create` is `true`.
`openshift.enabled` defaults to `auto`, which is on when the Kubernetes cluster serves `security.openshift.io/v1` SecurityContextConstraints.
The chart says that `helm template` and other offline renders see no Kubernetes cluster, so `openshift.enabled` must be `true` there.

```bash
helm template qumulo-csi ./qumulo-csi-driver-0.1.5.tgz -n acme-apps \
  --set openshift.enabled=true --show-only templates/openshift-scc.yaml
```

The SCC name is `<namespace>-<fullname>-node`, unless `openshift.nodeSCC.name` is set.
SCCs are cluster-scoped, so the chart keeps the namespace in the name.

## 2. Read the privileges the node SCC allows

The chart says the SCC allows what the node pod needs and nothing more.

| SCC field | Value | Why, as the chart says |
|---|---|---|
| `allowPrivilegedContainer` | `true`. | The node mounts NFS in the host's namespace. |
| `allowPrivilegeEscalation` | `true`. | The chart gives no reason. |
| `allowHostNetwork` | `true`. | The kubelet reaches the plugin over a host-path socket, and the pod runs on the host network. |
| `allowHostPorts` | `true`. | On the host network the container ports become host ports. |
| `allowHostDirVolumePlugin` | `true`. | The pod mounts host paths. |
| `allowHostPID` | `false`. | The chart says the node needs no host PID. |
| `allowHostIPC` | `false`. | The chart says the node needs no host IPC. |
| `allowedCapabilities` | empty. | The chart says the node adds no capabilities. |
| `readOnlyRootFilesystem` | `false`. | The chart says that mount(8) and mount.nfs write state. |
| `runAsUser` | `RunAsAny`. | The chart says the driver and both sidecars run as root. |
| `seLinuxContext` | `RunAsAny`. | The chart gives no reason. |
| `seccompProfiles` | `runtime/default`. | The chart says the SCC allows the default seccomp profile. |
| `volumes` | `emptyDir` and `hostPath`. | The chart says the SCC allows only the volume types the pod uses. |
| `users` and `groups` | empty. | The chart says access is granted through RBAC, not by listing users or groups. |

verify: run `oc get scc <name> -o yaml` on the OpenShift cluster and confirm the live SCC matches the rendered one.

## 3. Compare it with what the node pod asks for

The node pod sets `hostNetwork: true`.
The driver container runs with `privileged: true`.
The chart says the driver container is the one container that needs privilege.
The `node-driver-registrar` container is not privileged and keeps uid 0.
The chart says it keeps uid 0 because it writes a socket in a root-owned host path, and a non-root process fails to register with the kubelet.
The `liveness-probe` sidecar is not privileged and also keeps uid 0.
The chart says it keeps uid 0 because it connects to a socket that the root-owned driver container creates.
The `registrarSecurityContext` and `livenessProbeSecurityContext` values drop every capability.
The pod mounts the plugin directory, the kubelet registration directory and the kubelet directory from the host.
The kubelet directory is mounted with `mountPropagation: Bidirectional`.
The chart says this lets a mount made in the container propagate back to the host.
The registration marker lives in an `emptyDir`.
With `node.kerberos.enabled`, the pod also mounts the keytab and `krb5.conf` from the host.
The pod sets `automountServiceAccountToken: false`.
The chart says the node never calls the Kubernetes API.

## 4. Check the grant

The chart renders a ClusterRole named `<scc>-use` that allows the verb `use` on this SCC only.
A RoleBinding with the same name binds it to the node ServiceAccount, in the release namespace only.
With `rbac.createBindings` set to `false` the chart renders no bindings, and the platform team applies this one.
The node pods name their SCC in the `openshift.io/required-scc` annotation, so admission does not pick another one.
With `openshift.nodeSCC.create` set to `false`, the chart renders no SCC or grant, and the node pods are pinned to the SCC named by `openshift.nodeSCC.name`.

## 5. Check the controller

The chart renders no SCC for the controller pods.
The controller pods are pinned to `openshift.controllerSCC`.
When that value is empty, the controller uses `restricted-v2`, or `hostnetwork-v2` when `controller.hostNetwork` is set.
The controller securityContext sets `runAsNonRoot: true`, `allowPrivilegeEscalation: false` and `readOnlyRootFilesystem: true`.
It drops all capabilities.
The controller pod uses an `emptyDir` for its socket and no host path.
On OpenShift the chart leaves `runAsUser` and `runAsGroup` out, so OpenShift assigns the uid.
Without that, the fixed uid `65532` is refused under `restricted-v2`.
With `controller.hostNetwork` on OpenShift, the chart renders a RoleBinding that grants the controller's SCC to the controller ServiceAccount only.

## 6. Confirm on the OpenShift cluster

verify: run `oc get pod -n acme-apps -o yaml` and confirm each pod's `openshift.io/scc` annotation names the SCC this page expects, the node SCC for node pods.
verify: run `oc auth can-i use scc/<name> --as system:serviceaccount:acme-apps:<node-serviceaccount> -n acme-apps` and confirm only the node ServiceAccount may use the node SCC.
