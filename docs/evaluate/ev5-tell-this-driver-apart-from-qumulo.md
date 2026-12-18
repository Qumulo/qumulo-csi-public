---
title: "Tell this driver apart from Qumulo's older CSI driver (`qumulo.csi.k8s.io`)"
description: Check which Qumulo CSI driver a Kubernetes cluster runs or a page describes, by provisioner name, image, install method and Secret keys, and read the differences that Qumulo's guide and this driver's code prove.
type: howto
areas: [provisioning, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 26/41 found; 3 link-only; 12 open
---

# Tell this driver apart from Qumulo's older CSI driver (`qumulo.csi.k8s.io`)

Qumulo has two CSI drivers.
This documentation describes the newer one, whose provisioner is `csi.qumulo.com` and whose version is 0.1.5.
Qumulo's administrator guide describes an older driver, version 1.2.0, whose provisioner is `qumulo.csi.k8s.io` [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
This page is for the architect or platform administrator who has to know which one a Kubernetes cluster runs, or which one a page describes.
Facts about the older driver come only from Qumulo's guide [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver"); facts about this driver come from its code.
verify: that Qumulo's guide still describes version 1.2.0 with these features on the day you read it.
For the terms, see the [glossary](../glossary.md).

## Steps

1. **Read the provisioner of a StorageClass.** Run:

   ```sh
   kubectl get storageclass -o custom-columns=NAME:.metadata.name,PROVISIONER:.provisioner
   ```

   This driver's chart writes `csi.qumulo.com` by default.
   Qumulo's guide writes `qumulo.csi.k8s.io` in its example class [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
   You should now see one of the two names for each [StorageClass](../glossary.md#storageclass-kubernetes) of Qumulo storage.

2. **List the CSIDriver objects.** Run `kubectl get csidriver`.
   This driver's chart creates a CSIDriver object named for its `driverName` value, which defaults to `csi.qumulo.com`.
   You should now see `csi.qumulo.com` in the list when this driver is installed.

3. **Read the images of the driver pods.** Run `kubectl get pods -A -o custom-columns=NAME:.metadata.name,IMAGE:.spec.containers[*].image`.
   This driver's images come from `ghcr.io/qumulo/qumulo-csi-public`, one for the controller and one for the node.
   The older driver's image is `public.ecr.aws/qumulo/csi-driver-qumulo` [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
   You should now see one of those registries on the driver pods.

4. **Ask Helm which chart is installed.** Run `helm list -A`.
   This driver is installed from the chart `qumulo-csi-driver`.
   Qumulo's guide installs the older driver by running a shell script from a downloaded zip file [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
   You should now see a release of the chart `qumulo-csi-driver` if this driver is installed with Helm.

5. **Read which keys the class's Secret holds.** Run:

   ```sh
   kubectl -n <namespace> get secret <name> -o go-template='{{range $k,$v := .data}}{{$k}}{{"\n"}}{{end}}'
   ```

   This driver reads the token from the key `token`, or from a key named for the host it dials.
   In Qumulo's guide the older driver's Secret holds a username and a password, or the key `access_token` [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
   You should now see the key names, and no values.

6. **Read the documentation that matches.** Use these pages for `csi.qumulo.com`, and use [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver") for `qumulo.csi.k8s.io`.
   Do not carry a limit or a parameter from one driver's page to the other.

## What Qumulo's guide says about the older driver

Each line below is from [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").

- It installs from a downloaded zip file with a shell script.
- It runs the image `public.ecr.aws/qumulo/csi-driver-qumulo` at version 1.2.0.
- It requires Kubernetes 1.22 or higher.
- It supports provisioning over NFSv3, and it lists NFSv4.1.
- It supports the access modes `ReadOnlyMany`, `ReadWriteMany`, `ReadWriteOnce` and `ReadWriteOncePod`.
- It lists volume cloning as unsupported.
- Qumulo's guide lists volume snapshot and restore as unsupported for the older driver [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
- Its StorageClass takes `server`, `storeRealPath`, `storeExportPath` and optionally `tenantId`.
- The older driver's `storeRealPath` directory must exist below the NFS export and must not be the NFS export itself [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
- The older driver's Secret holds a username and password, or an access token [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
- By default the older driver accepts any TLS certificate, and the Secret keys `tls_insecure` and `ca_cert` change that [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").

## What this driver does

- The chart requires Kubernetes 1.35.0 or later.
- The `protocol` parameter is empty, `nfs3` or `nfs4.1`.
- It accepts every access mode that is set, and refuses a volume that sets none.
- It reports the snapshot capability, but the chart's snapshot sidecar is off by default.
- It refuses to clone a live volume.
- Its class parameters include `server`, `storeRealPath` and `storeExportPath`, the same names the older driver's example uses.
- It matches parameter names without regard to case, so a copied `tenantId` is read as `tenantID`.
- It refuses `tenantID` on a [shared subdirectory](../glossary.md#shared-subdirectory-driver) class, which is the default layout.
- It refuses any parameter it does not recognize, except the ones Kubernetes adds with the prefix `csi.storage.k8s.io/`.
- For a shared-subdirectory class, an [export](../glossary.md#export-qumulo) whose NFS path equals `exportBasePath` covers the class's volumes.
- It reads the token from the key `token`, or from a key named for the host it dials.
- A Secret that holds only `access_token` therefore gives it no credential, and the request fails with `InvalidArgument`.
- It sends the token as a bearer token and has no username and password option.
- It verifies the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes)'s TLS certificate unless the chart value `qumulo.insecureSkipTlsVerify` is set.
- A private certificate authority goes in a ConfigMap named by `qumulo.caBundle.existingConfigMap`.
- Replication is a feature of this driver, through the [csi-addons](../glossary.md#csi-addons-csi-addons) sidecar, which is off by default.
- Qumulo's guide lists no replication among the features of the older driver [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").

## Where to go next

- [Check features and limits](ev2-check-features-and-limits.md)
- [Supported features and limits](../reference/supported-features-and-limits.md)
- [Choose a volume layout](ev6-choose-a-volume-layout-shared-subdirectory.md)
