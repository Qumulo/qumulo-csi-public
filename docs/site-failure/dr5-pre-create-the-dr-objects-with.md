---
title: 'Pre-create the DR objects with `mirror`'
description: Write the peer-side PersistentVolume and PersistentVolumeClaim for each protected volume with the mirror subcommand of the repoint tool, before a failover needs them.
type: howto
areas: [repoint]
requires: ['dr4-protect-selected-volumes.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 60/66 found; 2 link-only; 3 open; 1 unchecked
---

# Pre-create the DR objects with `mirror`

This page is for a platform administrator who has [protected volumes](dr4-protect-selected-volumes.md) and wants the peer-side objects in place before an incident.
It shows how to run the `mirror` subcommand of the [repoint tool](../glossary.md#repoint-tool-driver), dry run first.
For what the objects are and why a failover needs them, see [Mirrored-from and the mirrored PV](../concepts/mirrored-from.md).
For every flag, see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).
For the terms, see the [glossary](../glossary.md).

## Before you start

- The repoint tool is not published in a release, as a binary or an image.
- Run it from a source checkout of the driver with `go run`.
- Each source PV that the run reads must already be protected, because the run stops at the first PV whose replica directory the [peer](../glossary.md#peer-driver) cannot return.
- Without `-f`, the run reads every PV of the driver in the Kubernetes cluster.
- One PV of the driver whose replica directory is missing stops the whole run, before any manifest is printed or any object is written.
- Each source [PV](../glossary.md#pv-kubernetes) must be bound to a claim, because the tool reserves the mirrored PV for a claim of the same namespace.
- Each source PV must carry the `realPath` volume attribute, because the tool derives the replica's path from it.
- You need the REST endpoint of the peer Qumulo cluster and a file that holds its API token.
- The token file is passed as a path, never as the token.

## What `mirror` writes

- It writes one PV and one PVC for each source PV of the driver.
- The PV name is the source PV name plus `-pv-suffix`, which is `-dr` unless you change it.
- The PVC has the source claim's namespace and its name plus `-claim-suffix`, which is empty unless you set it.
- The PV is reserved for that PVC, and the PVC names the PV.
- The PV has the reclaim policy `Retain`, whatever the source PV had.
- The PV's volume handle names the peer's server and the replica's path.
- The handle's endpoint field holds the `-peer-api-url` value, or stays empty when that value is `https://<peer-server>:8000`.
- The replica's path is the source's path unless you pass `-peer-base-path`.
- The PV's `server` volume attribute is the `-peer-server` value.
- The PV carries the volume attribute `csi.qumulo.com/replicated` set to `true`.
- The PV and the PVC both carry the annotation `csi.qumulo.com/mirrored-from`, set to the source PV's name.
- Capacity, access modes and mount options are copied from the source PV.
- The PV copies the source PV's labels.
- The PV carries the annotation `csi.qumulo.com/source-volume-handle`, set to the source PV's volume handle.
- The PV carries the annotation `csi.qumulo.com/source-server`, set to the source PV's `server` volume attribute.
- The PV can also carry the annotation `csi.qumulo.com/delete-directory`, set to the replica's path, when the source PV owned its directory through that annotation or as a mirror itself.
- The PV and the PVC take the source PV's storage class, or the `-storage-class` value when you pass it.
- The secret references are copied unless you pass `-secret-name` or `-secret-namespace`.
- The tool creates objects and never updates them; an existing PV is reported as `exists`.
- An existing PVC is reported as `exists` only when it is not terminating and is bound to the same volume; otherwise the run fails.

## What `mirror` does not write

- It does not create a `VolumeReplication` on the mirrored PVC.
- It does not enable replication or create the replica directory.
- It does not promote anything, move a workload or change a DNS record.
- It does not skip a PV that it wrote on an earlier run; it skips only PVs that another driver provisioned.
- To mirror chosen volumes only, pass only those PVs with `-f`.

## Steps

1. **Check the source PVs.** For Acme, the claims `orders-db` and `orders-files` in the namespace `acme-apps` are protected, and their PVs are the only PVs of the driver in the Kubernetes cluster.
   Read the attribute for each of their PVs:

   ```sh
   kubectl get pv <pv-name> -o jsonpath='{.spec.csi.volumeAttributes.realPath}'
   ```

   You should now see an absolute path for each PV.

2. **Put the peer's API token in a file.** For Acme, the file is `./qumulo-b.token`.
   The tool trims whitespace around the token and stops if the file is empty.
   You should now see a file that holds the token and nothing else.

3. **Plan the run.** Dry run is the default, so this writes nothing.
   Add `-claim-suffix` on one Kubernetes cluster, because the original claims still exist there.

   ```sh
   go run ./cmd/qumulo-csi-repoint mirror \
     -peer-server qumulo-b.acme.example.com \
     -peer-api-url https://qumulo-b.acme.example.com:8000 \
     -peer-token-file ./qumulo-b.token \
     -claim-suffix=-dr
   ```

   A dry run still calls the peer's REST endpoint to check each replica directory.
   Without `-f`, your Kubernetes identity needs permission to list PersistentVolumes.
   You should now see the line `# 2 volume(s) mirrored`, then one entry for each volume, then the manifests.
   You should now see the line `# dry run: nothing was written` on the error stream.

4. **Read the plan.** Each entry shows the source PV and its mirror, the source handle and the new handle, and the claim.
   You should now see, in each new handle, the peer's server and the same path as the source.
   For Acme, each new handle has the form `qumulo-b.acme.example.com##<path>`, because the endpoint is the default for that server.
   verify: that the replica path in each new handle matches the directory that exists on the peer Qumulo cluster.

5. **Apply it.** Run the same command with `-dry-run=false`.
   The tool creates each PV and then its PVC, and it does not undo a PV when a later PVC fails.
   A failed PV or PVC stops the run, so the volumes after it in the list get no PV and no PVC.
   Your Kubernetes identity needs permission to create PersistentVolumes, and to create and get PersistentVolumeClaims.
   You should now see one line for each volume, such as `# created: PV orders-db-pv-dr, PVC acme-apps/orders-db-dr created`.
   A re-run over the same source PVs reports `exists` for objects already there.

6. **Check the mirrored claims.** Read the PVs and the claims:

   ```sh
   kubectl get pv
   kubectl -n acme-apps get pvc
   ```

   You should now see the mirrored PVs and the mirrored claims.
   verify: that each mirrored PVC reaches `Bound` on its mirrored PV.

7. **Create the `VolumeReplication` for each mirrored PVC yourself.**
   The tool's `failover` and `failback` subcommands need a `VolumeReplication` on both sides of each pair, and they stop when a claim has none and no group object covers it.
   The code does not say which class and which `replicationState` the mirrored side's object starts with.
   verify: the spec of the `VolumeReplication` on a mirrored PVC before a failover, including its class and `replicationState`.

8. **Run it again after you protect another volume.**
   The tool does not keep the mirrored objects up to date.
   Pass the source PVs with `-f`, the new one included: without `-f`, the run also reads the PVs it wrote earlier as sources.
   You should now see a line for each new volume, and `exists` for each volume mirrored earlier.

## Two Kubernetes clusters

- `-claim-suffix` can stay empty on a second Kubernetes cluster, because the original claim is not there.
- Save the source PVs from the primary Kubernetes cluster to a file, and pass the file with `-f`.
- With `-f`, the tool reads the source PVs from the file and not from the Kubernetes cluster.
- A real run writes through the kubeconfig you pass with `-kubeconfig`, or through the default kubeconfig rules; point it at the second Kubernetes cluster.
- The copied secret references name the source's Secret, so pass `-secret-name` and `-secret-namespace` when the second Kubernetes cluster holds the peer's token in another Secret.
- The namespace of each claim must exist on the second Kubernetes cluster, because the tool does not create namespaces. verify: the PVC create fails when the namespace is missing.
- Instead of `-f`, you can run a dry run against the primary Kubernetes cluster and apply the printed manifests on the second Kubernetes cluster with `kubectl apply -f`.
- Do not run with `-dry-run=false` against the primary Kubernetes cluster without `-f`, because the tool then writes the objects to the Kubernetes cluster it read.
- The tool's `failover` and `failback` find no pairs across two Kubernetes clusters; see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).

## If a run fails

- `the replica directory ... is not present on the peer` means the lookup of the replica's path on the peer failed; see [Protect selected volumes](dr4-protect-selected-volumes.md).
- The text after that message gives the cause, such as a missing path or an empty token file.
- `volume handle ... is malformed` means a source PV's handle is not in the form `<server>#<apiUrl>#<path>`, which includes a handle in an earlier encoding.
- `-peer-server is required` stops the run before anything is read.
- The whole run must finish within `-timeout`, which is five minutes unless you change it.
- `-peer-api-url is required` and `-peer-token-file is required` stop the run before any PV is written.
- A PV with no claim stops the run with an error that names the PV.
- A run that finds no PV of the driver stops with an error.
- A failed run can be run again, because existing objects are reported and not changed.

## Where to go next

- [Confirm protection is working](dr6-confirm-protection-is-working.md)
- [Which failover applies to you](../decisions/which-failover-applies.md)
