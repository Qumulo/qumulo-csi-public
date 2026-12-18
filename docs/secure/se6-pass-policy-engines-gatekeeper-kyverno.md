---
title: 'Pass policy engines (Gatekeeper, Kyverno)'
description: List the pod-spec features of the controller Deployment and the node DaemonSet that a baseline or restricted policy is likely to flag, as the chart renders them, so a platform team can write exceptions.
type: howto
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 21/26 found; 5 open
---

# Pass policy engines (Gatekeeper, Kyverno)

This page is for a platform team whose admission policy (Gatekeeper, Kyverno or a similar engine) refuses the driver's pods.
It lists what the chart renders in the pod spec of the [controller pod](../glossary.md#controller-pod-driver-kubernetes) and the [node pod](../glossary.md#node-pod-driver-kubernetes), so you can write narrow exceptions.
It states only what the chart renders.
How your policy engine reacts is not something the chart shows, so it is left as `verify:` notes.
The Kubernetes Pod Security Standards define baseline and restricted profiles [[K19]](https://v1-35.docs.kubernetes.io/docs/concepts/security/pod-security-standards/ "Kubernetes: Pod security standards").
For the OpenShift equivalent, see [Audit what the chart's SCC allows](se5-audit-what-the-chart-s-scc.md).
For a pod that admission already refused, see [Recover an install that admission refused](../install/in12-recover-an-install-that-admission-refused.md).
The commands use the namespace `acme-apps`.

## 1. Render the pod specs

Render the chart with your own values and read the two workloads.

```bash
helm template qumulo-csi ./qumulo-csi-driver-0.1.5.tgz -n acme-apps \
  --show-only templates/node.yaml --show-only templates/controller.yaml
```

The node pod is a DaemonSet and the controller pod is a Deployment.

## 2. Match each flagged feature

| Feature a policy flags | Node DaemonSet | Controller Deployment |
|---|---|---|
| Privileged container | The `qumulo-csi-driver` container sets `privileged: true`. | Not set. |
| Host network | `hostNetwork: true`. | Off by default, on with `controller.hostNetwork`. |
| Host paths | The plugin directory, the kubelet registration directory and the kubelet directory. | None. |
| Mount propagation | `Bidirectional` on the kubelet directory mount. | None. |
| Root user | The driver container sets no user, and the other two containers keep uid 0. | `runAsNonRoot: true` and uid `65532`. |
| Privilege escalation | The two sidecars set `allowPrivilegeEscalation: false`, and the driver container leaves it unset. | `allowPrivilegeEscalation: false`. |
| Dropped capabilities | The two sidecars drop `ALL`, and the driver container drops none. | Every container drops `ALL`. |
| Read-only root filesystem | The two sidecars set it, and the driver container does not. | `readOnlyRootFilesystem: true`. |
| Seccomp profile | `RuntimeDefault` at pod level. | `RuntimeDefault` at pod level. |
| Service account token | `automountServiceAccountToken: false`. | Not set by the chart. |

## 3. Write the exceptions

- The node DaemonSet needs an exception for privileged, host network, host paths and mount propagation.
  The chart says the driver container is the one container that needs privilege, because it mounts filesystems in the host's namespace.
- The `node-driver-registrar` container keeps uid 0.
  The chart says a non-root registrar cannot write its socket into the root-owned kubelet registration directory, and the plugin then never registers.
- The `liveness-probe` container on the node keeps uid 0.
  The chart says a non-root uid cannot connect to the socket that the root driver container creates.
- The controller Deployment sets `hostNetwork: true` only when `controller.hostNetwork` is set.
- The controller's fixed uid `65532` is outside the uid range that the OpenShift `restricted-v2` SCC enforces.
- On OpenShift the chart leaves `runAsUser` and `runAsGroup` out of the controller, and keeps `runAsNonRoot`.

## 4. Other fields a policy may read

- The node health port defaults to `29653`.
- The chart derives the registrar health port from the health port plus 6, which is `29659` by default.
- On the host network these container ports are ports on the node.
- The node metrics port is a host port when `metrics.enabled` is set.
- The sidecar images are pinned by tag and digest.
- The node image tag defaults to the chart's `appVersion`.

verify: render the chart and run it through your policy engine in audit mode, and confirm the list of violations matches the table above.
verify: confirm on the Kubernetes cluster whether your baseline policy treats the registrar's and liveness probe's uid 0 as a violation, because the pod spec sets no `runAsUser` for them.
verify: confirm whether your policy engine checks init containers, ephemeral containers or only the pod's `containers` list, because the chart renders no init container.
