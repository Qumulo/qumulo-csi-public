---
title: "Move from Qumulo's older CSI driver"
description: Install this driver next to Qumulo's older CSI driver (qumulo.csi.k8s.io), present the existing Qumulo folders to it as static PersistentVolumes, move the workloads over, and confirm that the data is intact.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 13/45 found; 4 link-only; 24 open; 4 unchecked
---

# Move from Qumulo's older CSI driver

This page is for a platform administrator whose workloads use Qumulo's older CSI driver, version 1.2.0 with the provisioner `qumulo.csi.k8s.io` [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver"), and who moves them to this driver.
It installs this driver beside the older one and adopts each existing folder as a static [PV](../glossary.md#pv-kubernetes).
For the terms, see the [glossary](../glossary.md).
For how the two drivers differ, see [Tell this driver apart from Qumulo's older CSI driver](../evaluate/ev5-tell-this-driver-apart-from-qumulo.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the release `qumulo-csi` in the namespace `qumulo-csi`, the workload namespace `acme-apps` and the folder `/acme/legacy/reports`.

## When to use this page

- Workloads use PVCs of the older driver and you want them on this driver.
- You can stop each workload for a short time while its claim moves.
- You need the data to stay where it is on the Qumulo cluster; this page copies nothing.

## What to know first

- This driver registers the name `csi.qumulo.com`.
- The older driver's provisioner is `qumulo.csi.k8s.io` [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
- The two names differ, so the two drivers do not claim the same CSIDriver object.
- The node plugin socket directory of this driver is derived from its driver name.
- verify: that the older driver's node plugin uses a different socket directory from the one above on your nodes.
- Each node pod of this driver holds a host port; the default `node.healthPort` is `29653`.
- The chart refuses to render when another DaemonSet already holds one of its host ports.
- verify: that the older driver's node pods hold none of this driver's host ports on your nodes.
- The tool `qumulo-csi-repoint` does not move volumes from another driver: by default it acts only on PersistentVolumes of this driver's own name, which `-drivername` can change.
- For that tool, see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).
- There is no tool in this driver that converts the PV of another driver.
- A static PV for this driver needs `volumeAttributes` with both `server` and `exportPath`, or the node fails the mount and names the missing keys.
- The token Secret of this driver holds the key `token`; see [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
- Qumulo's guide says the older driver's Secret holds a username and a password, or an access token [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver").
- So the Secret of the older driver cannot be reused as it is.
- verify: that the folder of each older volume is an ordinary directory on the Qumulo cluster that an export covers, and that the PV of the older driver can be deleted without deleting that folder.

## Before you start

- List the PVs of the older driver and note each folder, its export path and its size.
- Set the reclaim policy of each of those PVs to `Retain`, so that deleting a claim cannot delete a folder.
- Have this driver's prerequisites in place; see [Check the prerequisites](../install/in1-check-the-prerequisites.md).
- Take a copy of the data or a snapshot on the Qumulo cluster before you move any workload.

## Steps

1. **Record the volumes of the older driver.**

   ```sh
   kubectl get pv -o custom-columns=NAME:.metadata.name,DRIVER:.spec.csi.driver,CLAIM:.spec.claimRef.name,RECLAIM:.spec.persistentVolumeReclaimPolicy
   ```

   You should now see each PV with the driver `qumulo.csi.k8s.io`, its claim and its reclaim policy.

2. **Install this driver.** Follow [Install with Helm](../install/in2-install-with-helm.md), with a class that names `qumulo.acme.example.com`, a Secret holding the key `token` and a `basePath` that covers the folders.
   For static volumes you may add `rbac.extraSecrets`; see [Adopt an existing Qumulo folder as a volume](../storage-classes/sc9-adopt-an-existing-qumulo-folder-as.md).
   You should now see the controller and node pods `Running` next to the pods of the older driver.

3. **Write a static PV and PVC for one folder.** Follow [Adopt an existing Qumulo folder as a volume](../storage-classes/sc9-adopt-an-existing-qumulo-folder-as.md): the `driver` is `csi.qumulo.com`, the handle names `/acme/legacy/reports`, and `storageClassName` is empty.
   Keep `persistentVolumeReclaimPolicy: Retain` on the new PV as well, so that releasing the new claim cannot delete the folder.
   Name the new claim differently from the old one while both exist.
   You should now have a PV and a claim for the same folder.

4. **Stop the workload that uses the old claim.**

   ```sh
   kubectl -n acme-apps scale deploy/reports --replicas=0
   ```

   You should now see no pod that mounts the old claim.

5. **Apply the new objects and start the workload on the new claim.** Point the workload's `claimName` at the new claim.

   ```sh
   kubectl apply -f acme-legacy-reports.yaml
   kubectl -n acme-apps get pvc acme-legacy-reports
   kubectl -n acme-apps scale deploy/reports --replicas=1
   ```

   You should now see the claim `Bound` and the pod `Running`.

6. **Repeat steps 3 to 5 for each volume.** Move them one at a time.

7. **Retire the old objects.** Delete the old claim, then the old PV, only after you checked the data.
   Remove the older driver last, and only when no PV names it.
   verify: the removal steps for the older driver in Qumulo's guide [[Q21]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/connecting-kubernetes-cluster-with-container-storage-interface-csi-driver.html "Qumulo: Connecting kubernetes cluster with container storage interface csi driver"), and that they leave the folders on the Qumulo cluster.

## How to confirm it worked

- The new claim is `Bound`, and `kubectl get pv` shows the PV with the driver `csi.qumulo.com`.
- A pod lists the existing files in the mount.
- verify: that the data is complete and writable from a pod on a real Kubernetes cluster.
- No claim in `acme-apps` still names a PV of the older driver.

## What can go wrong

- A mount error that the volume context is missing required keys means the PV lacks `server` or `exportPath`.
- A claim that stays `Pending` can mean the new claim names a PV that has another claim; read the events of the claim.
- A move cannot be done in place: this page has no step that changes the driver of an existing PV, and such a field is not one to change by hand.
- verify: whether Kubernetes lets you change the CSI driver of an existing PV; the steps above create new PVs instead.
- Features differ: see [Supported features and limits](../reference/supported-features-and-limits.md) and [Known issues and boundaries](../known-issues.md).

## Where to go next

- [Adopt an existing Qumulo folder as a volume](../storage-classes/sc9-adopt-an-existing-qumulo-folder-as.md)
- [Uninstall the driver](ma9-uninstall-the-driver.md)
