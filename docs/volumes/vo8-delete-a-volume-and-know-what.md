---
title: 'Delete a volume and know what is kept'
description: Delete a claim, read what the reclaim policy of its class removes from the Qumulo cluster, and know which snapshots, exports and directories the driver keeps or refuses to touch.
type: howto
areas: [provisioning, chart]
requires: ['vo1-request-a-volume.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 22/47 found; 4 link-only; 21 open
---

# Delete a volume and know what is kept

This page is for an application team that is about to delete a claim and must know what stays on the Qumulo cluster afterwards.
It covers the reclaim policy, what a delete removes, what it keeps, and what the driver refuses.
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data` and the namespace `acme-apps`.

## What to know first

- What happens to the data depends on the `reclaimPolicy` of the class that provisioned the claim.
- The chart renders `reclaimPolicy: Delete` on a class that does not set another value.
- A class with `reclaimPolicy: Retain` leaves the directory, its quota and its export on the Qumulo cluster when you delete the claim.
- A [PV](../glossary.md#pv-kubernetes) of a retained volume stays in the Kubernetes cluster as `Released`, and the driver is not asked to delete anything.
- With `Delete`, the driver removes the volume's [export](../glossary.md#export-qumulo), if it has its own, then its [quota](../glossary.md#quota-qumulo), then the directory tree.
- A volume in a class with `provisioningModel: shared-subdirectory` has no export of its own, so only its quota and directory are removed.
- The driver starts the directory removal as a [tree delete](../glossary.md#tree-delete-qumulo) and waits for it up to a time budget of ten seconds.
- When the tree delete is still running after that, the driver answers `Aborted`, and Kubernetes retries the delete until it finishes.
- A delete of a large volume can therefore leave the PV `Released` for a while.
- A delete that cannot run while the controller is down resumes by itself once the controller is back.
- A volume that is already gone counts as a successful delete.
- The class's snapshot policy, created from `snapshotSchedule`, is deleted with the volume.
- The driver deletes a snapshot policy only when its name is `csi-<volume>` and its source is the volume's directory.
- The driver has no code that deletes a snapshot when it deletes a volume, so a snapshot of the volume is kept.
- A [snapshot](../glossary.md#snapshot-qumulo-kubernetes) outlives the directory it was taken of, and it can be restored after the volume is deleted.
- A restore that never finished, and whose claim you delete, has its staging directory reclaimed by the delete.

## What the driver refuses to delete

- The driver refuses to delete a directory whose export is not this volume's, and it answers `FailedPrecondition`.
- The driver refuses to delete a directory that holds another volume's export.
- The driver refuses to delete a directory without an export and without a quota.
- The driver refuses while another PV in use names the same directory, or a directory below it.
- The driver refuses unless the PV being released is named after the directory, is a mirror of such a PV, or carries the annotation `csi.qumulo.com/delete-directory` with the directory's real path.
- A refused delete removes nothing, and the PV stays `Released`.
- A volume that is the source of a replication relationship is refused unless the delete Secret sets `replicationDeletePolicy` to `disable` or `disable-orphan`.
- A volume that is a replica, or is inside one, is refused whatever the policy says.
- A volume whose directory holds a replicated directory is refused whatever the policy says.
- Setting a hand-written PV to `Retain` before you delete it keeps the driver from touching the directory.

## Steps

1. **Check the reclaim policy.**

   ```sh
   kubectl -n acme-apps get pvc acme-data -o jsonpath='{.spec.volumeName}{"\n"}'
   kubectl get pv <pv> -o jsonpath='{.spec.persistentVolumeReclaimPolicy}{"\n"}'
   ```

   You should now see `Delete` or `Retain`.
   When you see `Delete`, the data goes with the claim.

2. **Keep a copy of what matters.** Take a snapshot first, as in [Copy a volume](vo7-copy-a-volume.md), if you may need the data later.

   ```sh
   kubectl -n acme-apps get volumesnapshot
   ```

   You should now see a snapshot with `READYTOUSE` at `true`.

3. **Stop the pods that use the claim.**

   ```sh
   kubectl -n acme-apps get pods -o wide
   ```

   You should now see no pod that mounts `acme-data`.
   verify: what Kubernetes does with a delete of a claim that a running pod still mounts.

4. **Delete the claim.**

   ```sh
   kubectl -n acme-apps delete pvc acme-data
   ```

   You should now see the claim gone.

5. **Watch the PV.** With `Delete`, the PV goes when the driver finishes.

   ```sh
   kubectl get pv <pv> -w
   ```

   You should now see the PV disappear.
   verify: how long the removal of a large tree takes on your Qumulo cluster.

## If the volume does not go away

- Read the events of the PV.

  ```sh
  kubectl describe pv <pv>
  ```

- A message that the delete is still in progress is `Aborted`, and the retry finishes it.
- A message that a PV in use still names the directory means another PV holds the same handle; see [Find the Qumulo directory behind a volume](vo9-find-the-qumulo-directory-behind-a.md) for how to compare handles.
- A message that the PV does not own the directory means its name differs from the directory, and the driver refuses to remove it.
- A message that the volume is the source of a replication relationship means the delete Secret does not set `replicationDeletePolicy`.
- A message about the controller's ServiceAccount means the controller could not list PVs, and the delete is retried with nothing removed.
  verify: the exact permission the controller needs on your Kubernetes cluster.

## Where to go next

- [Request a volume](vo1-request-a-volume.md)
- [Copy a volume](vo7-copy-a-volume.md)
- [Find the Qumulo directory behind a volume](vo9-find-the-qumulo-directory-behind-a.md)
- [Known issues and boundaries](../known-issues.md)
