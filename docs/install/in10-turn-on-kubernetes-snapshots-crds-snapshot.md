---
title: 'Turn on Kubernetes snapshots (CRDs, snapshot controller)'
description: Install the snapshot CRDs and snapshot controller on a Kubernetes cluster, turn on the driver's snapshot sidecar, declare a VolumeSnapshotClass in the chart, and take and restore a first snapshot.
type: howto
areas: [chart, provisioning]
requires: ['in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 26/40 found; 3 link-only; 11 open
---

# Turn on Kubernetes snapshots (CRDs, snapshot controller)

This page is for a platform administrator who has installed the driver with [Install with Helm](in2-install-with-helm.md) and now wants application teams to take Kubernetes snapshots.
It covers the cluster-wide pieces, the chart values, and a first snapshot and restore.
For the terms, see the [glossary](../glossary.md).
The examples use the namespace `qumulo-csi`, the Secret `qumulo-api-token`, and the claim `acme-data`.

## What to know first

- A [snapshot](../glossary.md#snapshot-qumulo-kubernetes) here is a Kubernetes VolumeSnapshot, which the driver turns into a Qumulo snapshot.
- A [snapshot policy](../glossary.md#snapshot-policy-qumulo) set by a StorageClass's `snapshotSchedule` is a different feature, and Kubernetes never sees those snapshots.
- The chart's snapshot support is off by default.
- The snapshot sidecar cannot start without the VolumeSnapshot CRDs and the cluster's snapshot controller.
- Enabling the sidecar on a Kubernetes cluster that lacks them leaves the [controller pod](../glossary.md#controller-pod-driver-kubernetes) not ready.
- A controller pod that is not ready stops provisioning too, because every container in it shares the pod.
- The CRDs and the snapshot controller are shared by every CSI driver on the Kubernetes cluster, so the chart does not install them.
- The driver keeps no fallback token, so every VolumeSnapshotClass must name a Secret.

## Steps

1. **Check whether the cluster already has the snapshot machinery.**

   ```sh
   kubectl get crd | grep snapshot
   kubectl get pods -A | grep snapshot-controller
   ```

   You should now see three snapshot CRDs and a running snapshot controller pod.
   If you do, go to step 3.

2. **Install the CRDs and the snapshot controller, once for the Kubernetes cluster.**
   Apply the three CRDs `volumesnapshotclasses`, `volumesnapshots` and `volumesnapshotcontents` from the external-snapshotter project, then its snapshot controller RBAC and deployment.
   The driver's example walkthrough uses the `release-8.2` branch of that project for all five files.
   The external-snapshotter CRDs serve `snapshot.storage.k8s.io/v1` [[K22]](https://github.com/kubernetes-csi/external-snapshotter/blob/9aea5b81a82aa262567bb4345c1caf2510d026dc/README.md "GitHub: README").
   verify: that the external-snapshotter release you install works with the chart's `csi-snapshotter` image on your Kubernetes version.

3. **Create the Secret that the snapshot class will name.**
   Use the same Secret as your StorageClass, or one for the same Qumulo cluster.
   The Secret must sit in the namespace that you give as `secretNamespace`, which is the release namespace when you leave it out.
   For how to make the token, see [Create an API token](../prepare-qumulo/qp1-create-an-api-token-and-a.md).

4. **Add the snapshot class to your values file.** The chart renders the VolumeSnapshotClass for you.

   ```yaml
   sidecars:
     snapshotter:
       enabled: true

   volumeSnapshotClasses:
     - name: acme-snapshots
       deletionPolicy: Delete
       secretName: qumulo-api-token
   ```

   An entry without `secretName` fails the render.
   A `deletionPolicy` other than `Delete` or `Retain` fails the render.
   An entry fails the render when `sidecars.snapshotter.enabled` is not `true`.
   Set `isDefault: true` on one entry to make it the Kubernetes cluster's default snapshot class.

5. **Upgrade the release.**

   ```sh
   helm upgrade qumulo-csi <chart> -n qumulo-csi --reuse-values -f snapshots-values.yaml
   ```

   You should now see a `csi-snapshotter` container in the controller pod.
   The chart's install notes then print that snapshots are enabled.
   When the chart can read the cluster's API list, it refuses to render a snapshot class if the cluster does not serve `snapshot.storage.k8s.io/v1`.
   verify: what the refusal looks like when the CRDs are missing, on your Helm version.

6. **Take a snapshot of a claim.**

   ```yaml
   apiVersion: snapshot.storage.k8s.io/v1
   kind: VolumeSnapshot
   metadata:
     name: acme-data-snap
     namespace: qumulo-csi
   spec:
     volumeSnapshotClassName: acme-snapshots
     source:
       persistentVolumeClaimName: acme-data
   ```

   ```sh
   kubectl -n qumulo-csi get volumesnapshot acme-data-snap -w
   ```

   You should now see `READYTOUSE` become `true`.
   verify: how long a snapshot takes to become ready on your Qumulo cluster.

7. **Restore the snapshot as a new claim.**

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: acme-data-restored
     namespace: qumulo-csi
   spec:
     storageClassName: qumulo-nfs
     accessModes: [ReadWriteMany]
     resources:
       requests:
         storage: 1Gi
     dataSource:
       name: acme-data-snap
       kind: VolumeSnapshot
       apiGroup: snapshot.storage.k8s.io
   ```

   You should now see the new claim `Bound` once the copy finishes.
   The claim must ask for at least the snapshot's size.

## What a restore costs

- Qumulo has no call that clones a directory tree, so a restore copies the tree file by file.
- The file bytes are copied on the Qumulo cluster and do not pass through the driver.
- A restore is refused when the snapshot holds more than 50,000 entries, counting files and directories, or more than 2 TiB.
- The driver decides that from the snapshot's own counts, before it copies anything.
- A claim smaller than the snapshot's data is refused with `OutOfRange`.
- A large restore can need several provisioning attempts, during which the claim stays `Pending`.
- Each attempt resumes where the last one stopped.
- The volume does not appear until the copy is complete, because the driver renames the finished tree into place as its last step.
- The driver skips symlinks and device nodes in a restore.
- The driver does not restore extended attributes or named streams.

## If it does not work

- A controller pod that never becomes ready after step 5 usually means the snapshot CRDs are missing. Check step 1 again.
- A snapshot that fails with no credential means the snapshot class lacks its Secret parameters. Snapshot calls carry their own Secret, and a StorageClass's Secret does not reach them.
- A restore that fails with `volumesnapshots ... is forbidden` means the controller's role lacks the snapshot rights. The chart grants them when the sidecar is on.
- Do not remove the VolumeSnapshotClass CRD while the release uses it, because Helm then cannot read the release and every upgrade fails.
- Do not change `sidecars.snapshotter.snapshotNamePrefix` on a release that has snapshots, because the driver then treats them as foreign.
- For a snapshot with a different prefix, deleting it needs `allowForeignSnapshotDelete` in the deletion Secret.

## Where to go next

- [Verify the install](in8-verify-the-install.md)
- [Chart values: controller](../reference/chart-values-controller.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
