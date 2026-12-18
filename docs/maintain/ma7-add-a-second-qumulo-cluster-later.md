---
title: 'Add a second Qumulo cluster later'
description: Add a second Qumulo cluster to a running release of the Qumulo CSI driver with a new Secret and a new StorageClass, without touching the classes that already hold volumes.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 29/45 found; 3 link-only; 13 open
---

# Add a second Qumulo cluster later

This page is for a platform administrator whose release already serves one [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) and who now adds a second one.
It adds a Secret and a [StorageClass](../glossary.md#storageclass-kubernetes) for the new Qumulo cluster and upgrades the release.
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi`, the workload namespace `acme-apps`, the existing Qumulo cluster `qumulo-a.acme.example.com` and the new one `qumulo-b.acme.example.com`.
For a first install with two Qumulo clusters, see [Serve two Qumulo clusters from one release](../storage-classes/sc3-serve-two-qumulo-clusters-from-one.md).

## When to use this page

- A release already runs and you want volumes on another Qumulo cluster, without a second release.
- You want to keep the existing classes and their volumes as they are.
- You also plan replication between the two Qumulo clusters later; see the last section.

## What to know first

- The chart refuses a class that has no `server`.
- The chart refuses a class that has no `secretName`.
- Each class therefore names its own Qumulo cluster and its own token Secret.
- The chart refuses two classes of one kind with the same name.
- The chart marks each StorageClass with `helm.sh/resource-policy: keep`, so Helm never deletes a class that you leave out of the values.
- When a StorageClass already exists, the chart fails the render if `provisioner`, `reclaimPolicy`, `volumeBindingMode` or `parameters` would change.
- Adding the new Qumulo cluster as a new class never changes an existing class, so the guard does not apply to it.
- Do not edit the `server` of an existing class to point at the new Qumulo cluster: it is a parameter, and the volumes of that class name the old one.
- Unless `rbac.clusterWideSecrets` is true, the chart renders the Roles that let the controller read Secrets one namespace at a time.
- The chart's own comment says these Roles cover each class's token Secret plus `rbac.extraSecrets`.
- verify: that a controller can read the Secret of a new class after the upgrade, because the Role is rendered from the classes.

## Before you start

- Keep the values file that you installed with, for example `values.yaml`.
- Have a base folder with an NFS export on the new Qumulo cluster, and an API token for it; see [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md) and [Export the base folder](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).
- Check that the Kubernetes cluster can reach `qumulo-b.acme.example.com` from the controller pods and the nodes.
- verify: the network path from the controller pods and from each node to the new Qumulo cluster.

## Steps

1. **Record the release as it is.**

   ```sh
   helm -n qumulo-csi list
   helm -n qumulo-csi get values qumulo-csi
   ```

   You should now see the release `qumulo-csi` as `deployed`, and the classes it holds.

2. **Create the Secret for the new Qumulo cluster.** Put the token under the key `token`.

   ```sh
   kubectl -n qumulo-csi create secret generic qumulo-b-token \
     --from-file=token=/path/to/qumulo-b-token
   ```

   You should now see the Secret `qumulo-b-token` in the `qumulo-csi` namespace.

3. **Add one class to your values file.** Leave every existing class exactly as it is.

   ```yaml
   storageClasses:
     # existing classes stay unchanged
     - name: acme-qumulo-b
       server: qumulo-b.acme.example.com
       secretName: qumulo-b-token
       basePath: /acme/b
   ```

   For every key of a class, see [StorageClass parameters](../reference/storageclass-parameters.md).
   You should now have a values file with the old classes unchanged and one new class.

4. **Render the upgrade against the live Kubernetes cluster.**

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml \
     --dry-run=server
   ```

   You should now see the manifests, with no refusal.

5. **Run the upgrade.** Use the same command without the dry run, and the same chart version unless you mean to upgrade too; see [Upgrade the driver on Kubernetes](ma1-upgrade-the-driver-on-kubernetes.md).

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.

6. **Provision a test volume from the new class.** Follow [Create a first test volume](../install/in9-create-a-first-test-volume.md) with `acme-qumulo-b` in `acme-apps`.
   You should now see the claim `Bound`.

## How to confirm it worked

- The new class exists next to the old ones.

  ```sh
  kubectl get storageclass
  ```

- The claim from step 6 is `Bound`, and its directory appears under `/acme/b` on `qumulo-b.acme.example.com`.
- verify: that the directory appears on the new Qumulo cluster only, and that the volumes of the old classes are unchanged.
- Pods of the old classes keep running; check with `kubectl -n acme-apps get pods`.

## What can go wrong

- A render that fails with `server is required` or `secretName is required` means the new class lacks that key.
- A message that a field `cannot change on an existing object` means the values changed an existing class; put the old values back, as in [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).
- A claim that stays `Pending` can mean the controller cannot read the Secret or reach the new Qumulo cluster; read the claim's events, and see [The Qumulo cluster did not answer](../fix/fx14-the-qumulo-cluster-did-not-answer.md).
- A class that names a Secret that does not exist is explained in [A StorageClass names a Secret that does not exist](../fix/fx19-a-storageclass-names-a-secret-that.md).
- For limits that are known and not fixed, see [Known issues and boundaries](../known-issues.md).

## Replication between the two Qumulo clusters, later

- Adding replication later is a separate change; this page does not start it.
- It needs one Secret that holds a token for each Qumulo cluster; see [Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md).
- It needs one replication class for each direction; see [Create one replication class per direction](../site-failure/dr3-create-one-replication-class-per-direction.md).
- Prepare the privileges on both Qumulo clusters first; see [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).

## Where to go next

- [Serve two Qumulo clusters from one release](../storage-classes/sc3-serve-two-qumulo-clusters-from-one.md)
- [Move workloads to a new class](../storage-classes/sc11-move-workloads-to-a-new-class.md)
