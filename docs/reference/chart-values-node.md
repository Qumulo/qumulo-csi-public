---
title: 'Chart values: node, RBAC and tests'
description: The values of the qumulo-csi-driver Helm chart that configure the node pod, RBAC and OpenShift, and the chart's tests, with each key's meaning, default and limits.
type: reference
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 83/83 found
---

# Chart values: node, RBAC and tests

The release-wide values, images and Qumulo connection are in [Chart values](chart-values.md).

## Node

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `node.healthPort` | Host port of the node liveness probe. | `29653` | 1024 to 65535. |
| `node.registrarHealthPort` | Host port of the registrar health endpoint. | `0`, which means `healthPort` plus 6. | Must differ from `node.healthPort`. |
| `node.minReadySeconds` | How long a node pod must be Ready. | `10` | - |
| `node.kerberos.enabled` | Host Kerberos files for `krb5*` classes. | `false` | A `krb5*` class is refused without it, with `nfs3`, or without `provisioningModel: dedicated-export`. |
| `node.kerberos.keytabPath`, `.krb5ConfPath` | Host paths of the keytab and `krb5.conf`. | `/etc/krb5.keytab`, `/etc/krb5.conf` | Absolute paths. |
| `node.kerberos.hostPathType` | The hostPath type of those files. | `FileOrCreate` | `FileOrCreate` or `File`. |
| `node.unmountTimeout` | How long unpublish waits for a plain `umount`. | Empty: no argument is passed, so the driver's own `30s` applies. | Empty or a Go duration; zero is refused. |
| `node.kubeletDir` | The kubelet root directory. | `/var/lib/kubelet` | Starts with `/`. |
| `node.resources.registrar`, `.livenessProbe`, `.driver` | Per-container resources. | Memory limit equals request: `64Mi`, `64Mi`, `256Mi`. | - |
| `node.priorityClass.create`, `.value`, `.preemptionPolicy` | A PriorityClass for node pods. | `true`, `1000000000`, empty. | Value 0 to 1000000000; policy empty, `PreemptLowerPriority` or `Never`. A changed value or policy on an existing class is refused. |
| `node.priorityClassName` | A PriorityClass to use instead. | Empty. | - |
| `node.tolerations`, `node.nodeSelector`, `.affinity`, `.podAnnotations`, `.updateStrategy` | Scheduling and rollout. | Tolerates every taint; the rest are empty. | - |
| `node.terminationGracePeriodSeconds` | Time before the pod is killed. | `30` | - |
| `node.driverSecurityContext` | The driver container. | `privileged: true` | - |
| `node.registrarSecurityContext`, `node.livenessProbeSecurityContext` | The two sidecars. | No escalation, read-only root, all capabilities dropped. | - |

- The chart refuses a `node.healthPort` or `node.registrarHealthPort` equal to `metrics.port.provisioner`, `.resizer` or `.snapshotter`.
- With `metrics.enabled`, the chart refuses either number when it equals `metrics.port.controller` or `metrics.port.node`.
- The chart refuses a node host port that a DaemonSet other than its own already holds.
- The chart's notes say a second release of the chart needs its own `node.healthPort`, `node.registrarHealthPort` and `metrics.port.node`.
- The chart's notes say the upstream csi-driver-nfs node health port is also `29653`, so a cluster that runs both needs a different number here.
- The chart's notes say `node.unmountTimeout` bounds the plain `umount` before the driver escalates to `umount -f` and then `umount -l`.
- The chart's notes say not to raise `node.unmountTimeout` past the workload pods' `terminationGracePeriodSeconds`.
- The chart's notes say the kubelet gives each unmount two minutes, so a value above about 100 seconds changes nothing.
- The chart's notes say that with `FileOrCreate` the kubelet creates empty host files on a node that lacks them, so non-Kerberos volumes still mount there.
- The chart's notes say that with `FileOrCreate` a Kerberos volume on such a node is refused, naming the missing keytab.
- The chart's notes say that with `File` the node plugin is refused on a node that lacks the files, so no volume of any class mounts there.
- The chart's notes say a Kerberos mount needs the node joined to the same AD domain as the Qumulo cluster.
- The chart's notes say a Kerberos mount needs a readable keytab and `krb5.conf` on the node.
- The chart's notes say a Kerberos mount needs `rpc.gssd` running on the host, and fails at the GSS handshake without it.
- The chart's notes say `node.kerberos.enabled` is a deliberate act: the checklist above is why the chart refuses a `krb5*` class without it.
- The chart's notes say the installing user needs `create` on `priorityclasses`, because the PriorityClass is cluster-scoped.
- With an empty `node.priorityClass.preemptionPolicy`, the chart gives a new PriorityClass the policy `Never`.
- With an empty `node.priorityClass.preemptionPolicy`, the chart keeps the policy of an existing PriorityClass.
- The chart's notes say that with `Never` a node plugin pod re-rolled onto a packed node can stay Pending, and that node's Qumulo volumes then cannot mount or unmount.
- The refusal of a changed PriorityClass value or policy says to delete the PriorityClass with kubectl and upgrade again.
- The chart's notes say setting one `node.resources` container to an empty mapping still gives it the default values, because Helm merges it with them.
- The chart's notes say setting a `node.resources` container to `null` removes its requests and puts the node pods in the BestEffort QoS class.
- The chart's notes say a flat `{requests, limits}` object under `node.resources` is accepted for all three containers.
- The chart's notes say that with both a flat form and a per-container key, the flat form wins.

## RBAC and OpenShift

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `rbac.clusterWideSecrets` | Cluster-wide `get` on Secrets, instead of the Secrets the classes name. | `false` | - |
| `rbac.extraSecrets` | Further Secrets the controller must read. | `[]` | Entries need `secretName`; `secretNamespace` is optional. |
| `rbac.createBindings` | Renders the RoleBindings and ClusterRoleBindings. | `true` | Off, a platform team applies them. |
| `rbac.checkBindings` | With `createBindings: false`, checks the bindings exist before install. | `true` | A missing or wrong binding stops the install. |
| `openshift.enabled` | OpenShift handling. | `auto` | `auto`, `true` or `false`. |
| `openshift.controllerSCC`, `.controllerSCCRole`, `.testSCC` | SCC for controller and test pods, and the role granting it. | Empty, which the chart fills in as described below. | A `restricted*` `controllerSCC` is refused with `controller.hostNetwork`. |
| `openshift.assignControllerUID` | Lets OpenShift assign the controller uid. | `auto` | `auto`, `true` or `false`. |
| `openshift.nodeSCC.create`, `.name` | Renders the node SCC, or names one made by an administrator. | `true`, empty | With `create: false`, the node pods are pinned to `name`. |
| `openshift.trustedCABundle` | Trusts the Kubernetes cluster's CA bundle for the Qumulo API. | `false` | Refused with `qumulo.insecureSkipTlsVerify: true` and with `qumulo.caBundle.existingConfigMap`. |

- The chart's notes say the platform team applies the bindings first when `rbac.createBindings` is `false`.
- The chart's notes say the bindings' YAML comes from rendering the chart's `rbac-bindings.yaml` template with `rbac.createBindings` set to `true`.
- The chart's notes say switching an installed release to `false` makes Helm delete the bindings it made.
- With `rbac.createBindings: false`, the chart refuses an upgrade while a binding made by this release lacks the annotation `helm.sh/resource-policy=keep`.
- The refusal says the platform team must annotate each such binding with `helm.sh/resource-policy=keep` first.
- The chart's templates say that without that annotation the controller would lose its permissions during the upgrade.
- With `rbac.checkBindings: false`, the chart skips the binding check, so nothing stops that upgrade.
- The chart's notes say `rbac.checkBindings: false` is for an install identity that may not read RoleBindings and ClusterRoleBindings.
- The chart's templates say that without that read access the binding lookup fails with "forbidden".
- Without `secretNamespace`, an `rbac.extraSecrets` entry uses the release namespace.
- With `openshift.enabled: auto`, the chart treats the cluster as OpenShift when it serves `security.openshift.io/v1` `SecurityContextConstraints`.
- The chart's notes say an offline render sees no cluster, so `openshift.enabled` needs `true` there.
- The chart's notes say that on OpenShift without the node SCC, the DaemonSet creates no pods while `helm install` reports success.
- With an empty `openshift.controllerSCC`, the chart uses `restricted-v2`, or `hostnetwork-v2` with `controller.hostNetwork`.
- With an empty `openshift.controllerSCCRole`, the chart uses `system:openshift:scc:<controllerSCC>`.
- With an empty `openshift.testSCC`, the chart uses `controllerSCC`, or `restricted-v2` with `controller.hostNetwork`.
- With `openshift.assignControllerUID: auto`, the chart leaves out the controller's `runAsUser` and `runAsGroup` when `controllerSCC` starts with `restricted` or `hostnetwork`.
- With `openshift.assignControllerUID: false`, the chart keeps them.
- The chart's notes say `true` is for a custom SCC with another name that assigns a uid from the namespace's range.
- The chart's notes say `false` is for an SCC that lets the pod choose its uid, such as `nonroot-v2` or `anyuid`.
- The chart's notes say the fixed controller uid `65532` is outside the uid range that `restricted-v2` enforces, so every controller pod is refused.
- The chart's notes say the helm test pods use `controllerSCC` and follow the same `assignControllerUID` choice.
- With `openshift.nodeSCC.create: false`, the chart renders no node SCC and no grant.

## Tests

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `tests.ready.enabled`, `tests.ready.image` | The readiness test, and its image. | `true`, empty, which means the controller image. | The tag `latest` is refused. |
| `tests.storageClass` | The class the volume test claims from. | Empty: no volume test. | - |
| `tests.size` | The volume test's claim size. | `1Gi` | A number with an optional suffix such as `Gi`. |
| `tests.image`, `tests.imagePullPolicy` | The volume test's image and pull policy. | A pinned `ubi-micro` image, `IfNotPresent` | The tag `latest` is refused. The pull policy is `Always`, `IfNotPresent` or `Never`. |

- The chart's notes say `tests.ready.image` is set only to a mirror of the controller image, because the test runs `qumulo-csi-driver ready-check`.
- The chart refuses a `tests.image` or `tests.ready.image` with neither a tag nor a digest.
- The chart's schema says the `tests.image` image needs a POSIX shell, `cat` and `sync`.
- The chart's notes say the class named by `tests.storageClass` needs a `mountPermissions` that lets a non-root user write.
- The chart's notes say the volume test runs as uid `65532`, or under `openshift.controllerSCC` on OpenShift.
- The chart's notes say a failed volume test keeps its pod and claim.
- The chart's notes say to run `helm test` without its log option, because Helm exits 1 on a passing test otherwise.
