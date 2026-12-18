---
title: StorageClass parameters
description: Every StorageClass parameter the driver accepts, with its default, allowed values and scope, how unknown parameters are refused, and what changing a class does to existing volumes.
type: reference
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 59/60 found; 1 open
---

# StorageClass parameters

This page lists the parameters a [StorageClass](../glossary.md#storageclass-kubernetes) for `csi.qumulo.com` may carry. It is for the platform administrator who
writes the classes. For the choice of `server`, see
[Choose addressing before provisioning](../evaluate/ev8-choose-addressing-before-provisioning-dns-name.md).

## How the driver reads parameters

- The driver checks parameters in CreateVolume, when a claim is provisioned.
- Parameter names are matched without regard to case.
- Two names that differ only by case are refused.
- Names that start with `csi.storage.k8s.io/` are skipped by this check.
- Any other name that is not in the table below is refused as unknown.
- The error for an unknown name lists the recognized names.
- Values are trimmed of surrounding whitespace.
- The values of `protocol`, `provisioningModel` and `mountPermissions` are matched in lower case.
- `server` and the two store paths are not changed to lower case.
- The driver recognizes 14 parameters.
- `server`, `storeRealPath` and `storeExportPath` are required; a class without them is refused.
- `storeRealPath` must already exist on the Qumulo cluster; the driver does not create it, and while it is missing, every CreateVolume is refused with `FailedPrecondition` and the claim stays `Pending`. With `adDomain` set, the driver does create the domain directory under it.

### Credential Secrets

- The driver's error for a missing credential names `csi.storage.k8s.io/provisioner-secret-name` and `csi.storage.k8s.io/controller-expand-secret-name` as the parameters to set on the StorageClass.
- The same error names `csi.storage.k8s.io/provisioner-deletion-secret-name` for delete.
- The chart renders the provisioner and controller-expand Secret name and namespace parameters on each class it creates.
- On CreateVolume, the driver reads from the Secret the key named for the host it dials, then the key `token`.
- A CreateVolume call that carries neither key is refused with `InvalidArgument`.

## The parameters

| Parameter | Meaning | Default | Allowed values | Applies to |
|---|---|---|---|---|
| `server` | The Qumulo host the node mounts from; also the first field of every [volume handle](../glossary.md#volume-handle-driver). | None; required. | A hostname or IPv4 address, at most 253 characters. Not a URL, no `/`, no `:`. | Both |
| `storeRealPath` | The path on the Qumulo cluster that holds the volume directories. | None; required. | An absolute path. No `.` or `..` element. No `#`. | Both |
| `storeExportPath` | The NFS export path under which the parent directory is reachable. | None; required. | An absolute path. No `.` or `..` element. No `#`. | Both |
| `protocol` | The NFS version the node mounts with. | Empty: no version option, and the kernel negotiates. | `nfs3` or `nfs4.1`. | Both |
| `provisioningModel` | Whether each volume gets its own NFS export. | `shared-subdirectory`. | `shared-subdirectory` or `dedicated-export`. | Both |
| `mountPermissions` | The mode set on a new volume directory. | `0777`. | A 3- or 4-digit octal mode, or `inherit` to keep the Qumulo cluster's default. | Both |
| `apiUrl` | The REST endpoint for this class's Qumulo cluster. | Empty: `https://<server>:8000`. | An `https://` URL with no `#`. | Both |
| `snapshotSchedule` | A [snapshot policy](../glossary.md#snapshot-policy-qumulo) attached to each volume. | None: no policy is attached. | `every=Nm`, `every=Nh`, `daily@HH:MM`, `weekly@DAY,HH:MM` or `monthly@D,HH:MM`, each with optional `keep=` and `tz=`. No `hourly` form. Timezone defaults to UTC. | Both |
| `adDomain` | A domain name inserted as one directory level under both store paths. It sets layout, not access control. | Empty: no extra level. | A domain name of at least two dot-separated labels, at most 253 characters. | Both |
| `securityFlavor` | The NFS authentication flavour for the class's volumes. | Empty, which behaves as `sys`. | `sys`, `krb5`, `krb5i` or `krb5p`, in lower case. The Kerberos flavours need `provisioningModel: dedicated-export` and not `protocol: nfs3`. | Dedicated-export for `krb5*`; any for `sys` |
| `tenantID` | The Qumulo network tenant a dedicated export belongs to, by id or name. | Empty: no tenant is sent, and a Qumulo cluster with more than one tenant refuses the class. | A positive integer, or a tenant name. | Dedicated-export only |
| `allowedClients` | The hosts allowed to mount a dedicated export. | Empty: unrestricted. | Comma-separated IP addresses and CIDR blocks, at most 256; host names are refused. | Dedicated-export only |
| `allowAnyClient` | States that a dedicated-export class with no `allowedClients` is meant to be open. | `false`. | `true` or `false`, in any case. | Dedicated-export |
| `allowForeignSnapshotRestore` | Lets a restore copy from a snapshot not named in the driver's form whose source is gone. | `false`. | `true` or `false`, in any case. | Both |

By default, a dedicated-export class with no `allowedClients`, no Kerberos flavour and no `allowAnyClient: "true"` is
refused at provisioning.
On a chart install, the chart value `requireAllowedClients` sets the controller flag `-require-allowed-clients`.
The chart passes that flag on every install, so the `REQUIRE_ALLOWED_CLIENTS` environment default does not apply to a chart install.
Setting `requireAllowedClients: false` turns the driver's refusal off.
While `requireAllowedClients` is `true`, the chart also refuses such a class at install and upgrade.
That check covers CreateVolume only; existing volumes and their exports are left alone.

`allowedClients` and `tenantID` on a `shared-subdirectory` class are refused, not ignored.

## Refusals made against the Qumulo cluster

- For a `shared-subdirectory` class, CreateVolume is refused with `FailedPrecondition` when no NFS export on the Qumulo cluster covers the volume's export path.
- The driver checks for that export and does not create it.
- The check runs before an existing volume is adopted, so a retry for a volume that exists is refused too if its export has been removed.
- CreateVolume is also refused with `FailedPrecondition` when the covering export maps the path to a different directory than the volume's real path.
- A `tenantID` name that matches no tenant is refused, and the error lists the tenants the Qumulo cluster has.
- A `tenantID` whose tenant has NFS disabled is refused.
- A `server` given as a DNS name is not checked against the tenant's addresses.
- `protocol: nfs4.1` is refused with `InvalidArgument` when the Qumulo cluster does not have NFSv4 enabled.
- A Kerberos `securityFlavor` is refused with `FailedPrecondition` when the Qumulo cluster cannot serve it.
- `securityFlavor: sys` is refused with `InvalidArgument` when the Qumulo cluster reports AUTH_SYS as disabled.
- An `allowedClients` list with an empty entry, such as a stray or doubled comma, is refused.
- A `snapshotSchedule` that gives `keep=` or `tz=` more than once is refused.
- A `snapshotSchedule` `tz=` must be an IANA zone name in its exact case; `utc` is refused.
- A `snapshotSchedule` with `tz=Local` is refused.
- The `keep=` unit must be one of months, weeks, days, hours or minutes.
- The `keep=` quantity must be below 100.

## Replication has its own class

No replication parameter is among the recognized StorageClass parameters.

The driver's replication service reads its own parameter set, which its errors call VolumeReplicationClass parameters.

## What changing a class does to existing volumes

- The chart refuses a Helm upgrade that changes `provisioner`, `reclaimPolicy`, `volumeBindingMode` or `parameters` of a class that already exists on the Kubernetes cluster.
- The chart's guard does not compare `allowVolumeExpansion` or `mountOptions`.
- Each volume's handle carries `server` and the real path as minted.
- The handle carries `apiUrl` only when it differs from the default `https://<server>:8000`.
- The PV also records `protocol`, `adDomain`, `tenantID` and `allowedClients` in its [volume context](../glossary.md#volume-context-kubernetes-driver), each only when it
  is set. It records `securityFlavor` only for a Kerberos flavour.
- NodePublishVolume reads `server` and the export path from the volume context.
- ControllerGetVolume finds its credential by matching the volume handle's endpoint to the driver's StorageClasses.
- ControllerGetVolume is refused with `FailedPrecondition` when no StorageClass of the driver names the volume's Qumulo cluster.
