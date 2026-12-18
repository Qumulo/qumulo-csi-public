---
title: 'Find the Qumulo directory behind a volume'
description: Go from a claim, a PV or a metric series to the directory, the export and the quota on the Qumulo cluster by reading the volume handle and the volume attributes of the PV.
type: howto
areas: [provisioning, chart, metrics]
requires: ['vo1-request-a-volume.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 25/38 found; 4 link-only; 9 open
---

# Find the Qumulo directory behind a volume

This page is for an application team, and for the Qumulo storage administrator who helps it, when a volume must be found on the Qumulo cluster.
You start from a claim, a PV or a metric series, and you end at a path that you can open in the Qumulo web interface or API.
For the terms, see the [glossary](../glossary.md).
The examples use the claim `acme-data`, the namespace `acme-apps` and the Qumulo cluster `qumulo.acme.example.com`.

## What to know first

- The driver creates one directory on the Qumulo cluster for each claim.
- The PV records where that directory is in two places: the [volume handle](../glossary.md#volume-handle-driver) and the [volume context](../glossary.md#volume-context-kubernetes-driver).
- The volume handle has the form `<server>#<apiURL>#<realPath>`.
- The `<server>` field is the address the node mounts, and the `<realPath>` field is the directory's path on the Qumulo cluster.
- The `<apiURL>` field is empty when the REST address is the default for the server.
- The volume context, which Kubernetes shows as `volumeAttributes` on the PV, holds `server`, `exportPath` and `realPath`.
- The `realPath` is the directory as the Qumulo cluster's file system names it.
- The `exportPath` is the path under which the node mounts the volume over NFS.
- The class sets `basePath` for the first path and `exportBasePath` for the second.
- When a class leaves `exportBasePath` unset, the chart uses `basePath` for both.
- The volume context carries `adDomain`, `protocol`, `securityFlavor`, `tenantID` and `allowedClients` only when the class set them.
- When the class sets `adDomain`, the directory sits one level deeper, under a folder named for the domain.
- A volume in a class with `provisioningModel: shared-subdirectory` has no export of its own, and its directory is served by the export that your administrator made on the base folder.
- A volume in a class with `provisioningModel: dedicated-export` has an export on its directory, and that export carries the description `csi.qumulo.com volume <name>`.
- The directory's name is the volume's name, which is `pvc-<uid>` for a dynamically provisioned volume.
- A PV that someone wrote by hand carries the handle and attributes of its author.

## Steps

1. **Find the PV of the claim.**

   ```sh
   kubectl -n acme-apps get pvc acme-data -o jsonpath='{.spec.volumeName}{"\n"}'
   ```

   You should now see a name of the form `pvc-<uid>`.

2. **Read the volume handle.**

   ```sh
   kubectl get pv <pv> -o jsonpath='{.spec.csi.volumeHandle}{"\n"}'
   ```

   You should now see a line such as `qumulo.acme.example.com##/k8s/volumes/pvc-<uid>`.
   The text after the last `#` is the directory on the Qumulo cluster.

3. **Read the volume attributes.**

   ```sh
   kubectl get pv <pv> -o jsonpath='{.spec.csi.volumeAttributes}{"\n"}'
   ```

   You should now see `server`, `exportPath` and `realPath`.
   The `realPath` matches the path in the handle.

4. **Open the directory on the Qumulo cluster.** Give the `realPath` to the Qumulo storage administrator, or open it in the web interface or the API.
   You should now see the volume's files, and a quota on the directory equal to the size of the claim.
   verify: where the web interface shows the quota of a directory and the export that serves it.

5. **For a dedicated export, find the export.** Look in the export list for the description `csi.qumulo.com volume <name>`, where `<name>` is the PV's name.
   You should now see an export whose file system path is the `realPath`.
   verify: where the web interface or the API shows the description of an export.

## From a metric series to the volume

- The driver's per-volume metrics carry the labels `volume_name` and `volume_id`.
- The `volume_name` label is the last element of the volume's path, which is the PV's name for a dynamically provisioned volume.
- The `volume_id` label is the first 16 hexadecimal digits of the SHA-256 of the volume handle.
- The metrics never carry the path or the address of the Qumulo cluster, so you go from the series to the volume through `volume_name`.
- To find the series for a known handle, hash it the same way; see the [metrics reference](../reference/metrics.md).

## If the directory is not where the handle says

- A message that the volume does not exist at its path means the directory named by the handle is gone.
- A delete or an expand with such a handle can be refused, as described in [Delete a volume and know what is kept](vo8-delete-a-volume-and-know-what.md).
- A handle is written once, and it keeps naming the Qumulo cluster that created the volume.
- A replica of a replicated volume lives at the same path on the other Qumulo cluster.
  verify: which Qumulo cluster the `server` of a failed-over PV points at, as in your DNS setup.

## Where to go next

- [Request a volume](vo1-request-a-volume.md)
- [Delete a volume and know what is kept](vo8-delete-a-volume-and-know-what.md)
- [Metrics reference](../reference/metrics.md)
- [How the driver works](../concepts/how-the-driver-works.md)
