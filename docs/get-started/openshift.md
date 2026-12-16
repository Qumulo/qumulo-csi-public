# Install on OpenShift

The driver installs on OpenShift with the same `helm install` as on any other
cluster. There is no SCC step: the chart makes the security settings the node
plugin needs and grants them to the node plugin alone.

This page covers installing from the **public registry**, which is how the
chart and images are distributed: the cluster pulls them straight from the
internet, with no mirror and no pull secret.

Work through [Install the driver](install.md) first. This page lists only what
is different on OpenShift. For day-two work — auditing the SCC, upgrades,
proxy and CA failures, monitoring and uninstall — see
[Operate on OpenShift](../operate/openshift-operations.md).

## Supported versions

| | Supported |
|---|---|
| OpenShift Container Platform | 4.22 |
| Kubernetes | 1.35 and later |
| Node operating system | RHCOS 9.8 |
| NFS | 4.1 and 3 |
| Architectures | `x86_64`, `aarch64` |
| Driver | 0.1.5 |

!!! warning "OpenShift 4.21 and older are not supported"
    The chart enforces `kubeVersion: ">=1.35.0-0"`, and OpenShift 4.21 ships
    Kubernetes 1.34. `helm install` refuses the chart rather than installing
    something that cannot work.

Tested on OpenShift 4.22 with SELinux enforcing, on both NFS 4.1 and NFS 3.

!!! note "Downgrades"
    Downgrading OpenShift is not supported, by Red Hat or by this driver. To go
    back to an earlier driver release, use `helm rollback`; see
    [Downgrades](../operate/openshift-operations.md#downgrades).

## What the chart does on OpenShift

OpenShift admits every pod through a SecurityContextConstraint (SCC). The chart
finds OpenShift by itself (`openshift.enabled: auto`) and then:

| Pod | SCC | Why |
|---|---|---|
| Controller | `restricted-v2`, OpenShift's default | It only talks HTTPS to the Qumulo API. The chart drops its fixed user ID so OpenShift can give it one from the project's range. |
| Node plugin | its own SCC, `qumulo-csi-qumulo-csi-driver-node` for the install above (in general `<namespace>-<release>-qumulo-csi-driver-node`; the namespace is left out when the release is named after it) | It mounts NFS on the host, so it must be privileged, on the host network and use host paths. The SCC allows that and nothing more, and only the node service account may use it. |

Each pod names its SCC (`openshift.io/required-scc`), so OpenShift never picks
another SCC that a cluster admin granted for something else.

The exact permission set, and how to hand SCC management to a cluster admin,
are in [Operate on OpenShift](../operate/openshift-operations.md#audit-what-the-charts-scc-allows).

## Before you start

The chart and both images are pulled from a public registry, so there is no
pull secret and no mirroring step. Red Hat's sidecar images, if you choose them
([below](#use-red-hats-sidecar-images)), come from `registry.redhat.io`, which
the cluster's global pull secret already covers. What the cluster needs:

- The workers can reach the registry. An OpenShift cluster behind a proxy
  reaches it through the cluster-wide Proxy, which the kubelet already uses —
  that is separate from the controller's own proxy settings, below.
- The machine running `helm` can reach the same registry. Helm pulls the
  chart itself; the kubelet pulls the images.
- A project to install into, and the `values.yaml` from
  [Install the driver](install.md), step 3. It holds driver settings only —
  the Qumulo cluster address, the API token and the StorageClass come later,
  when you [create your first volume](first-volume.md).

## Install

```bash
oc new-project qumulo-csi

helm install qumulo-csi \
  oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
  --version 0.1.5 -n qumulo-csi -f values.yaml
```

Qumulo gives you the exact `--version` for your release.

The chart published to the public registry carries the public image
repositories as its defaults, so nothing in `values.yaml` points at images:
leave `image.controller.repository`, `image.node.repository` and
`image.pullSecrets` unset. Confirm what the install will pull before you run
it:

```bash
helm show values oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
  --version 0.1.5 | grep -A2 'repository:'
```

That is all there is to it. There is no SCC step: the chart creates the node
plugin's SCC and grants it to the node service account.

!!! note "Rendering offline for GitOps"
    Plain `helm template` has no cluster to ask, so `openshift.enabled: auto`
    finds no `SecurityContextConstraints` and the SCC is silently left out.
    Set `openshift.enabled: true` in `values.yaml` for any render that cannot
    see the cluster. Argo CD passes the destination cluster's API versions to
    Helm, so detection can work there — set `openshift.enabled: true` anyway
    rather than depend on it.

## Use Red Hat's sidecar images

The chart's sidecars (provisioner, resizer, snapshotter, registrar and
livenessprobe) default to the upstream images from `registry.k8s.io`, which
work on any cluster. On OpenShift you can run Red Hat's builds of the same
sidecars for OpenShift 4.22 instead.

The chart carries a values file that switches the five images and changes
nothing else. Take it from the chart and add it after your own values:

```bash
helm pull oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
  --version 0.1.5 --untar

helm install qumulo-csi \
  oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
  --version 0.1.5 -n qumulo-csi \
  -f values.yaml -f qumulo-csi-driver/values-openshift-4.22.yaml
```

If the chart you pulled has no such file, it is older than this feature: use a
newer release.

The images come from `registry.redhat.io`. Every OpenShift cluster already has
a login for it in its global pull secret, so there is nothing to add. Do not
use this file on plain Kubernetes: those clusters cannot pull from
`registry.redhat.io` without a Red Hat login.

Two sidecars keep the chart's own images, because Red Hat ships no build of
them: the health monitor (`sidecars.healthMonitor`, off by default) and the
csi-addons sidecar (`sidecars.csiAddons`, a Qumulo rebuild).

Red Hat's builds trail upstream by about two minor releases (for example
csi-provisioner v6.2.0 against the chart's v6.4.1). The file lists each
version. None of the newer upstream changes is a feature this driver uses.
They also carry older Go modules, so a scanner such as Trivy reports more HIGH
findings in them than in the default images, and CRITICAL ones in two; see
[Container image vulnerabilities](../features/security.md#container-image-vulnerabilities).

Check which images the pods run:

```bash
oc -n qumulo-csi get pods \
  -o jsonpath='{range .items[*]}{range .spec.containers[*]}{.image}{"\n"}{end}{end}' \
  | sort -u
```

## Check the install

```bash
oc -n qumulo-csi get pods \
  -o custom-columns='NAME:.metadata.name,SCC:.metadata.annotations.openshift\.io/scc'
```

The controller pods show `restricted-v2`; the node pods show the chart's SCC.
The install notes (`helm status qumulo-csi -n qumulo-csi`) print both commands
with your names filled in.

Then run the chart's tests:

```bash
helm test qumulo-csi -n qumulo-csi
```

**The readiness test always runs.** It checks that the controller is
Available, that every node pod is Ready and that the driver is registered on
the nodes. It runs from the controller image (`qumulo-csi-driver ready-check`)
under the controller's SCC — `restricted-v2`, unless you set
`openshift.controllerSCC`.

**To prove a volume works end to end**, set `tests.storageClass` to a class
first. A pod under the same SCC then writes a file to a 1 GiB volume on that
class and reads it back. The class must let a non-root user write
(`mountPermissions: "0777"`, the default).

**Where the volume test runs.** Only on nodes the node plugin runs on; it
takes `node.nodeSelector`, `node.tolerations` and `node.affinity`.

!!! note "Node pods may be refused for a few seconds"
    On a fresh project the DaemonSet can be created before the SCC and its
    grant are in effect. The DaemonSet retries and the pods are admitted.
    See [The SCC settles after the install starts](../operate/openshift-operations.md#the-scc-settles-after-the-install-starts).

## Clusters with their own SCCs and a policy engine

Some clusters do not let workloads use `restricted-v2`, do not let a workload
chart create SCCs, or use a policy engine such as Gatekeeper so that only a
platform team may create RoleBindings, ClusterRoleBindings or Helm's release
Secrets. The chart supports all of these. A full example is in
`test/openshift/values/openshift-values-gatekeeper.yaml`:

```yaml
openshift:
  enabled: true
  # Your cluster's restricted SCC. A name starting with "restricted" makes
  # the chart leave the controller's uid out, so OpenShift assigns one from
  # the namespace's range. For another name that also assigns a uid, add
  # assignControllerUID: true.
  controllerSCC: restricted-csi
  nodeSCC:
    create: false            # your platform team makes and grants it
    name: qumulo-csi-node
rbac:
  createBindings: false      # your platform team applies every binding
node:
  nodeSelector:
    storage-node: "true"    # quoted: a node selector value is a string
controller:
  nodeSelector:
    storage-node: "true"
```

Before the install, the platform team:

1. Creates the node SCC and grants it to the node service account
   ([Let your cluster admin manage the SCC](../operate/openshift-operations.md#let-your-cluster-admin-manage-the-scc)).
2. Applies the bindings the chart would have made
   ([Bindings applied by a platform team](../operate/openshift-operations.md#bindings-applied-by-a-platform-team)).

Then install as usual. If Helm's release Secrets are also blocked, install
with `HELM_DRIVER=configmap`
([Helm release storage](../operate/openshift-operations.md#helm-release-storage)).
The install stops before it changes anything, naming each binding that is
missing or wrong.

!!! warning "Use a values file or `--set-string` for node selectors"
    `--set node.nodeSelector.storage-node=true` makes the value a boolean,
    which the API server refuses. Quote it in a values file, as above, or use
    `--set-string`.

## The node plugin binds a host port

The node DaemonSet runs with `hostNetwork: true`, so the livenessprobe's and
the registrar's `/healthz` ports are **host** ports on every worker:

```yaml
node:
  healthPort: 29653            # the default
  registrarHealthPort: 0       # the default: healthPort + 6, so 29659
```

They must not collide with anything else on your workers. A second release of
this chart on the same cluster needs its own `healthPort` (and, with metrics
on, its own `metrics.port.node`); its registrar port then follows as
`healthPort + 6`. The install or upgrade is refused, naming the DaemonSet
that holds the port, if another DaemonSet already uses one of these ports.
29653 is also the upstream `csi-driver-nfs` node health port — a cluster
running both needs a different number there. The chart's node SCC allows host ports; an SCC supplied
by your cluster admin must do the same.

## Arrays reachable only from the nodes

By default the controller reaches the Qumulo REST API over the pod network.
Some clusters route the storage network only from the nodes themselves, so a
pod on the pod network has no path to the array. A node selector alone does
not change that: the pod still uses the pod network. Run the controller on
the node's network instead:

```yaml
controller:
  hostNetwork: true
  nodeSelector:
    storage-node: "true"    # only nodes with a route to the array
```

What the chart then does:

| | |
|---|---|
| Network | `hostNetwork: true` and `dnsPolicy: ClusterFirstWithHostNet`, so the sidecars still find the Kubernetes API |
| SCC | `hostnetwork-v2`, OpenShift's own SCC for host networking: no privilege, no hostPath, all capabilities dropped, a uid from the namespace's range. The fixed uid is left out |
| Grant | a RoleBinding `<release>-qumulo-csi-driver-controller-scc` to `system:openshift:scc:hostnetwork-v2`, for the controller service account only. The node plugin's privileged SCC is not shared |
| Placement | the replicas are kept on different nodes (required anti-affinity between host-network replicas only), so you need as many matching nodes as `controller.replicaCount` (2). The rule is added to your own `controller.affinity`, which is kept, so count only the nodes your `nodeSelector` and `affinity` allow. Turning `hostNetwork` off again is an ordinary rollout |
| Rollout | one replica at a time (`maxSurge: 0`); the other keeps the leases |
| `helm test` | the test pods stay on `restricted-v2`; they never use the host network |

**Ports on the node.** Every port the controller listens on becomes a port on
its node: 29652 (`/healthz`), `metrics.port.provisioner` (29656),
`metrics.port.resizer` (29657), `metrics.port.snapshotter` (29658), and with
them `sidecars.csiAddons.controllerPort` (9070) and `metrics.port.controller`
(29654). They must be free on the selected nodes; the install is refused,
naming the DaemonSet, if another DaemonSet already holds one. They differ from
the node plugin's ports, so both can run on one node. A `NetworkPolicy` does
not cover host-network ports.

**Your own SCC.** Name it and the ClusterRole that grants it:

```yaml
openshift:
  controllerSCC: hostnet-csi            # must allow host networking
  assignControllerUID: true             # if it assigns a uid from the range
  controllerSCCRole: use-hostnet-csi    # grants "use" on that SCC
```

A `restricted*` SCC refuses host networking, so `controller.hostNetwork` with
one is refused at install. With `rbac.createBindings: false` the platform team
applies the controller's grant with the other bindings; it is listed with
them.

**Verify TLS.** Give the controller the array's CA (`qumulo.caBundle`, or
`openshift.trustedCABundle: true` when the CA is in the cluster's bundle)
rather than `insecureSkipTlsVerify`.

## Clusters behind a proxy

Pods installed with Helm do not get the cluster's proxy settings. Read them
from the cluster and give them to the controller:

```bash
oc get proxy cluster -o jsonpath='{.status}'
```

```yaml
controller:
  proxy:
    httpsProxy: http://proxy.example.com:3128
    noProxy: 192.0.2.10        # arrays reached directly, if any
```

The Kubernetes API, `.svc` and `.cluster.local` are always added to the
no-proxy list.

## Trust the cluster's CA bundle

If the Qumulo cluster's certificate is signed by a CA your OpenShift cluster
already trusts (its Proxy `trustedCA`), set `openshift.trustedCABundle: true`.
OpenShift fills a ConfigMap the chart creates, and the controller uses it. This
replaces `qumulo.caBundle`; do not set both.

## If an upgrade fails part-way

An upgrade that fails part-way needs `--force` to repair
(`--force-replace --server-side=false` for a release Helm 4 installed), or a
delete-and-upgrade by hand — see
[If an upgrade fails part-way](../operate/openshift-operations.md#if-an-upgrade-fails-part-way).

## A StorageClass names a Secret that does not exist

The controller may read only the Secrets its classes name, so for any other name
the API answers "forbidden", not "not found". A claim on a class whose Secret
name is misspelt stays Pending with an event like
`secrets "<name>" is forbidden: ... cannot get resource "secrets"`. Check the
Secret's name and namespace in the class.

## What application pods need

Tested on OpenShift 4.22 with SELinux enforcing, on NFS 4.1 and NFS 3.

**No special settings for most apps.** A pod under OpenShift's default SCC,
`restricted-v2`, runs with a random user ID and group 0. It can read and write
a Qumulo volume with the default class settings. It needs no `fsGroup`, no
`supplementalGroups` and no SELinux option. Two pods with different SELinux
labels can share one volume.

**The folder permission decides who can write.** Set it per StorageClass with
`mountPermissions`:

| `mountPermissions` | `restricted-v2` (random user ID) | `nonroot-v2` (fixed non-root user) | `anyuid` or `privileged` (root) |
|---|---|---|---|
| `0777` (default) | read and write | read and write | read and write |
| `0770` | read and write (group 0) | read and write, if the image's primary group is 0 | read and write |
| `0750` | read only | read only | read and write |

The driver sets `fsGroupPolicy: None`, so Kubernetes never changes file
owners. A pod's `fsGroup` does not grant it access: with `0750`, a pod with
`fsGroup` still cannot write. Root pods write as root on the array unless the
export squashes root.

**User-namespace pods cannot use NFS volumes.** A pod with `hostUsers: false`
(for example under `restricted-v3`) fails to start:
`mount_setattr ... doesn't support idmap mounts on this kernel`. Linux NFS
does not support ID-mapped mounts, on any distribution — this is not specific
to RHCOS, to OpenShift or to Qumulo. Run such apps with `hostUsers` unset.

**Read-only volumes.** Set `readOnly: true` on the pod's volume or
`volumeMounts`. A class that only adds `ro` to `mountOptions` is refused on
RHCOS; see [Read-only volumes](../features/mount-options.md#read-only-volumes).

**Single-writer volumes.** `ReadWriteOnce` does not stop a second pod on
another node from writing — this driver has no attach stage, so Kubernetes does
not enforce it. Use `ReadWriteOncePod`, which Kubernetes enforces itself. See
[Access modes](../features/access.md#share-one-volume-between-many-pods).

## Next

- [Operate on OpenShift](../operate/openshift-operations.md) — SCC auditing, upgrades, monitoring, uninstall
- [Chart values: OpenShift](../reference/chart-values.md#openshift) — every `openshift.*` value
- [Security](../features/security.md#openshift-scc-admission) — why the node plugin is privileged and the controller is not
