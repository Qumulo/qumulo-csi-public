---
title: 'Write a complete values file'
description: Assemble one Helm values file for the Qumulo CSI driver that covers the release, the images, the Qumulo connection, the controller and node, the optional features and the classes, and check it before you install.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 20/28 found; 1 link-only; 6 open; 1 unchecked
---

# Write a complete values file

This page is for a platform administrator who wants one values file to keep in version control.
The other class pages show only the `storageClasses` part; this page shows where that part fits among the other keys.
For every key, its default and its limits, see [Chart values](../reference/chart-values.md).
For every class parameter, see [StorageClass parameters](../reference/storageclass-parameters.md).
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the Secret `qumulo-api-token`, the folders `/acme/shared` and `/acme/dedicated`, and the node network `10.0.0.0/24`.

## What to know first

- A values file needs only the keys you change, because the chart carries a default for every other key.
- The chart's schema requires `driverName` and `qumulo`, and refuses a top-level key it does not list.
- Each [StorageClass](../glossary.md#storageclass-kubernetes) entry names its own `server` and `secretName`, so one release can serve several Qumulo clusters.
- Each class entry needs `name`, `server`, `basePath` and `secretName`.
- The chart has no default class, because the paths are specific to each cluster.
- A class's parameters cannot be changed after the class exists; see [Change a class safely](sc10-change-a-class-safely-knowing-what.md).
- The chart refuses an upgrade that renders fewer classes than the release already manages, unless `allowClassRemoval` is `true`.

## Steps

1. **Read the defaults.** Print the chart's own values file, and use it to look up a key.

   ```sh
   helm show values oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver --version 0.1.5
   ```


2. **Write the release-wide and image keys.** Leave the image tags empty.

   ```yaml
   # values.yaml
   driverName: csi.qumulo.com
   requireAllowedClients: true

   image:
     controller:
       tag: ""
     node:
       tag: ""
   ```

   An empty tag uses the chart's `appVersion`.
   Set `image.pullSecrets` only when you pull from a private mirror.

3. **Write the Qumulo connection.** Set the timeout, and set the CA bundle when the Qumulo cluster uses a private certificate authority.

   ```yaml
   qumulo:
     apiTimeout: 10s
     insecureSkipTlsVerify: false
     caBundle:
       existingConfigMap: acme-qumulo-ca
       key: ca.crt
   ```

   The chart refuses `insecureSkipTlsVerify: true` together with `caBundle.existingConfigMap`.

4. **Write the controller and node keys.** Set the values you need to change.

   ```yaml
   controller:
     replicaCount: 2
     logLevel: info

   node:
     logLevel: info
   ```

   Add `node.kubeletDir` only when the kubelet's root directory is not `/var/lib/kubelet`.
   verify: the kubelet root directory of your Kubernetes distribution.

5. **Turn on the optional features you want.** Snapshots and metrics are off until you set them.

   ```yaml
   sidecars:
     snapshotter:
       enabled: true

   volumeSnapshotClasses:
     - name: acme-snapshots
       secretName: qumulo-api-token

   metrics:
     enabled: true
   ```

   The snapshot entry fails the render when `sidecars.snapshotter.enabled` is not `true`.
   Enable the snapshot sidecar only after the snapshot CRDs and the snapshot controller exist; see [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md).

6. **Write the classes.** Give each class its own folder tree.

   ```yaml
   storageClasses:
     - name: acme-shared
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/shared
       protocol: nfs4.1
       allowVolumeExpansion: true
       mountOptions: [hard, "timeo=600"]
     - name: acme-dedicated
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/dedicated
       provisioningModel: dedicated-export
       protocol: nfs4.1
       allowedClients: [10.0.0.0/24]
   ```

   `server` is a host name or an IPv4 address, with no `https://` and no port.
   The default layout is shared-subdirectory, and it needs `basePath` to be reachable through an export that already exists.
   The dedicated-export layout needs `basePath` to exist and sit under no export; see [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md).
   Set `tenantID` on a dedicated-export class when the Qumulo cluster has network tenants; see [Use a Qumulo network tenant](sc4-use-a-qumulo-network-tenant.md).

7. **Render the file before you install it.** The render checks the keys against the schema.

   ```sh
   helm template qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 --namespace qumulo-csi --values values.yaml > /dev/null
   ```

   The checks that read the live Kubernetes cluster run only on install and upgrade, so a render does not run them.
   verify: that `helm template` on your Helm version reports a schema failure with the key's name.

8. **Install or upgrade with the file.** Use the same chart version and the same file each time.

   ```sh
   helm upgrade --install qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 --namespace qumulo-csi --create-namespace --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.

## If the render or the install fails

- A message that a property is not allowed means a key is misspelt or in the wrong place; the schema refuses an unknown key.
- A message about a class naming no Secret or no `server` means an entry lacks a required key.
- A message that a dedicated-export class would give every volume an open export means the class sets no `allowedClients`, no Kerberos `securityFlavor` and no `allowAnyClient`.
- A message that the upgrade renders no class the release manages means the file you passed lacks a class; pass your full file, or set `allowClassRemoval` on purpose.

## Where to go next

- [Chart values](../reference/chart-values.md)
