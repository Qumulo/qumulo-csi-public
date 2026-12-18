---
title: Supported features and limits
description: What the Qumulo CSI driver v0.1.5 supports and refuses - CSI capabilities, volume modes, platform floor, protocols, architectures and the hard limits in the code, with error text.
type: reference
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 62/64 found; 1 link-only; 1 open
---

# Supported features and limits

## Which driver this page describes

- This is the driver named `csi.qumulo.com`.
- The chart installs it under that name by default.
- It is version 0.1.x.
- The chart's README has a section on migrating from the community driver `qumulo.csi.k8s.io`, so that is a separate driver.

## CSI capabilities the driver reports

Capabilities are a fixed list in the build; they do not change with configuration.

| Service | Capability | Reported | Note |
|---|---|---|---|
| Identity | Controller service | Yes | |
| Identity | Volume accessibility constraints | Yes | |
| Identity | Volume expansion | Yes, online | Online means a workload keeps running during the resize. |
| Controller | Create and delete volume | Yes | |
| Controller | Expand volume | Yes | |
| Controller | Create and delete [snapshot](../glossary.md#snapshot-qumulo-kubernetes) | Yes | |
| Controller | List snapshots | Yes | |
| Controller | Get capacity | Yes | |
| Controller | List volumes, get volume | Yes | Need the `-enable-inventory` setting on the controller. |
| Controller | Get volume health | Yes | |
| Controller | List volumes published nodes | No | |
| Controller | Publish and unpublish volume | Not implemented | The call answers `Unimplemented`. |
| Node | Get volume stats | Yes | |
| Node | Get volume health | Yes | |
| Node | Stage and unstage volume | Not implemented | Staging is not advertised. |
| Node | Expand volume | Not implemented | Growing a volume is a quota change, so the node has nothing to resize. |

## Volume capabilities and access modes

| Subject | Behaviour | Error text |
|---|---|---|
| Block volumes | Refused. | `block volumes are not supported; this driver provisions NFS mounts` |
| Any capability that is not a mount | Refused. | `only mount volume capabilities are supported` |
| Access mode left unset | Refused. | `volume access mode is required` |
| Every set access mode, including multi-node multi-writer | Accepted: the check refuses only the unset mode. | None |
| Multi-node volume on a `protocol: nfs3` class | Provisioned, with a warning in the controller log. | `createvolume: multi-node volume on an NFSv3 class has node-local locking only` (log line) |

## Expansion, snapshots and clones

| Subject | Behaviour | Error text |
|---|---|---|
| Expansion | The quota is raised and the node needs no resize. | None |
| Request at or below the current size | Returns the current size and changes nothing, so a volume is not shrunk. | None |
| Snapshot of a volume | Supported through CreateSnapshot. | None |
| Restore a snapshot into a new volume | Supported; the snapshot is the only content source. | None |
| Clone a live volume | Not supported. | `only snapshot content sources are supported; cloning a volume is not` |
| Restore on a different Qumulo cluster | Refused: a snapshot restores only on its own Qumulo cluster. | `a snapshot can only be restored on its own cluster` |
| Restore of more than 50,000 entries | Refused. Files and directories both count. | `snapshot is too large to restore` |
| Restore of more than 2 TiB | Refused. | `snapshot is too large to restore` |
| New volume smaller than the snapshot data | Refused with `OutOfRange`. | `request at least %d bytes` |

## Volume size and name

| Subject | Behaviour | Error text |
|---|---|---|
| No capacity range | Refused. | `capacity range is required` |
| Neither required nor limit bytes | Refused. | `one of them is needed` |
| Negative required bytes | Refused. | `required bytes must not be negative` |
| Required bytes above limit bytes | Refused. | `exceeds limit bytes` |
| Limit bytes only | The limit is used as the size. | None |
| Name containing `#` | Refused. | `must not contain` |
| Name containing `/` or a NUL byte | Refused. | `must be a single path element` |
| Name `.` or `..` | Refused. | `would name the class's store path or its parent` |
| Volume handle over 128 bytes | Provisioned with a warning, not refused. | None |

- The code sets no maximum volume size, no maximum name length and no limit on the number of dedicated exports.
- The driver's own comment says a `dedicated-export` volume costs one entry in the Qumulo cluster's export table per volume.
- The same comment says that table holds a handful of entries on a typical Qumulo cluster.

## Platform floor and architectures

| Subject | Value |
|---|---|
| Kubernetes | 1.35.0 or later, set by the chart's `kubeVersion`. |
| Helm | The driver's prerequisites checklist says Helm 3.13 or later. |
| Architectures | `linux/amd64` and `linux/arm64` for the release images. |

## Protocols and Kerberos

| Subject | Behaviour | Error text |
|---|---|---|
| NFS versions | `protocol` is empty, `nfs3` or `nfs4.1`. | None |
| Kerberos flavours | `krb5`, `krb5i` and `krb5p`, besides `sys`. | None |
| Kerberos on a `shared-subdirectory` class | Refused. | `requires provisioningmodel=dedicated-export` (the parameter name is lower case in the message) |
| Kerberos with `protocol: nfs3` | Refused. | `Kerberos is an NFSv4.1 feature here` |
| Kerberos mount when the keytab file at the driver's configured keytab path is missing | Refused with `FailedPrecondition`; the check is skipped when no keytab path is set. | `this node has no Kerberos keytab at` |

## StorageClass restrictions

The full parameter list is in [StorageClass parameters](storageclass-parameters.md).

| Subject | Behaviour | Error text |
|---|---|---|
| Unknown parameter | Refused. | `unknown StorageClass parameter(s)` |
| `server` containing `:` | Refused; NFS always mounts on port 2049. | `NFS is always mounted on port 2049` |
| `server` longer than 253 characters | Refused. | None |
| `adDomain` longer than 253 characters | Refused. | None |
| `allowedClients` with more than 256 entries | Refused. | None |
| `allowedClients` entry that is not an IP or CIDR | Refused: host names are not accepted. | None |
| `allowedClients` or `tenantID` on a `shared-subdirectory` class | Refused, not ignored. | `requires provisioningmodel=dedicated-export` (the parameter name is lower case in the message) |
| `dedicated-export` class with no `allowedClients`, no Kerberos and no `allowAnyClient` | Refused at CreateVolume. | `a provisioningModel: dedicated-export class with no allowedClients gives every volume an export any NFS client that reaches the array can mount` |
