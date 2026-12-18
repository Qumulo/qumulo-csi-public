---
title: 'Check the prerequisites'
description: Check what must be in place before you install the Qumulo CSI driver chart, the Kubernetes and Helm versions, a reachable Qumulo cluster with a certificate the controller trusts, a token and an export, and the optional snapshot and csi-addons parts.
type: howto
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 5/11 found; 2 link-only; 4 open
---

# Check the prerequisites

This page is for a platform administrator who is about to install the driver's Helm chart.
It lists what must be true on the Kubernetes cluster and on the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) first, and which parts you need only for snapshots or replication.
It links the pages that hold the detail, and does not repeat them.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`.

## Steps

1. **Check the platform.** Confirm that your Kubernetes version, distribution and node architecture fit the chart.
   See [Check platform support](../evaluate/ev1-check-platform-support-kubernetes-openshift-distributions.md) and the platform floor in [Supported features and limits](../reference/supported-features-and-limits.md#platform-floor-and-architectures).
   You should now have a Kubernetes version at or above the chart's floor, and a Helm version at or above its floor.

2. **Check the features you need.** Confirm that the driver offers them and note its limits; see [Check features and limits](../evaluate/ev2-check-features-and-limits.md).

3. **Check that the controller can reach the REST API.** The controller calls the Qumulo REST API, which by default answers on port 8000 of the `server`.
   The node mounts NFS from the `server` on port 2049.
   For Acme, the controller reaches `https://qumulo.acme.example.com:8000`.
   verify: that the controller pods can open port 8000, and the node pods' hosts port 2049, on the Qumulo cluster through your firewalls.

4. **Check the certificate of the Qumulo cluster.** The chart verifies the certificate of the Qumulo cluster unless `qumulo.insecureSkipTlsVerify` is set, and the chart keeps that setting off by default.
   The chart's comment says a Qumulo cluster's own self-signed certificate can never verify.
   Qumulo documents how to install a signed certificate [[Q39]](https://docs.qumulo.com/administrator-guide/authentication-qumulo-core/installing-signed-ssl-certificate.html "Qumulo: Installing signed ssl certificate").
   A certificate from a private authority needs `qumulo.caBundle`, which the chart mounts on the controller only.
   You should now have a certificate whose name matches how the driver addresses the Qumulo cluster, and whose authority the controller trusts.
   verify: that the controller connects to the REST API with the certificate as installed.

5. **Create the API token and its role.** The driver reads its token from a Kubernetes Secret.
   See [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
   You should now have a token and a Secret that holds it under the key `token`.

6. **Create the base folder and its export.** A shared-subdirectory class needs an export that you create; see [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).
   A dedicated-export class needs none.

7. **If you want snapshots, install the snapshot machinery.** The snapshot CRDs and the snapshot controller are shared by every CSI driver, an administrator installs them once, and the chart does not install them.
   The sidecar for snapshots is off until `sidecars.snapshotter.enabled` is set, because the controller pod cannot become ready without the CRDs.
   The chart's check is `kubectl get crd | grep snapshot`, which should list three CRDs, and `kubectl get pods -A | grep snapshot-controller`.
   verify: the snapshot CRDs and controller on your Kubernetes cluster.

8. **If you want replication, install csi-addons.** The sidecar for it is off until `sidecars.csiAddons.enabled` is set.
   See [Install csi-addons for replication](in11-install-csi-addons-for-replication.md), and for the Qumulo side [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).

## Where to go next

- [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md)
- [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md)
