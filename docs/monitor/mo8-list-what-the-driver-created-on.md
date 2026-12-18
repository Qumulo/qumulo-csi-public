---
title: 'List what the driver created on each Qumulo cluster'
description: Work out which directories, exports, quotas, snapshot policies and snapshots on a Qumulo cluster belong to the driver, from the names and descriptions it writes, and trace each one back to a PV through the volume handle.
type: howto
areas: [provisioning, chart]
requires: ['../volumes/vo9-find-the-qumulo-directory-behind-a.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 24/39 found; 11 open; 4 unchecked
---

# List what the driver created on each Qumulo cluster

The steps match the objects that the driver created on a [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) to PVs.
To go the other way, from one claim to its directory, see [Find the Qumulo directory behind a volume](../volumes/vo9-find-the-qumulo-directory-behind-a.md).
For the terms, see [the glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the namespace `acme-apps` and a class with the `basePath` `/k8s/volumes`.

## What to know first

- Each PV holds a volume handle, and the last part of the handle is the path of the volume's directory.
- The driver builds the directory path, the export description and the snapshot policy name from the volume's name.
- A snapshot takes the name that the snapshot sidecar asks for, and not the volume's name.
- verify: that the volume name is `pvc-<uid>` on your Kubernetes cluster.
- A class sets the directory in which volumes are created with `basePath`, and the class's `adDomain` adds one level under it, named for the domain.
- The marker differs for each kind of object, so you need all of the rows below to find everything.

## What the driver creates

| Object | Created when | How to recognise it |
|---|---|---|
| [Directory](../glossary.md#directory-qumulo-driver) | Every volume. | Named for the volume, under `basePath`, or under `basePath` and the domain when the class sets `adDomain`. |
| [Quota](../glossary.md#quota-qumulo) | Every volume. | A quota on that directory, with a limit equal to the size of the claim. |
| [Export](../glossary.md#export-qumulo) | A volume in a class with `provisioningModel: dedicated-export`. | The description `csi.qumulo.com volume <name>`. |
| [Snapshot policy](../glossary.md#snapshot-policy-qumulo) | A volume in a class that sets `snapshotSchedule`. | The name `csi-<name>`, with the directory of the volume as its source. |
| [Snapshot](../glossary.md#snapshot-qumulo-kubernetes) | A `VolumeSnapshot` of a volume. | A name made of the snapshot ID, `_`, the prefix, a dash and the rest, which the snapshot sidecar sets to the UID of the `VolumeSnapshot`. |
| Restore staging directory | A restore from a snapshot that has not finished. | The name `.csi-restoring-<name>`, beside where the volume will be. |
| Marker snapshots | A replication step, when the replica is disabled and when it is enabled again. | A name that holds `csi-unpromoted-` or `csi-reprotect-check-`. |

- The export that the driver creates for a replica on the other Qumulo cluster carries the same description.
- When it provisions a volume of a class with `provisioningModel: shared-subdirectory`, the driver creates no export.
- One exception: when replication covers a whole shared-subdirectory class (`replicationScope: group`), the driver creates one covering export on the peer Qumulo cluster. Its path is the class's root, not a volume directory, and the name in its description is the last part of that root path, not the name of a volume.
- When no export covers the path, `CreateVolume` for a shared-subdirectory volume fails with `FailedPrecondition`.
- The snapshot prefix is `sidecars.snapshotter.snapshotNamePrefix`, which is `snapshot` by default.
- The driver adds a quota to every volume directory, but a quota on a store root is yours, and the driver does not create one.
- The driver creates a replication relationship on the Qumulo cluster for a volume that it replicates.
- For its health, see [Watch replication health and the RPO](mo5-watch-replication-health-and-the-rpo.md).
- verify: that the snapshot name on your Qumulo cluster shows the ID, then `_`, then the prefix, in the web interface and in the API.

## Steps

1. **List the PVs of the driver, with their handles.**

   ```sh
   kubectl get pv -o custom-columns='PV:.metadata.name,DRIVER:.spec.csi.driver,HANDLE:.spec.csi.volumeHandle,CLAIM:.spec.claimRef.name'
   ```

   You should now see one line for each volume, and the driver's lines carry the driver name `csi.qumulo.com`.
   A handle has the form `<server>#<apiURL>#<realPath>`, as in [Find the Qumulo directory behind a volume](../volumes/vo9-find-the-qumulo-directory-behind-a.md).

2. **Pick the volumes of one Qumulo cluster.**
   Keep the lines whose handle starts with any `server` value that your classes use for that Qumulo cluster, such as `qumulo.acme.example.com`.
   Two classes can reach one Qumulo cluster through different `server` values, such as a DNS name and an address, and their handles then start differently.
   Also keep the lines whose handle holds any `apiUrl` that your classes use for it.
   The text after the last `#` is the path of each directory.
   You should now have the list of directories that Kubernetes knows about on that Qumulo cluster.

3. **List the directories on the Qumulo cluster.**
   List the children of each `basePath` that your classes use, and of each domain folder under it.
   You should now see a directory for each PV, named for its volume.

4. **Find directories with no PV.**
   Compare the two lists.
   A directory with no PV may be a volume that was kept on purpose, as described in [Delete a volume and know what is kept](../volumes/vo8-delete-a-volume-and-know-what.md), or a leftover.
   It may also belong to another Kubernetes cluster that shares the Qumulo cluster and the store root, such as a DR cluster.
   On the peer Qumulo cluster of a replication, a directory with no PV in this Kubernetes cluster may be a replica.
   Check the other Kubernetes clusters and the replication relationships before you remove anything.
   You should now have the directories to ask about.

5. **List the exports of the driver.**
   Look in the export list for the description `csi.qumulo.com volume <name>`.
   You should now see one export for each volume of a `dedicated-export` class, each with the volume's directory as its path.
   On the peer of a group replication, you also see the covering export at the class's root; every replicated volume of the class mounts through it, so keep it although no PV has its name.
   Any other export with no PV may be a leftover.
   The delete of a volume stops when an export on the directory has another description.
   verify: where the web interface or the API shows the description of an export.

6. **List the snapshot policies of the driver.**
   Look in the snapshot policies for names that start with `csi-`.
   You should now see one policy for each volume whose class set `snapshotSchedule`.
   When the driver deletes a volume, it leaves alone a policy that has the volume's `csi-<name>` but another source directory.
   verify: that policies on your Qumulo cluster list their source directory, in the web interface or the API.

7. **List the snapshots.**
   Look for snapshot names with the prefix and the dash after the ID and `_`.
   Match each one to a `VolumeSnapshot` by its UID, not by its name.

   ```sh
   kubectl get volumesnapshot -A -o custom-columns='NAME:.metadata.name,UID:.metadata.uid'
   ```

   You should now see the snapshots of the driver's `VolumeSnapshot` objects.
   verify: how the snapshots that a snapshot policy takes are named, on your Qumulo cluster.

8. **Look for staging directories.**
   Look for `.csi-restoring-` names in each store root.
   You should now see none, unless a restore is running or its claim was deleted partway.
   With `metrics.enabled`, the driver exports `csi_qumulo_restore_staging_directories_total`, which counts them by `cluster` and `state`, as listed in [Metrics](../reference/metrics.md).

## Matching a metric series

- The per-volume series carry `volume_name` and `volume_id`, and the cluster series carry `cluster`.
- The driver sets the `cluster` label from the host of the Qumulo client's base URL, with the port when the URL has one.
- The REST address is the class's `apiUrl` when it is set, and otherwise `https://<server>:8000`.

## Where to go next

- [Find the Qumulo directory behind a volume](../volumes/vo9-find-the-qumulo-directory-behind-a.md)
- [Delete a volume and know what is kept](../volumes/vo8-delete-a-volume-and-know-what.md)
- [Metrics](../reference/metrics.md)
