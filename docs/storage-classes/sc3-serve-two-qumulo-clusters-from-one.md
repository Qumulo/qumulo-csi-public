---
title: 'Serve two Qumulo clusters from one release'
description: Give each Qumulo cluster its own API-token Secret and its own StorageClass in one Helm release, upgrade, and confirm that each class provisions on its own cluster.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 17/24 found; 3 link-only; 1 open; 3 unchecked
---

# Serve two Qumulo clusters from one release

This page is for a platform administrator who wants one installation of the driver to provision volumes on two [Qumulo clusters](../glossary.md#cluster-qumulo-kubernetes).
It adds one [StorageClass](../glossary.md#storageclass-kubernetes) for each Qumulo cluster to the Helm values of an existing release.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo clusters `qumulo-a.acme.example.com` and `qumulo-b.acme.example.com`, and the Secrets `qumulo-a-token` and `qumulo-b-token`.

## What to know first

- The chart has no chart-wide Qumulo cluster address and no chart-wide token.
- Every class names its own `server` and its own `secretName`, and the chart refuses a class that lacks either.
- The controller builds a REST client for each request from the class that owns the volume.
- The sidecars pass the contents of the Secret a class names into each request for that class, so one cluster's token is not sent for another's volumes.
- One Kubernetes cluster can therefore hold classes for any number of Qumulo clusters.
- TLS verification is process-wide: `qumulo.insecureSkipTlsVerify` applies to every Qumulo cluster the release talks to.
- A custom CA bundle also serves every Qumulo cluster, and it may hold several CAs.
- Each class carries its own `basePath`, so the two classes need not share a folder layout.

## Steps

1. **Prepare each Qumulo cluster.** On each one, create the base folder and its NFS export, and create an API token with the provisioning privileges.
   Follow [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md) and [Export the base folder](../prepare-qumulo/qp3-export-the-base-folder-for-the.md) once for each Qumulo cluster.
   You should now have two tokens and two base folders, one pair on each Qumulo cluster.

2. **Create one Secret for each Qumulo cluster.** Put each token under the key `token`.

   ```sh
   kubectl -n qumulo-csi create secret generic qumulo-a-token \
     --from-file=token=/path/to/qumulo-a-token
   kubectl -n qumulo-csi create secret generic qumulo-b-token \
     --from-file=token=/path/to/qumulo-b-token
   ```

   You should now see both Secrets in the `qumulo-csi` namespace.

3. **Add one class for each Qumulo cluster to your values file.**

   ```yaml
   storageClasses:
     - name: acme-qumulo-a
       server: qumulo-a.acme.example.com
       secretName: qumulo-a-token
       basePath: /acme/a
       protocol: nfs4.1
     - name: acme-qumulo-b
       server: qumulo-b.acme.example.com
       secretName: qumulo-b-token
       basePath: /acme/b
       apiUrl: https://qumulo-b.acme.example.com:9000
       protocol: nfs3
   ```

   The class `acme-qumulo-b` sets `apiUrl` because its REST port is not the default.
   For the rules on `server` and `apiUrl`, and for the other parameters, see [StorageClass parameters](../reference/storageclass-parameters.md).
   You should now have a values file with two classes, each naming a different `server` and a different `secretName`.

4. **Check the Secret rights for classes made outside the chart.** Skip this step when every class comes from the values file.
   The controller may read exactly the Secrets that the classes in the release name.
   A Secret named only outside the chart goes in `rbac.extraSecrets`.
   A class created outside the chart needs its Secret listed there too.
   The alternative is `rbac.clusterWideSecrets: true`, which lets the controller read Secrets in every namespace.
   The namespace of each listed Secret must exist when the chart is installed.

5. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   Pass the values file every time.
   An upgrade that renders fewer classes than the release already manages is refused, unless `allowClassRemoval` is `true`.
   You should now see Helm print `STATUS: deployed`.

6. **Provision a volume from each class.** Follow [Create a first test volume](../install/in9-create-a-first-test-volume.md) once with `acme-qumulo-a` and once with `acme-qumulo-b`.
   You should now see a directory for each volume under `/acme/a` on the first Qumulo cluster and under `/acme/b` on the second.
   verify: that each volume's directory appears only on the Qumulo cluster its class names.

## If a claim stays `Pending` or a volume cannot be deleted

- Read the events of the claim.

  ```sh
  kubectl -n qumulo-csi describe pvc <claim>
  ```

- A message `no credential for cluster` means a request reached the controller without the token of that Qumulo cluster.
  Check the `secretName` of the class, and check that the Secret holds the key `token`.
- A class left out of a later upgrade stays in the Kubernetes cluster, because the chart marks classes to be kept.
  Delete it with `kubectl` once nothing uses it.

## Where to go next

- [Create a shared-subdirectory class](sc1-create-a-shared-subdirectory-class-the.md)
- [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
