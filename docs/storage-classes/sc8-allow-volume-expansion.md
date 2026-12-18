---
title: 'Allow volume expansion'
description: Offer a class whose volumes can grow, confirm that the Helm values allow it, grow a claim, and know what the driver does on the Qumulo cluster, including for a replicated volume.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 25/43 found; 4 link-only; 2 open; 12 unchecked
---

# Allow volume expansion

This page is for a platform administrator who wants application teams to grow their own volumes.
It sets `allowVolumeExpansion` on a [StorageClass](../glossary.md#storageclass-kubernetes) in the Helm values and shows how a team then grows a claim.
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the Secret `qumulo-api-token` and the claim `acme-data`.

## What to know first

- Growing a volume raises the [quota](../glossary.md#quota-qumulo) on the volume's directory on the Qumulo cluster.
- The driver reports that no step is needed on the node, so a running pod keeps its mount.
- The chart renders `allowVolumeExpansion: true` on a class that does not set it.
- `allowVolumeExpansion` is a field of the StorageClass, not one of its parameters.
- The chart's guard against changing an existing class covers the parameters and three other fields, and `allowVolumeExpansion` is not among them.
- A Helm upgrade can therefore turn expansion on or off for an existing class.
- A volume that is already bound can be grown once its class allows expansion.
- The chart's StorageClass names the class's Secret as the Secret for expansion, so the controller has a token when it grows a volume.
- The controller pod runs the `csi-resizer` [sidecar](../glossary.md#sidecar-kubernetes), which turns a claim edit into the driver's expand call.
- A quota is a limit and not a reservation, so growing a volume reserves no space on the Qumulo cluster.
- The driver does not shrink a volume.
- A request at or below the volume's current quota succeeds and changes nothing.
- Expansion needs the token's role to read and write quotas.
- Expansion also reads the replication relationships of the Qumulo cluster, so the role needs the replication read privileges even when you never replicate.
- For the privileges, see [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).

## Steps

1. **Check the class in your values file.** Leave `allowVolumeExpansion` out, or set it to `true`.

   ```yaml
   storageClasses:
     - name: acme-shared
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/k8s
       allowVolumeExpansion: true
   ```

   The rest of the class is as in [Create a shared-subdirectory class](sc1-create-a-shared-subdirectory-class-the.md).
   You should now have a class that allows expansion.

2. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.

3. **Confirm the class on the Kubernetes cluster.**

   ```sh
   kubectl get storageclass acme-shared -o jsonpath='{.allowVolumeExpansion}'
   ```

   You should now see `true`.

4. **Grow a claim.** Raise the request on the claim.

   ```sh
   kubectl patch pvc acme-data \
     -p '{"spec":{"resources":{"requests":{"storage":"100Gi"}}}}'
   ```

   You should now see the claim's capacity reach the new size.

   ```sh
   kubectl get pvc acme-data -o jsonpath='{.status.capacity.storage}'
   ```

   verify: how long the capacity takes to change, and that a pod using the claim keeps running without a restart.

5. **Check the quota on the Qumulo cluster.** Read the volume's path from its handle, then read the directory's quota in the Qumulo web interface or API.

   ```sh
   kubectl get pv <volume> -o jsonpath='{.spec.csi.volumeHandle}'
   ```

   You should now see the new size as the quota limit.
   verify: that the quota on the volume's directory equals the size you asked for.

## A volume protected by replication

- The driver raises the replica's quota first, and its own Qumulo cluster's quota second.
- The reason is that replication ignores the replica's quota while clients do not, so a source that grew first could not be written to the full size after a promote.
- When the replica's Qumulo cluster cannot be reached, the quota of the source stays unchanged and the expand is retried.
- The class's expand Secret must hold a token for the peer Qumulo cluster, keyed by its address, for the replica-first step.
  For the Secret, see [Create the replication secret](../site-failure/dr2-create-the-replication-secret-one-token.md).
- An expand of a stale source, whose peer has been promoted, is refused, and neither quota changes.
- A volume that is a promoted writable copy has only its own quota raised.

## If the claim does not grow

- Read the events of the claim.

  ```sh
  kubectl -n qumulo-csi describe pvc <claim>
  ```

- An edit that the API server rejects means the class has `allowVolumeExpansion` set to false; go back to step 1.
- A `FailedPrecondition` that names replication privileges means the token lacks the replication read privileges.
- A message that the peer cannot be contacted means the expand Secret lacks the peer's token.
- A message that names a promoted Qumulo cluster means the volume is a stale source; fix the failover state first, as in [Recover from a half-done failover](../site-failure/dr14-recover-from-a-half-done-failover.md).
- An `Unavailable` error means the Qumulo cluster did not answer; the sidecar retries, and nothing has changed.
- A message that the volume is gone means the directory named by the volume handle no longer exists.

## Where to go next

- [Create a shared-subdirectory class](sc1-create-a-shared-subdirectory-class-the.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
- [Plan capacity and scale](../evaluate/ev10-plan-capacity-and-scale.md)
