---
title: 'Chart values: classes the chart creates'
description: The values with which the qumulo-csi-driver Helm chart creates StorageClasses, snapshot classes and replication classes, with each key's meaning, default and limits.
type: reference
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 53/54 found; 1 unchecked
---

# Chart values: classes the chart creates

This page is part of the chart values reference, for the platform administrator who writes the values file. It covers `storageClasses`, `volumeSnapshotClasses` and `volumeReplicationClasses`. The release-wide values, images and Qumulo connection are in [Chart values](chart-values.md).

## Classes the chart creates

Every class carries `helm.sh/resource-policy: keep`, so Helm never deletes one.

A `volumeSnapshotClasses` entry fails the render unless `sidecars.snapshotter.enabled` is `true`, and it defaults to `false`.

A `volumeReplicationClasses` entry fails the render unless `sidecars.csiAddons.enabled` is `true`, and it defaults to `false`.

Against a live Kubernetes cluster, a `volumeSnapshotClasses` entry also fails when the cluster does not serve the `snapshot.storage.k8s.io/v1` VolumeSnapshotClass resource.

Against a live Kubernetes cluster, a `volumeReplicationClasses` entry also fails when the cluster does not serve the `replication.storage.openshift.io/v1alpha1` VolumeReplicationClass resource.

An upgrade is refused unless `allowClassRemoval` is `true` when a class the release manages is no longer rendered; the check compares class names, so renaming a class is refused too.

The chart's refusal message says that with `allowClassRemoval` set, the dropped classes are kept (`helm.sh/resource-policy: keep`), so you delete them with kubectl.

A class name used twice within one of the three lists fails the render.

The values schema sets `additionalProperties` to `false` on all three entries, so an unknown key fails the install.

An integer `tenantID` below 1 is refused by the schema, which sets a minimum of 1.

A `schedulingInterval` must be a number followed by `ns`, `us`, `ms`, `s`, `m` or `h`.

| Entry | Required | Defaults and limits |
|---|---|---|
| `storageClasses[]` | `name`, `server`, `basePath`, `secretName`. | `exportBasePath` is `basePath`. `secretNamespace` is the release namespace. `reclaimPolicy` is `Delete`, or `Retain`. `allowVolumeExpansion` is `true`. Without `mountOptions` the class gets `hard` and `timeo=600`, plus `nolock` for nfs3. `volumeBindingMode` is always `Immediate`. |
| `volumeSnapshotClasses[]` | `name`, `secretName`. | `deletionPolicy` is `Delete` or `Retain`; the default is `Delete`. `secretNamespace` is the release namespace. |
| `volumeReplicationClasses[]` | `name`, `targetServer`, `secretName`. | [`replicationMode`](../glossary.md#replication-mode-driver) is `continuous`, `policy` or `policy+continuous`; the default is `continuous`. `replicationScope` is `volume` or `group`. `schedulingInterval` defaults to `5m`. `linkSnapshotPolicy`, `allowNonEmptyTarget`, `targetBasePath` and `secretNamespace` are optional. |

A [StorageClass](../glossary.md#storageclass-kubernetes) entry refuses these values at render time.

| Entry key | Refused |
|---|---|
| `server` | A URL, a `/`, a `:`, or anything that is not a hostname or IPv4 address. |
| `apiUrl` | A `#`; a URL that is not `https://`. |
| `basePath`, `exportBasePath` | A path that is not absolute, or one with `#`. |
| `securityFlavor` | A value other than `sys`, `krb5`, `krb5i` or `krb5p`. A `krb5*` flavour without `provisioningModel: dedicated-export`, with `protocol: nfs3`, or without `node.kerberos.enabled`. |
| `tenantID`, `allowedClients` | Either one without `provisioningModel: dedicated-export`. `allowedClients` must be a list, of at most 256 entries. |
| `allowedClients` | An entry that is not an IP address or a CIDR block. |
| `provisioningModel: dedicated-export` | No `allowedClients`, unless `allowAnyClient` is `true` or `securityFlavor` starts with `krb5`. The chart checks this while `requireAllowedClients` is `true`, which is its default. |
| `protocol` | A value other than `nfs3` or `nfs4.1`. |
| `provisioningModel` | A value other than `shared-subdirectory` or `dedicated-export`. |
| `reclaimPolicy` | A value other than `Delete` or `Retain`. |
| `mountOptions` | A version pinned in an option when `protocol` is set; `lock` with `protocol: nfs3`. |
| `snapshotSchedule` | A `tz=` that is not an IANA zone name, and `tz=Local`. |
| `mountPermissions` | Anything but a 3- or 4-digit octal mode or `inherit`. |

A [VolumeReplicationClass](../glossary.md#volumereplicationclass-csi-addons-driver) entry has its own refusals.

- A `targetServer` that is not an IPv4 address needs `targetApiUrl`.
- A VolumeReplicationClass entry with no `apiUrl` of its own is refused when any StorageClass `server` is not an IPv4 address.
- `linkSnapshotPolicy` needs `replicationMode` `policy` or `policy+continuous`.
- `targetServer` must not contain `://`, `/` or `:`.
- `replicationMode` outside its three values is refused.
- `replicationScope` outside `volume` and `group` is refused.

## Optional keys

- `protocol` is `nfs3` or `nfs4.1`; when unset, the schema says the kernel negotiates the version.
- `provisioningModel` is `shared-subdirectory` or `dedicated-export`.
- `apiUrl` on a StorageClass defaults to `https://<server>:8000`, says the schema.
- `mountPermissions` defaults to `0777` in the driver.
- `isDefault` is accepted on a StorageClass and on a VolumeSnapshotClass.
- `targetApiUrl` and `apiUrl` are accepted on a VolumeReplicationClass.
- With `replicationScope` unset, the chart renders no `replicationScope` parameter.
- `allowAnyClient` lets a dedicated-export class with no `allowedClients` pass the render check.
- When `allowAnyClient` is `true` and `allowedClients` is empty, the chart also renders `allowAnyClient: "true"` into the class parameters.
- With `requireAllowedClients` set to `false`, the chart passes `-require-allowed-clients=false` to the controller, and the driver then does not refuse `CreateVolume` for an open dedicated-export class.
- Setting `allowAnyClient: true` on an existing class with empty `allowedClients` adds a parameter, which the immutability check compares with the live class.

## Changing a class on upgrade

On an upgrade against a live Kubernetes cluster, a changed `provisioner`, `reclaimPolicy`, `volumeBindingMode` or parameter of an existing StorageClass fails the release.

A changed parameter of an existing VolumeReplicationClass fails the release the same way.

The StorageClass keys rendered into its parameters include `server`, `basePath`, `exportBasePath`, `apiUrl`, `secretName`, `secretNamespace`, `protocol`, `provisioningModel`, `mountPermissions`, `tenantID`, `allowedClients`, `allowAnyClient`, `securityFlavor`, `adDomain`, `snapshotSchedule` and `allowForeignSnapshotRestore`.

The chart's message says to keep the old value, give the class a new name, or delete the old class with kubectl and upgrade again.

The chart's message says PersistentVolumes are kept when the class is deleted.

Changing `driverName` on an upgrade fails the render, because every class's provisioner would change.

The chart's message says to install a second release for the new `driverName`.
