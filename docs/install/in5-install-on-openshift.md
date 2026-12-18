---
title: 'Install on OpenShift'
description: Install the driver's Helm chart on OpenShift, check which security context constraint each pod received, and set the options for host networking, a cluster proxy, a trusted CA bundle, and a platform team that owns the constraints and bindings.
type: howto
areas: [chart]
requires: ['in2-install-with-helm.md']
---

# Install on OpenShift

This page is for a platform administrator who installs the driver on an OpenShift [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes).
It follows [Install with Helm](in2-install-with-helm.md) and covers only what OpenShift changes: security context constraints (SCCs), host ports, a proxy and a trusted CA bundle.
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com` and the project `qumulo-csi`.

## What the chart does on OpenShift

- The chart detects OpenShift when the cluster serves `security.openshift.io/v1` SecurityContextConstraints, because `openshift.enabled` is `auto` by default.
- With `openshift.enabled` set to `true`, the chart treats the cluster as OpenShift without detecting it.
- The install is the same `helm install` as on any other cluster, with no SCC step for you.
- The chart records OpenShift 4.22 as the tested version, for the architectures `x86_64` and `aarch64`.
- The chart's README says that OpenShift 4.21 and older ship Kubernetes 1.34.
- The chart refuses a Kubernetes version below 1.35, through its `kubeVersion` of `>=1.35.0-0`.
- The controller pods run under the SCC `restricted-v2` when `openshift.controllerSCC` is empty and `controller.hostNetwork` is off.
- The chart leaves the fixed user ID of the controller out when its SCC name starts with `restricted` or `hostnetwork`, so that OpenShift assigns one.
- The node pods run under an SCC of their own, which the chart creates and grants to the node service account only.
- That SCC allows a privileged container, the host network, host ports and host paths, and it forbids host PID, host IPC and added capabilities.
- The SCC is named `<namespace>-<fullname>-node`, or `<fullname>-node` when the release is named after its namespace.
- For release `qumulo-csi` in the project `qumulo-csi`, the node SCC is `qumulo-csi-qumulo-csi-driver-node`.
- Each pod carries the annotation `openshift.io/required-scc`, so that admission does not pick another SCC.
- If the cluster serves SCCs but `openshift.enabled` is `false`, the chart's install notes warn that the node DaemonSet will create no pods.
- Downgrading OpenShift is not supported, by Red Hat or by this driver; to go back to an earlier driver release, see [Downgrades](../maintain/ma2-upgrade-the-driver-on-openshift.md#downgrades).

## Steps

1. **Check the version.** Use OpenShift 4.22, the version on which the chart was tested.
   You should now know the Kubernetes version of your cluster, which must be 1.35 or later.

2. **Create the project and the Secret.** Use `oc` in place of `kubectl`.

   ```sh
   oc new-project qumulo-csi
   ```

   Create the Secret that holds the token as in [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
   You should now see the project and the Secret `qumulo-api-token` in it.

3. **Write the values file.** Start from the file in [Install with Helm](in2-install-with-helm.md).
   For a render that sees no cluster, such as GitOps, set `openshift.enabled: true`; a plain `helm template` finds no SCC resource and leaves the SCC out.
   Add the options below that your cluster needs.
   You should now have a values file with one class.

4. **Install the chart.**

   ```sh
   helm install qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.6 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`, and the install notes name the SCC of the controller pods and of the node pods.

5. **Check which SCC each pod got.**

   ```sh
   oc -n qumulo-csi get pods -o custom-columns='NAME:.metadata.name,SCC:.metadata.annotations.openshift\.io/scc'
   oc -n qumulo-csi auth can-i use securitycontextconstraints/qumulo-csi-qumulo-csi-driver-node --as=system:serviceaccount:qumulo-csi:qumulo-csi-qumulo-csi-driver-node
   ```

   The install notes print both commands with the names filled in.
   You should now see `restricted-v2` for the controller pods, the node SCC for the node pods, and `yes` from the second command.

6. **Run the chart's tests.** Follow step 7 of [Install with Helm](in2-install-with-helm.md).
   The test pods are pinned to the SCC named by `openshift.testSCC`, which is empty by default and then follows `openshift.controllerSCC`, or is `restricted-v2` with `controller.hostNetwork`.
   You should now see the readiness test and the volume test pass.

## Options for your cluster

### Host ports of the node pods

- The node DaemonSet runs with `hostNetwork: true`, so `node.healthPort` and `node.registrarHealthPort` are host ports on every node.
- `node.healthPort` is `29653` by default.
- `node.registrarHealthPort` is `0` by default, which means `node.healthPort` plus 6.
- The install is refused, naming the DaemonSet, when another DaemonSet already holds one of those ports.
- That check reads the live cluster, so a render skips it.
- A cluster that also runs the upstream `csi-driver-nfs` needs another `node.healthPort`, because the chart's comment says both use `29653`.

### A Qumulo cluster reachable only from the nodes

- By default the controller reaches the Qumulo REST API over the pod network.
- `controller.hostNetwork: true` runs the controller on the node's network instead.
- The chart then selects the SCC `hostnetwork-v2` for the controller, and the default `dnsPolicy` becomes `ClusterFirstWithHostNet`.
- The chart requires the controller replicas to run on different nodes, so you need as many matching nodes as `controller.replicaCount`; the rule is added to your own `controller.affinity`, so count only the nodes your `nodeSelector` and `affinity` allow.
- The ports that the controller listens on become ports on its node, and another DaemonSet that holds one of them refuses the install.
- An `openshift.controllerSCC` that starts with `restricted` is refused together with `controller.hostNetwork`.
- To use an SCC of your own, set `openshift.controllerSCC`, and `openshift.controllerSCCRole` to the ClusterRole that grants `use` of it.

### Red Hat's sidecar images

- The sidecars (provisioner, resizer, snapshotter, registrar and livenessprobe) default to the upstream images from `registry.k8s.io`.
- The chart carries `values-openshift-4.22.yaml`, which switches those five to Red Hat's builds for OpenShift 4.22 and changes nothing else.
- Take the file from the chart and add it after your own values:

  ```sh
  helm pull oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver --version 0.1.6 --untar
  helm install qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
    --version 0.1.6 -n qumulo-csi \
    -f values.yaml -f qumulo-csi-driver/values-openshift-4.22.yaml
  ```

- The images come from `registry.redhat.io`, which the cluster's global pull secret already covers; do not use this file on plain Kubernetes.
- The health monitor and the csi-addons sidecar keep the chart's own images, because Red Hat ships no build of them.
- Red Hat's builds trail upstream by about two minor releases, and a scanner reports more findings in them; see [Check the images for vulnerabilities](../secure/se7-check-the-images-for-vulnerabilities.md).

### A cluster proxy

- The controller pods do not inherit the cluster's proxy settings.
- Read the settings with `oc get proxy cluster -o jsonpath='{.status}'`, and copy them into `controller.proxy.httpsProxy`, `controller.proxy.httpProxy` and `controller.proxy.noProxy`.
- Only the driver container gets these settings.
- The chart always adds `.svc`, `.cluster.local` and the Kubernetes API service address to the no-proxy list.
- List the Qumulo clusters that you reach directly in `controller.proxy.noProxy`.

### The cluster's trusted CA bundle

- `openshift.trustedCABundle: true` makes the controller trust the cluster's CA bundle for the Qumulo REST API.
- The chart creates an empty ConfigMap labelled `config.openshift.io/inject-trusted-cabundle`, and OpenShift fills it.
- The controller reads the bundle through `SSL_CERT_FILE`.
- The chart refuses `openshift.trustedCABundle` together with `qumulo.caBundle.existingConfigMap`, and together with `qumulo.insecureSkipTlsVerify`.

### A platform team that owns the SCC and the bindings

- With `openshift.nodeSCC.create` set to `false`, the chart renders no node SCC and no grant.
- The node pods are then pinned to the SCC named by `openshift.nodeSCC.name`, which your cluster admin creates and grants to the node service account.
- With `rbac.createBindings` set to `false`, the chart renders no RoleBinding or ClusterRoleBinding.
- Your platform team gets the exact YAML by rendering the chart with `rbac.createBindings` set to `true` and showing only its bindings template, and applies it before the install.
- With `rbac.checkBindings` left `true`, the install stops before it changes anything and names each binding that is missing or wrong.

## Where to go next

- [Install with Helm](in2-install-with-helm.md)
- [Install in an air-gapped environment](in4-install-in-an-air-gapped-environment.md)
- [Chart values](../reference/chart-values.md)
