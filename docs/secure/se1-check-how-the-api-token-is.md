---
title: 'Check how the API token is stored and scoped'
description: Check where the Qumulo API token lives as a Kubernetes Secret, which keys the driver reads, who may read the Secret, that the node pods hold no token, and that the Qumulo role holds only the privileges the driver needs.
type: howto
areas: [chart, provisioning]
requires: ['../prepare-qumulo/qp1-create-an-api-token-and-a.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 26/47 found; 3 link-only; 18 open
---

# Check how the API token is stored and scoped

This page is for a security reviewer who signs off on how the driver holds the token for a [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes).
It lists what to read in the Kubernetes Secret, in the Kubernetes permissions, in the pods and in the Qumulo role.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the namespace `qumulo-csi`, the release `qumulo-csi` and the Secret `qumulo-api-token`.
For how Qumulo tokens work, see [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").

## What the driver does with the token

- The driver sends the token to the Qumulo REST API as a bearer token.
- Each StorageClass must set `secretName`, and the chart refuses a class without it.
- For most calls, the driver reads the key named for the host that the call dials, and otherwise the key `token`; for the peer of a replication call it reads only a key named for the peer's host.
- A controller call that carries neither key is refused with `InvalidArgument`; the capacity and inventory reads refuse with `FailedPrecondition`.
- The driver keeps no fallback credential.
- When the capacity or inventory read finds no usable key, its error lists the names of the keys the Secret has.
- That error never carries a value.
- The driver trims whitespace, such as a trailing newline, from the value before it uses it.

## Where the driver reads the Secret

- The controller builds a new Qumulo client for each call, so it does not cache a token.
- For provisioning, deletion and expansion, the chart says that the sidecars deliver the contents of the Secret with each call.
- verify: that the provisioner and resizer sidecars read the Secret on each call, so that an edited Secret applies with no restart.
- With `sidecars.capacity.enabled`, the driver container reads the same Secrets itself.
- The value `sidecars.capacity.enabled` is `false` by default.
- The capacity check reuses one Secret read for `10` seconds.
- With `controller.inventory.enabled`, the driver reads the provisioner Secret of each class.
- The value `controller.inventory.enabled` is `false` by default.
- The node pods hold no Qumulo credential.
- The StorageClass names its Secret in the parameter `csi.storage.k8s.io/provisioner-secret-name`.
- The VolumeSnapshotClass names it in `csi.storage.k8s.io/snapshotter-secret-name`.
- The VolumeReplicationClass names it in `replication.storage.openshift.io/replication-secret-name`.

## Before you start

- Get read access to the Kubernetes cluster and to the release's values file.
- Choose a role on the Qumulo cluster that can list the roles and the privileges of the token's user; see [Create an API token and a role](../prepare-qumulo/qp1-create-an-api-token-and-a.md).

## Steps

1. **List the Secrets that the classes name.**

   ```sh
   kubectl get storageclass -o custom-columns='NAME:.metadata.name,SECRET:.parameters.csi\.storage\.k8s\.io/provisioner-secret-name,NAMESPACE:.parameters.csi\.storage\.k8s\.io/provisioner-secret-namespace'
   kubectl get volumesnapshotclass -o custom-columns='NAME:.metadata.name,SECRET:.parameters.csi\.storage\.k8s\.io/snapshotter-secret-name'
   ```

   You should now see one Secret name for each class of the driver, such as `qumulo-api-token` in `qumulo-csi`.
   For a replication class, read the same name from the `VolumeReplicationClass`; see [Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md).

2. **Check the key names in each Secret, without printing a value.**

   ```sh
   kubectl -n qumulo-csi describe secret qumulo-api-token
   ```

   You should now see the key `token`, or keys named for hosts such as `qumulo.acme.example.com`.
   verify: that `describe` prints key names and sizes and no value on your Kubernetes version.

3. **Check who may read the Secrets.**

   ```sh
   kubectl -n qumulo-csi get role qumulo-csi-qumulo-csi-driver-controller-secrets -o yaml
   ```

   By default the chart grants `get` on exactly the Secrets that the release names, one Role for each namespace.
   The value `rbac.clusterWideSecrets` is `false` by default.
   You should now see `resourceNames` that list the Secrets from step 1 and no others.
   For every verb and resource, see [Review the RBAC the driver needs](se4-review-the-rbac-the-driver-needs.md).

4. **Check that the node pods hold no Secret.**

   ```sh
   kubectl -n qumulo-csi get daemonset qumulo-csi-qumulo-csi-driver-node -o yaml | grep -n -i secret
   ```

   The chart gives the node ServiceAccount no permissions.
   The node template names `imagePullSecrets`, which hold registry credentials and not a Qumulo token.
   You should now see no `secretName` and no `secretKeyRef`, and `imagePullSecrets` only when you set `image.pullSecrets`.
   verify: the output on your Kubernetes cluster.

5. **Compare the role of the token with the privileges the driver needs.**
   List the privileges of the role that holds the token's user, and compare them with the tables in [Create an API token and a role](../prepare-qumulo/qp1-create-an-api-token-and-a.md) and [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).
   The chart README says that the driver does not need an administrator token.
   Qumulo Core names the privilege a route needs only in the 403 that it answers without it.
   You should now see no privilege beyond those tables, and none missing for the features the classes use.
   verify: the command that lists the privileges of a role on your Qumulo cluster.

6. **Check the endpoint each class dials.**

   ```sh
   kubectl get storageclass -o custom-columns='NAME:.metadata.name,SERVER:.parameters.server,APIURL:.parameters.apiUrl'
   ```

   A class with no `apiUrl` dials `https://<server>:8000`.
   The driver refuses an `apiUrl` that is not `https://`, because every call to it carries the token.
   You should now see an empty `apiUrl` or an `https://` one, with a DNS name such as `qumulo.acme.example.com`.
   For the certificate the driver then verifies, see [Turn on TLS to the Qumulo API and trust a private CA](se2-turn-on-tls-to-the-qumulo.md).

## How to confirm it worked

- Every class names a Secret, and each Secret holds a `token` key or a key per host.
- The controller may read only the Secrets that the release names.
- No node pod names a Secret for a Qumulo credential.
- The role of the token holds the privileges of the tables and no more.
- Every endpoint is `https://`.

## If something goes wrong

- A message that the Secret `is not readable by this controller` means the Secret is not on the list from step 3.
- The fix is to add it to `rbac.extraSecrets`, or to set `rbac.clusterWideSecrets` to `true`; see [Review the RBAC the driver needs](se4-review-the-rbac-the-driver-needs.md).
- The alert `QumuloCSIPrivilegeMissing` fires on a `403` from any call except resolving a file ID and measuring a snapshot's data, and the alert says that the operation's error names the privilege.
- The alert `QumuloCSICredentialRejected` fires on a `401`; see [Rotate an API token](../maintain/ma4-rotate-an-api-token.md).
- For the replication messages, see [Replication setup errors](../fix/fx22-replication-setup-errors-missing-token-key.md).
- If a class names a Secret that is missing or holds no token, see [A StorageClass names a Secret that does not work](../fix/fx19-a-storageclass-names-a-secret-that.md).

## Where to go next

- [Rotate an API token](../maintain/ma4-rotate-an-api-token.md)
- [Know what is not encrypted, and encrypt NFS with Kerberos](se3-know-what-is-not-encrypted-and.md)
