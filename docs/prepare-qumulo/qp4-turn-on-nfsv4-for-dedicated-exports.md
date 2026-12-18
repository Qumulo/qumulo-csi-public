---
title: 'Turn on NFSv4 for dedicated exports'
description: Decide whether a dedicated-export class needs NFSv4 on the Qumulo cluster, turn it on, clear the exports that block it, and know which errors the driver returns when NFSv4 is off or an ancestor export exists.
type: howto
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 15/29 found; 4 link-only; 10 open
---

# Turn on NFSv4 for dedicated exports

This page is for the Qumulo storage administrator who prepares the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) for a [dedicated export](../glossary.md#dedicated-export-driver) class that mounts over NFSv4.1.
It shows when the driver needs NFSv4 on, how to turn it on, and what to clear first.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`.

## When the driver needs NFSv4

- The driver checks that NFSv4 is on only for a class whose `protocol` is `nfs4.1`.
- A class with an empty `protocol` skips this check, so the kernel negotiates the version.
- Kerberos classes need `protocol: nfs4.1`; see [Prepare Kerberos on the Qumulo side](qp6-prepare-kerberos-on-the-qumulo-side.md).
- For the values of `protocol`, see [StorageClass parameters](../reference/storageclass-parameters.md).

## What the driver checks

- The check runs when a claim is provisioned, before the driver creates anything on the Qumulo cluster.
- It reads the NFS settings of the Qumulo cluster and refuses the volume when the setting `v4_enabled` is false.
- The driver reads the NFS settings again every five minutes, so a change on the Qumulo cluster can take up to that long to take effect, with no restart.
- When the Qumulo cluster answers but the settings cannot be read, the driver logs a warning and allows the volume; when the cluster gives no answer, the driver refuses the call and the claim is retried.
- The read needs the privilege `PRIVILEGE_NFS_SETTINGS_READ`; see [Create an API token and a role with the provisioning privileges](qp1-create-an-api-token-and-a.md).

## What blocks a dedicated export once NFSv4 is on

- The Qumulo cluster refuses an export whose path sits below an existing export when NFSv4 is on [[Q7]](https://docs.qumulo.com/administrator-guide/nfs/nfsv4.1-enabling-using.html "Qumulo: Nfsv4.1 enabling using").
- Qumulo also refuses to enable NFSv4.1 while one export name is a prefix of another [[Q7]](https://docs.qumulo.com/administrator-guide/nfs/nfsv4.1-enabling-using.html "Qumulo: Nfsv4.1 enabling using").
- The driver turns the refusal of a new export into `FailedPrecondition`, which says an existing export is an ancestor of the path.
- That message names `provisioningModel=shared-subdirectory` as the safe fix.
- For why a shared export above the class's folder is a problem, see [Known issues and boundaries](../known-issues.md#a-dedicated-export-is-refused-when-an-ancestor-export-exists).

## Steps

1. **Check the exports above the class's folder.** List the exports of the Qumulo cluster and find any whose export name is a prefix of the class's `basePath`.
   For Acme, the dedicated class uses `/acme/dedicated`, so an export named `/` or `/acme` is in the way.
   You should now have a list of the exports that cover or sit above the folder.
   verify: the export list on your Qumulo cluster.

2. **Decide what happens to each export above the folder.** Qumulo's choices are to delete it, or to rename it so it is not a prefix of another export [[Q7]](https://docs.qumulo.com/administrator-guide/nfs/nfsv4.1-enabling-using.html "Qumulo: Nfsv4.1 enabling using").
   Deleting an export gives every live mount beneath it a stale file handle at once.
   verify: which mounts sit beneath each export before you change it, and that the pods are drained.

3. **Create the exports a shared-subdirectory class needs, if you have one.** A class that kept using the removed export needs its own export first; see [Export the base folder for the driver](qp3-export-the-base-folder-for-the.md).
   You should now see an export that covers each shared class's `basePath`.

4. **Turn on NFSv4.1.** Qumulo's command is `qq nfs_modify_settings --enable-v4`, and Qumulo documents enabling it only through the `qq` CLI [[Q7]](https://docs.qumulo.com/administrator-guide/nfs/nfsv4.1-enabling-using.html "Qumulo: Nfsv4.1 enabling using").
   You should now see NFSv4 enabled in the output of `qq nfs_get_settings` [[Q7]](https://docs.qumulo.com/administrator-guide/nfs/nfsv4.1-enabling-using.html "Qumulo: Nfsv4.1 enabling using").
   verify: the output of `qq nfs_get_settings` on your Qumulo cluster.

5. **Let the API token read the NFS settings.** Add `PRIVILEGE_NFS_SETTINGS_READ` to the role behind the driver's token; see [Create an API token and a role with the provisioning privileges](qp1-create-an-api-token-and-a.md).
   verify: that a class with `protocol: nfs4.1` provisions with the role as it stands.

6. **Wait for the driver to re-read the settings.** The driver can keep answering from its earlier reading for up to five minutes.
   You should now see the claim become `Bound` on the next retry.
   verify: the time from enabling NFSv4 to a bound claim on your Kubernetes cluster.

## If it goes wrong

| Situation | What the driver returns |
|---|---|
| `protocol: nfs4.1` and NFSv4 is off | `InvalidArgument`, with the text `cannot serve protocol` and the advice to enable NFSv4 on the Qumulo cluster or set `protocol` to `nfs3`. |
| An ancestor export exists | `FailedPrecondition`, with the text `An existing export is an ancestor of this path`. |
| Replication stages the peer's export and an ancestor export exists there | The driver has a `FailedPrecondition` that names the peer for this case, but it ignores an error that the Qumulo cluster reports as a conflict; see [Known issues and boundaries](../known-issues.md#a-dedicated-export-is-refused-when-an-ancestor-export-exists). |

- The ancestor refusal is final: no retry can succeed until the export table changes.
- Disabling NFSv4 again makes NFSv4.1 mounts unusable at once [[Q7]](https://docs.qumulo.com/administrator-guide/nfs/nfsv4.1-enabling-using.html "Qumulo: Nfsv4.1 enabling using").

## Where to go next

- [Export the base folder for the driver](qp3-export-the-base-folder-for-the.md)
- [Prepare Kerberos on the Qumulo side](qp6-prepare-kerberos-on-the-qumulo-side.md)
- [Choose a volume layout](../evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md)
