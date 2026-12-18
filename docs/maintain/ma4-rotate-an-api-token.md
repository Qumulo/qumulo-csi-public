---
title: 'Rotate an API token'
description: Replace the Qumulo API token that a Kubernetes Secret holds, without a Helm upgrade or a restart, check that the driver uses the new token, and retire the old token on the Qumulo cluster.
type: howto
areas: [provisioning, replication, chart]
requires: ['../prepare-qumulo/qp1-create-an-api-token-and-a.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 20/45 found; 3 link-only; 22 open
---

# Rotate an API token

This page is for a platform administrator, with the Qumulo storage administrator, who replaces the token that the driver uses to call a [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes).
It keeps the name of the Secret, so the chart and the classes stay as they are.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the Secret `qumulo-api-token` and the namespace `qumulo-csi`.
For how Qumulo tokens work, see [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").

## When to use this page

- A token is near its expiry.
- A token was exposed, or the person who made it left.
- The alert `QumuloCSICredentialRejected` fires, because the Qumulo cluster answers `401`.

## What to know first

- The driver sends the token as a bearer token.
- It reads the token from the key `token` of the Secret that the class names, or from a key named for the host it calls.
- The controller builds a new Qumulo client for each call, so apart from the capacity check below, the driver does not cache a token.
- The driver gives the reason: a cache keyed on the address alone would serve a stale token after a rotation.
- The capacity check reuses one Secret read for `10` seconds.
- The node pods hold no Qumulo credential, so no node pod needs a restart.
- Each class must name a Secret with `secretName`, and you update that Secret yourself.
- The controller may read only the Secrets that the release names, and the chart limits that grant by Secret name.
- The Secret name is one of the class's parameters, which cannot change on an existing class, so keep the name.
- verify: that a PV made earlier does not name the old Secret for its delete and expand calls.
- verify: that the provisioner and resizer sidecars read the Secret again on each call, so that an edited Secret applies with no restart.
- The `VolumeSnapshotClass` and the `VolumeReplicationClass` name a Secret of their own.
- A Secret that serves two Qumulo clusters, as in [Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md), holds one key for each host.
- The key of the peer is looked up by the host of the peer endpoint and by nothing else.

## Before you start

- List every Secret that holds the token: the Secret of each class, of each snapshot class and of each replication class, and each Secret in the chart value `rbac.extraSecrets`, which holds the deletion Secrets that static PVs or imported snapshots name.
- Check that you can create a token on the Qumulo cluster for the same user, which holds the same role; see [Create an API token and a role](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
- A user can hold at most two tokens, so the old token and the new token can exist together [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
- Choose a time when you can watch the controller for a few minutes.

## Steps

1. **Create the new token on the Qumulo cluster.** Do it for the user of the old token, and save it to a file at once.
   For Acme, the file is `qumulo.token.new`.
   You should now have a second token for the user, and the old token still works.
   verify: that a token created now carries the privileges of the role of its user.

2. **Update the Secret in place.** Keep the key that holds the token now: `token`, or a key named for the host the driver dials, which is read first.
   First list the keys of the Secret, then replace the value of the key that holds the token, and only that key.
   A key named for the host stays in front of `token`, so writing only a `token` key leaves the driver on the old token.

   ```sh
   kubectl -n qumulo-csi get secret qumulo-api-token -o jsonpath='{.data}'
   kubectl -n qumulo-csi patch secret qumulo-api-token --type merge \
     -p "{\"stringData\":{\"<key>\":\"$(cat ./qumulo.token.new)\"}}"
   ```

   Replace `<key>` with `token` or with the host key that the first command shows.
   You should now see `secret/qumulo-api-token patched`.
   For a replication Secret, run the patch once for the key of each host, and keep the other keys.

3. **Update every other Secret that holds the same token.** Repeat step 2 for each Secret you listed.
   You should now have no Secret that holds the old token.

4. **Make a call that needs the token.** Create a small claim on the class, as in [Create a first test volume](../install/in9-create-a-first-test-volume.md), or run the chart's tests with `tests.storageClass` set to the class; without it, the tests do not use the token.

   ```sh
   helm test qumulo-csi -n qumulo-csi
   ```

   You should now see the volume test pass, or the claim become `Bound`.
   The volume test runs only when `tests.storageClass` names a class.

5. **Check the controller for refusals.** Wait a few minutes and watch the alerts or the log.

   ```sh
   kubectl -n qumulo-csi get pods
   kubectl -n qumulo-csi logs deploy/qumulo-csi-qumulo-csi-driver-controller -c qumulo-csi-driver --since=10m
   ```

   You should now see no new `HTTP 401` or `HTTP 403` from the Qumulo cluster.
   verify: the text of a refused call in the controller log on your Kubernetes cluster.

6. **Retire the old token.** On the Qumulo cluster, delete the old token [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").
   You should now see one token left for the user.
   Do this only after step 5 shows no refusal.

## How to confirm it worked

- A new claim on each class binds, and the volume test passes.
- The alert `QumuloCSICredentialRejected` is not firing for the Qumulo cluster.
- With `metrics.enabled`, the call counter `csi_qumulo_api_requests_total` shows no growth with the label `status="401"` after the update.

## If something goes wrong

- A `401` after the update means a Secret still holds the old token, or the new token was typed with extra text; check each Secret from step 3.
- A `403` means the role of the new token lacks a privilege, and the Qumulo cluster names it in the answer.
- The alert `QumuloCSIPrivilegeMissing` fires on such a `403`.
- A message that the Secret has neither a key named for the host nor a `token` key means the update used another key name.
- For the replication messages and their fixes, see [Replication setup errors](../fix/fx22-replication-setup-errors-missing-token-key.md).
- If a StorageClass names a Secret that is missing or holds no token, see [A StorageClass names a Secret that does not work](../fix/fx19-a-storageclass-names-a-secret-that.md).
- A Secret that was deleted, or that the controller may not read, is reported as a configuration error.
- A class cannot be pointed at a new Secret in place, because its parameters cannot change; give the class a new name, as [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md) describes.
- To go back, put the old token into the Secret again, and do not delete it on the Qumulo cluster until the new token works.

## Where to go next

- [Set up alerts](../monitor/mo4-set-up-alerts.md)
- [Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md)
