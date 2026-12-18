---
title: '`qumulo-csi-repoint` finds no mirrored pairs'
description: Find why the failover or failback subcommand of the repoint tool stops with "no mirrored volume pairs found", from a dry run that never wrote the objects to a wrong namespace, driver name or Kubernetes cluster.
type: troubleshooting
areas: [repoint]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 41/42 found; 1 open
---

# `qumulo-csi-repoint` finds no mirrored pairs

This page is for a platform administrator or on-call SRE who ran `failover` or `failback` of the [repoint tool](../glossary.md#repoint-tool-driver) and got no plan.
For every flag, see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).
For what mirrored objects are, see [Mirrored-from and the mirrored PV](../concepts/mirrored-from.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- The command exits with code 1 and prints `qumulo-csi-repoint:` followed by this error.
- Error: `no mirrored volume pairs found in namespace` and the namespace, then `no PersistentVolume carries the csi.qumulo.com/mirrored-from annotation`, then `Run` `qumulo-csi-repoint mirror` `first`.
- The same error comes from a dry run, because the pairs are derived before the plan is printed.

## How the tool finds a pair

- The tool starts from each PersistentVolume that carries the annotation `csi.qumulo.com/mirrored-from`.
- It skips a PV whose CSI driver is not the `-drivername` value.
- It skips a PV whose claim is not in the `-namespace` value.
- A skipped PV does not appear in the error, so the causes below print the same message.
- A mirrored PV of the driver with no claim stops the run with `has no claimRef` instead, whatever its namespace.
- A mirrored PV whose source PV is claimed in another namespace stops the run with `is claimed in namespace` instead.
- When the tool reads the Kubernetes cluster, it lists only the PVs of the `-drivername` driver.

## Cause 1: `mirror` never wrote the objects

- `mirror` writes the mirrored PV with the annotation `csi.qumulo.com/mirrored-from`, set to the source PV's name.
- The flag `-dry-run` is `true` by default, so a `mirror` run without `-dry-run=false` writes nothing.
- Fix: run `mirror` with `-dry-run=false`, as in [Pre-create the DR objects with `mirror`](../site-failure/dr5-pre-create-the-dr-objects-with.md).
- Fix: or apply the manifests that the dry run printed with `kubectl apply -f`.
- You should now see a mirrored PV for each protected volume when you list the PVs.
- verify: that `kubectl get pv <mirrored-pv> -o yaml` shows the annotation.
- `mirror` writes only the PV and its claim, not a `VolumeReplication`.
- Once the pair is found, the run stops with `no VolumeReplication protects PVC` unless each side's claim has its own `VolumeReplication` or a group object covers it.

## Cause 2: a different namespace

- The tool derives pairs within one namespace only.
- The mirrored PV reserves a claim in the source claim's namespace.
- Fix: pass `-namespace` with the namespace of the mirrored claims.

## Cause 3: a different driver name

- `-drivername` defaults to the driver's own name, `csi.qumulo.com`.
- Fix: pass `-drivername` with the name of the driver that provisioned the PVs; leaving it out means `csi.qumulo.com`.
- Without `-f`, an empty `-drivername` keeps only PVs whose CSI driver name is empty, so it gives this error when no PV has an empty driver name.
- With `-f`, an empty `-drivername` matches mirrored PVs of every driver.

## Cause 4: the objects are on another Kubernetes cluster

- The tool pairs both sides within one namespace of one Kubernetes cluster.
- On two Kubernetes clusters it finds no pairs at all.
- On the Kubernetes cluster that holds only the source PVs, no PV carries the annotation, so the run gives this error.
- On a Kubernetes cluster that holds only the mirrored PV, the error is different: the mirrored PV names a source PV that is not in the input, and a failover needs both sides.
- Fix: `failover` and `failback` have no two-cluster mode, though `mirror` can write the second Kubernetes cluster's objects; see [Fail over two Kubernetes clusters](../site-failure/dr11-fail-over-two-kubernetes-clusters.md).

## Cause 5: `-f` does not hold the mirrored PVs

- With `-f`, the tool plans from the objects in the files and not from the Kubernetes cluster.
- Fix: put the source PVs, the mirrored PVs, the claims, the `VolumeReplication` objects and the `VolumeReplicationClass` objects in the files.
- Without the `VolumeReplicationClass` objects, a claim covered only by a group object is refused.
- With `-dry-run=false`, the tool still connects to the Kubernetes cluster and reads the pods there, even with `-f`.

## Cause 6: a mirrored PV that already existed

- `mirror` reports a PV that already exists under the mirrored name as `exists`.
- A PV that was made earlier under the mirrored name keeps the way it was made, so it may lack the annotation.
- Sign: a `mirror` run with `-dry-run=false` prints `# exists: PV` and the PV's name, and the PV lacks the annotation.
- Running `mirror` again does not fix it, because it only creates PVs and never updates them.
- Fix: remove or replace the stale PV, then run `mirror` again.
- Pass only the source PVs with `-f`, because without `-f` `mirror` also reads the PVs already under mirrored names as sources.
- verify: how to remove the stale PV safely, because its reclaim policy may be `Delete` or `Retain`.
