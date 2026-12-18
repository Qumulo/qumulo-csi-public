---
title: Chart values
description: The release-wide values, images, Qumulo connection and install-time checks of the qumulo-csi-driver Helm chart, with each key's meaning, default and limits.
type: reference
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 47/53 found; 5 link-only; 1 open
---

# Chart values

This page lists the values of the `qumulo-csi-driver` Helm chart. It is for the platform administrator who writes the values file. Keys are dotted paths, and "Default" is the value in the chart's `values.yaml`. This page holds the release-wide values, the images and the Qumulo connection; the rest are on:

- [Controller and sidecars](chart-values-controller.md)
- [Node, RBAC and tests](chart-values-node.md)
- [Classes the chart creates](chart-values-classes.md)
- [Metrics](chart-values-metrics.md)

The parameters each [StorageClass](../glossary.md#storageclass-kubernetes) entry becomes are in [StorageClass parameters](storageclass-parameters.md).

## How the chart checks values

- The schema refuses a top-level key it does not list.
- The schema requires `driverName` and `qumulo`.
- The templates add install-time checks, and a failed check stops the install with a message.
- Checks that read the live [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes) run only against a live API server, so `helm template` skips them.
- Two classes of one kind with the same name are refused.

## Release-wide

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `driverName` | The plugin name; also the provisioner of every class. | `csi.qumulo.com` | Not empty. An upgrade that changes it is refused. |
| `allowClassRemoval` | Lets an upgrade render fewer classes than the release already manages. | `false` | Off, such an upgrade is refused. |
| `requireAllowedClients` | Refuses a dedicated-export class with no `allowedClients`. | `true` | A class with `allowAnyClient`, `allowedClients` or a Kerberos flavour is not refused. |
| `fsGroupPolicy` | How Kubernetes applies a pod's `fsGroup`. | `None` | `None`, `File` or `ReadWriteOnceWithFSType`. |
| `nameOverride`, `fullnameOverride`, `commonLabels` | Name overrides, and labels added to every rendered object. | Empty. | `commonLabels` values are strings. A `commonLabels` key that the chart reserves is ignored. |

The chart reserves `helm.sh/chart` and `app.kubernetes.io/name`, `instance`, `version`, `managed-by`, `part-of` and `component`.

The chart passes `requireAllowedClients` to the controller as `-require-allowed-clients`.

With that flag true, the driver refuses CreateVolume with `InvalidArgument` for a dedicated-export class that has no `allowedClients`, no `allowAnyClient` and no Kerberos flavour.

That driver refusal covers a class made outside the chart.

The chart's notes say the refusal also covers an open class that an earlier chart rendered without the `allowAnyClient` parameter.

The chart's notes say to re-create such a class, because a StorageClass's parameters cannot be changed.

Until that is done, the upgrade is refused: adding `allowAnyClient: true` or `allowedClients` to the existing class changes its `parameters`, which the chart refuses on an existing class.
The chart's notes give the ways through: give the class a new name, delete the old class with `kubectl` once nothing uses it (its PVs are kept), or set `requireAllowedClients` to `false` for one release.

The driver's refusal message says that an open dedicated-export class gives every volume an export that any NFS client reaching the Qumulo cluster can mount, as root, from any port, with no authentication.

Setting `requireAllowedClients` to `false` turns off both the install check and the driver's refusal, for every class.

The chart's schema describes `false` as a one-release escape hatch for upgrades.

The classes the chart renders carry `helm.sh/resource-policy: keep`.

The chart's notes say a class dropped from the values stays on the cluster after an upgrade with `allowClassRemoval` set to `true`, for you to delete with kubectl.

The refusal message for a dropped class says the usual cause is a `helm upgrade` that sets values on the command line without the values file, which also resets every other value to the chart's default.

The refusal message says to re-run with your values file or with Helm's reuse of the release's earlier values.

The refusal message for a changed `driverName` says to install a second release for the new name.

The CSIDriver object is named after `driverName`.

The chart's notes say a second release fails on Helm ownership of that object unless it sets a different `driverName`.

The chart's notes say `fsGroupPolicy: File` makes the kubelet walk the whole volume applying group ownership on every mount.

The chart's notes say that walk is slow and wrong on a shared NFS tree, because other pods may hold the same export.

The chart's notes say to set `File` only if workloads depend on `fsGroup` and volumes are single-writer, with `fsGroupChangePolicy: OnRootMismatch` on the pods.

## Images

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `image.controller.repository` | [Controller image](../glossary.md#image-driver). | `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller` | Not empty. |
| `image.node.repository` | Node image. | `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node` | Not empty. |
| `image.controller.tag`, `image.node.tag` | Image tag. | Empty, which uses the chart's `appVersion`. | May end in `@sha256:<digest>`. |
| `image.controller.pullPolicy`, `image.node.pullPolicy` | Pull policy. | Empty: `IfNotPresent` for a digest or a tag with a `-`, else `Always`. | `Always`, `IfNotPresent` or `Never`. |
| `image.pullSecrets` | Pull secrets for a private mirror. | `[]` | A list of objects, each with a `name`. |

## Qumulo connection

| Key | Meaning | Default | Limits |
|---|---|---|---|
| `qumulo.apiTimeout` | Per-request timeout for the Qumulo REST API. | `10s` | A Go duration such as `10s` or `1m30s`. A zero duration is refused. |
| `qumulo.insecureSkipTlsVerify` | Skips verification of the Qumulo cluster's certificate. | `false` | Refused with `qumulo.caBundle.existingConfigMap`, and refused with `openshift.trustedCABundle` on OpenShift. |
| `qumulo.caBundle.existingConfigMap` | A ConfigMap holding a CA certificate in PEM form. | Empty. | Refused with `openshift.trustedCABundle`. Create it in the release namespace, with the key, before the install: until it exists, the controller pod waits in `ContainerCreating`. |
| `qumulo.caBundle.key` | The key in that ConfigMap, and the mounted file name. | `ca.crt` | Required when the ConfigMap is set. |

The chart's notes say a Qumulo cluster ships a self-signed certificate whose subject is CN=localhost with no subjectAltName.

The chart's notes say Go has ignored the common name since 1.15, so that certificate can never verify, whatever the controller trusts.

The chart's notes say turning verification on needs a cluster certificate whose SAN matches how the driver addresses the cluster.

The chart's notes say to install that certificate with `qq ssl_modify_certificate -c chain.pem -k cluster.key`.

The chart's notes say a private or self-signed CA also needs `qumulo.caBundle`, and a public CA needs nothing more.

The chart sets `SSL_CERT_FILE` on the controller to the mounted bundle.

The chart's notes say Go reads `SSL_CERT_FILE` in place of the image's own CA bundle.

The chart mounts the CA bundle on the controller only.

