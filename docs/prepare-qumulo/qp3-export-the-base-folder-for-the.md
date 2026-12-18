---
title: 'Export the base folder for the driver'
description: Create the base folder and the NFS export that covers it on the Qumulo cluster before the first shared-subdirectory volume, and know what the driver checks and which error it returns when the export is missing.
type: howto
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 24/32 found; 3 link-only; 5 open
---

# Export the base folder for the driver

This page is for the Qumulo storage administrator who prepares the Qumulo side for a StorageClass that uses the default [shared subdirectory](../glossary.md#shared-subdirectory-driver) layout.
It shows how to create the base folder and the NFS [export](../glossary.md#export-qumulo) that covers it, and what the driver does when the export is missing.
A [dedicated export](../glossary.md#dedicated-export-driver) class needs no export from you, because the driver creates one for each volume.
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`.

## What the driver needs

- Each volume of a shared-subdirectory class is a directory under the class's [`basePath`](../glossary.md#basepath-driver).
- The driver creates no export for such a class; an export that you create must already reach the volume's path.
- The chart writes `basePath` into the StorageClass as `storeRealPath`, and `exportBasePath` as `storeExportPath`.
- `exportBasePath` is the path a node mounts, and it defaults to `basePath`.
- For the full list of parameters, see [StorageClass parameters](../reference/storageclass-parameters.md).
- The base folder must already exist, because the driver does not create it.

## What the driver checks

- The check runs when a claim is provisioned, before the driver creates anything on the Qumulo cluster.
- It lists the exports of the Qumulo cluster and looks for one whose NFS path is the volume's export path or an ancestor of it.
- Paths are compared one path element at a time, so `/csi/volumes-old` does not count as under `/csi/volumes`.
- When several exports match, the one with the longest NFS path wins.
- The export must also map the volume's export path to the volume's directory, which is `basePath` plus the volume name.
- The check uses only the export's NFS path and its file system path.
- It does not read the export's host access rules or user mapping.
- A class with an `adDomain` adds that domain as one more level under both paths, and the same export covers it.
- A dedicated-export class skips the check.

## Steps

1. **Choose the base folder.** For Acme, the base folder is `/acme/k8s` and its NFS path is the same, so `exportBasePath` stays empty.
   You should now see one path decided for `basePath`.

2. **Create the base folder on the Qumulo cluster.** In the Qumulo web UI, the Create Export page offers "Create new directory if it doesn't exist" [[Q1]](https://docs.qumulo.com/administrator-guide/nfs/creating-nfs-export.html "Qumulo: Creating nfs export"), and the `qq fs_create_dir` command creates a directory by parent path and name [[Q5]](https://docs.qumulo.com/qq-cli-command-guide/fs/fs_create_dir.html "Qumulo: Fs create dir").
   You should now see the folder `/acme/k8s` in the file system.
   verify: the folder exists on the Qumulo cluster, for example in the web UI file browser.

3. **Create the NFS export.** In the web UI, open Protocols, NFS, Exports and choose Create Export; enter the file system path and the export path [[Q1]](https://docs.qumulo.com/administrator-guide/nfs/creating-nfs-export.html "Qumulo: Creating nfs export").
   The `qq nfs_create_export` command requires the export path and the file system path [[Q2]](https://docs.qumulo.com/qq-cli-command-guide/nfs/nfs_create_export.html "Qumulo: Nfs create export").
   For Acme, use `/acme/k8s` for both.
   You should now see the export in the list of exports with both paths.

4. **Set the host access rules for your nodes.** Qumulo applies the rules in the order they appear, and each rule can make the access read-only or map users [[Q1]](https://docs.qumulo.com/administrator-guide/nfs/creating-nfs-export.html "Qumulo: Creating nfs export").
   The driver does not check these rules, so they are yours to get right.
   The driver gives each new volume directory the mode `0777` unless the class sets `mountPermissions`.
   verify: that a pod running as a non-root user can write to a new volume under your export's user mapping.

5. **Let the API token read exports.** The check lists exports, which needs the `PRIVILEGE_NFS_EXPORT_READ` privilege on the role behind the driver's token.
   See [Create an API token and a role with the provisioning privileges](qp1-create-an-api-token-and-a.md).

6. **Provision a first claim from the class.** Create a PersistentVolumeClaim that names the class.
   You should now see the claim become `Bound`.
   verify: the controller log line `createvolume: volume is covered by an existing export`, which names the covering export.

## If the export is missing or wrong

| Situation | What the driver returns |
|---|---|
| No export covers the volume's path | `FailedPrecondition`, with the text `no NFS export on cluster`, the path, and the paths of the export to create. |
| An export covers the path but maps it to another directory | `FailedPrecondition`, with the text `the class's export path and filesystem path are out of step`. |
| The base folder does not exist | `FailedPrecondition`, with the text `does not exist on cluster` and `create it before provisioning volumes under it`. |

- The check also runs for a repeated create of a volume that exists, so removing the export later makes that create fail too.
- The first error message also offers `provisioningModel: dedicated-export` as the other way out.
- After you create or fix the export, Kubernetes retries the provisioning.
  verify: that the claim binds on a retry without recreating it.

## A note on NFSv4

- A dedicated-export class wants the opposite of this page when NFSv4 is enabled: no export above its base folder.
- Give the two layouts separate folder trees; see [Choose a volume layout](../evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md) and [Known issues and boundaries](../known-issues.md#a-dedicated-export-is-refused-when-an-ancestor-export-exists).

## Where to go next

- [Create an API token and a role with the provisioning privileges](qp1-create-an-api-token-and-a.md)
- [Choose a volume layout](../evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md)
