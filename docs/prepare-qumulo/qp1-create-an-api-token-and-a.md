---
title: 'Create an API token and a role with the provisioning privileges'
description: Create a Qumulo role that holds the privileges the driver needs to provision volumes, assign it to a user, create that user's access token and hand the token over as a Kubernetes Secret.
type: howto
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 28/39 found; 2 link-only; 9 open
---

# Create an API token and a role with the provisioning privileges

This page is for the Qumulo storage administrator who prepares the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) for the driver.
It shows how to create a role with the provisioning privileges, assign it to a user and create the user's access token.
The five privileges that replication adds are on [Add the five replication privileges](qp2-add-the-five-replication-privileges-on.md).
For the terms, see the [glossary](../glossary.md).
For how Qumulo roles and access tokens work, see [[Q20]](https://docs.qumulo.com/administrator-guide/authorization-qumulo-core/managing-role-based-access-control-rbac.html "Qumulo: Managing role based access control rbac") and [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
The examples use the Qumulo cluster `qumulo.acme.example.com`.

## How the driver uses the token

- The driver sends its token to the Qumulo REST API as a bearer token.
- It reads the token from the Kubernetes Secret that the StorageClass names: from a key named for the host it dials, or else from the key `token`.
- It trims whitespace around the token.
- The chart renders no Secret; each class names a Secret that already exists.
- The driver keeps no fallback credential, so a request that carries no token fails.

## The provisioning privileges

Each row names the privileges the driver's calls need, and whether a role can leave them out.

| Privileges | What the driver uses them for | Can the role leave them out? |
|---|---|---|
| `PRIVILEGE_FS_ATTRIBUTES_READ`, `PRIVILEGE_FILE_FULL_ACCESS` | Creating, listing and changing the directories of volumes. | The chart README names no case. |
| `PRIVILEGE_QUOTA_READ`, `PRIVILEGE_QUOTA_WRITE` | Setting and reading each volume's quota. | The chart README names no case. |
| `PRIVILEGE_FS_DELETE_TREE_WRITE`, `PRIVILEGE_FS_DELETE_TREE_READ` | Deleting a volume's directory and following the delete. | The chart README names no case. |
| `PRIVILEGE_NFS_EXPORT_READ` | Listing exports, to find the covering export of a volume and before a delete. | No: leaving it out breaks create and delete on every class. |
| `PRIVILEGE_NFS_EXPORT_WRITE` | Creating and deleting the exports of a [dedicated export](../glossary.md#dedicated-export-driver) class, and switching a replicated volume's export between read-only and read-write. | Yes, for a class that never uses `dedicated-export` and is not named by a `VolumeReplicationClass`. |
| `PRIVILEGE_NFS_SETTINGS_READ` | Reading the NFS settings of the Qumulo cluster. | No, for a class with a Kerberos `securityFlavor`: create refuses the volume when it cannot read the settings. For `protocol: nfs4.1` or `securityFlavor: sys`, create skips the check with a warning. |
| `PRIVILEGE_REPLICATION_SOURCE_READ`, `PRIVILEGE_REPLICATION_TARGET_READ` | Reading the replication relationship tables, which delete and expand read even without replication. | No: without them no volume can be deleted or expanded. |
| `PRIVILEGE_CAPACITY_READ` | Reading the free capacity of the Qumulo cluster. | The chart README names no case. |
| `PRIVILEGE_SNAPSHOT_READ`, `PRIVILEGE_SNAPSHOT_WRITE` | Creating, listing and deleting snapshots, and restoring from one. | Yes, for a class that takes no snapshots and is not named by a `VolumeReplicationClass`. |
| `PRIVILEGE_SNAPSHOT_POLICY_READ`, `PRIVILEGE_SNAPSHOT_POLICY_WRITE` | The snapshot policy that `snapshotSchedule` creates. | Yes, for a class that never sets `snapshotSchedule`. |
| `PRIVILEGE_TENANT_READ` | Reading the Qumulo network tenants, for `tenantID` and for the multi-tenant check of a dedicated-export class. | Yes, for a class that sets no `tenantID`; a dedicated-export class then skips its multi-tenant check. |
| `PRIVILEGE_NETWORK_READ` | Checking that the `server` of a `tenantID` class is not another tenant's address. | Without it the check is skipped with a warning. |
| `PRIVILEGE_ANALYTICS_READ` | Resolving a file ID to a path, when listing snapshots and when deleting one. | No, if you delete snapshots: the delete fails with `Unavailable` without it. For listing alone, yes, at the cost of an empty `source_volume_id` in the snapshot list. |

- A role that includes every row above covers every feature except replication, which also needs the privileges on [Add the five replication privileges](qp2-add-the-five-replication-privileges-on.md).
- The built-in `Data-Administrators` role comes close, but the chart README says it lacks `PRIVILEGE_NFS_SETTINGS_READ` and `PRIVILEGE_TENANT_READ`.
- verify: the privileges of `Data-Administrators` on your Qumulo cluster against this table.

## Steps

1. **Create a user for the driver.** Qumulo advises against tokens for individual users, and against tokens for accounts with administrative privileges [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
   For Acme, the user is `csi-driver`.
   You should now see the user in the list of users of the Qumulo cluster.
   verify: how to create a local user on your Qumulo cluster; the Qumulo pages used here do not describe it.

2. **Create a role with the privileges in the table.** In the Qumulo web UI, choose Access, then Role Management, then Create Role; enter a name and a description, select the privileges and save [[Q20]](https://docs.qumulo.com/administrator-guide/authorization-qumulo-core/managing-role-based-access-control-rbac.html "Qumulo: Managing role based access control rbac").
   The qq CLI has the command `qq auth_create_role` for the same job [[Q20]](https://docs.qumulo.com/administrator-guide/authorization-qumulo-core/managing-role-based-access-control-rbac.html "Qumulo: Managing role based access control rbac").
   For Acme, the role is `csi-provisioning`.
   You should now see the role `csi-provisioning` on the Role Management page.

3. **Assign the role to the user.** On the Role Management page, choose Add Member next to the role and enter the user as the trustee [[Q20]](https://docs.qumulo.com/administrator-guide/authorization-qumulo-core/managing-role-based-access-control-rbac.html "Qumulo: Managing role based access control rbac").
   You should now see `csi-driver` listed as a member of `csi-provisioning`.

4. **Create the access token.** Run `qq auth_create_access_token csi-driver` [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
   Creating a token for another user needs the privilege `PRIVILEGE_ACCESS_TOKEN_WRITE` [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
   You should now see a JSON answer with the fields `bearer_token` and `id` [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
   Qumulo cannot show the bearer token again, so save it in a file at once [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
   A user can hold at most two tokens [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
   verify: whether a token created before the role was assigned or changed carries the new privileges, or must be created again.

5. **Hand the token over.** Send the platform administrator the bearer token through your organisation's channel for secrets.
   Also send the DNS name of the Qumulo cluster, `qumulo.acme.example.com`, and the REST endpoint if it is not on the default port.
   The default REST endpoint is `https://<server>:8000`.

6. **Create the Kubernetes Secret.** The platform administrator stores the token under the key `token`, in the namespace of the release:

   ```sh
   kubectl -n qumulo-csi create secret generic qumulo-api-token \
     --from-file=token=./qumulo.token
   ```

   You should now see the Secret `qumulo-api-token` in that namespace.

7. **Name the Secret in the StorageClass.** The chart value `secretName` names it, and `secretNamespace` defaults to the release namespace.
   See [Chart values: classes the chart creates](../reference/chart-values-classes.md).

8. **Provision a first claim to test the privileges.** Create a PersistentVolumeClaim that names the class.
   You should now see the claim become `Bound`.
   When a privilege is missing, Qumulo's `403` answer names it.
   verify: that a role with a privilege missing answers `403` and names the privilege, and that the controller log shows it.

## Rotate the token

- Qumulo recommends one token for each user, with the second slot used for rotation [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
- An expired token fails authentication [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
- The controller builds a new client for each request, so a changed Secret applies on the next request with no restart.
- To rotate, create the second token, update the Secret, then delete the first token.
- Update the key that holds the token now: a key named for the host the driver dials is read before the key `token`.

## Where to go next

- [Export the base folder for the driver](qp3-export-the-base-folder-for-the.md)
- [Add the five replication privileges](qp2-add-the-five-replication-privileges-on.md)
