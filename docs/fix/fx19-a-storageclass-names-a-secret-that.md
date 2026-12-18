---
title: 'A StorageClass names a Secret that does not work'
description: Match a provisioning, expand or delete failure to a class whose Secret is missing, sits in another namespace, lacks the token key, or holds a token the Qumulo cluster rejects, and fix each.
type: troubleshooting
areas: [chart, provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 19/27 found; 7 open; 1 unchecked
---

# A StorageClass names a Secret that does not work

This page is for a platform administrator whose claims stay `Pending`, or whose expand or delete fails, because of the API-token Secret that a class names.
For the Secret layout, see [Serve two Qumulo clusters from one release](../storage-classes/sc3-serve-two-qumulo-clusters-from-one.md).
For the token and its role, see [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
For the terms, see the [glossary](../glossary.md).
The examples use the class `acme-dedicated`, the Secret `qumulo-api-token`, the claim `acme-data` in the namespace `acme-apps`, and the release namespace `qumulo-csi`.

## Symptom

- A claim stays `Pending` and its events show a failed provision.
- Or an expand or a delete fails with a message about a credential.

## How to confirm

```sh
kubectl get storageclass acme-dedicated -o yaml
kubectl -n qumulo-csi get secret qumulo-api-token -o json | jq '.data | keys'
kubectl -n acme-apps describe pvc acme-data
kubectl -n qumulo-csi logs deploy/qumulo-csi-qumulo-csi-driver-controller -c qumulo-csi-driver
```

You should now see the Secret name and namespace in the class parameters, and the key names in the Secret.

## The Secret is missing or in another namespace

- The chart refuses a class that sets no `secretName`.
- The Secret's namespace is `secretNamespace`, and the release namespace when the class sets none.
- Cause: the Secret does not exist in that namespace.
- verify: the event text that the sidecar shows for a Secret it cannot read.
- Fix: create the Secret in the namespace the class names, as in [Serve two Qumulo clusters from one release](../storage-classes/sc3-serve-two-qumulo-clusters-from-one.md).

## The Secret has no token key

- Message: `no credential for cluster`, and `keeps no fallback credential`.
- The call is refused with `InvalidArgument`.
- Cause: the Secret has no key named after the host the call dials and no key named `token`.
- Only the host the call dials is read; the class's `server` key is not used when the endpoint is another host.
- Another message, from the capacity and inventory paths, is `has neither a key named`, and it lists the keys the Secret has.
- Fix: add the token under `token`, or under a key named after the host in the message.

## A volume predates the Secret references

- Message: `A volume provisioned before those were set`, and `needs the secret references patched onto its PersistentVolume`.
- Cause: the volume was created before its class named the expand and delete Secrets.
- Fix: patch the Secret references onto the PersistentVolume.
- verify: which PersistentVolume fields carry the Secret references on your Kubernetes cluster.

## Delete or snapshot uses a different reference

- The message names `csi.storage.k8s.io/provisioner-deletion-secret-name` for a delete.
- The snapshot calls take `csi.storage.k8s.io/snapshotter-secret-name` from the VolumeSnapshotClass, not from the StorageClass.
- Fix: give the VolumeSnapshotClass its own `secretName`.

## The Qumulo cluster rejects the token

- Message: `qumulo api` and the route, then `HTTP 401`.
- The alert `QumuloCSICredentialRejected` fires when the rate of 401 answers stays above zero for five minutes.
- Cause: the token is expired, revoked or minted on another Qumulo cluster.
- Fix: mint a new token as in [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md), and update the Secret.
- verify: whether the controller reads a changed Secret on its next call or needs a restart.
