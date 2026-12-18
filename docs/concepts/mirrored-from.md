---
title: Mirrored-from and the mirrored PV
description: What the mirror step of the repoint tool writes on the Kubernetes side before a failover, what the mirrored-from annotation points at, why failover needs these objects in place first, and what mirroring does not do.
type: concept
areas: [repoint]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 43/60 found; 3 link-only; 14 open
---

# Mirrored-from and the mirrored PV

A replica on the peer Qumulo cluster is only a directory until Kubernetes has a PV and a PVC that point at it.
This page tells a platform administrator or on-call SRE what the mirror step writes, what the mirrored-from annotation refers to, and why to run the step before an incident.
For the other terms, see the [glossary](../glossary.md).

## What mirroring is

- Mirroring is the `mirror` subcommand of the [repoint tool](../glossary.md#repoint-tool-driver).
- It builds a [mirrored PV](../glossary.md#mirrored-pv-driver) and a PVC for each volume that is protected by replication.
- The mirrored PV points at the replica on the [peer](../glossary.md#peer-driver) instead of at the source.
- The csi-addons objects assume each Kubernetes cluster has a PV that names its own copy of the volume.
- A Qumulo replica is a directory on a different Qumulo cluster, so nothing makes that PV exist until you create it.
- The driver itself does not create it.

## What it creates

- One PV and one PVC for each source PV.
- The PV name is the source PV name plus a suffix; the reference page gives the default.
- The PVC keeps the source claim's namespace and name, plus a claim suffix if you give one.
- On one Kubernetes cluster both suffixes matter, because the original objects still exist there.
- The PV is reserved for its PVC: the PV names the claim and the claim names the PV.
- The PV's reclaim policy is Retain, whatever the source PV used.
- The volume handle names the peer's server and REST endpoint and the replica's path.
- The replica path is the source's path unless you tell the tool the peer lays out its directories differently.
- The `server` volume attribute becomes the peer's host.
- Capacity, access modes, mount options and the other volume attributes are copied from the source PV.
- The secret references are copied too, unless you give the tool a different Secret name or namespace.
- Such a Secret has to hold the token of the Qumulo cluster the handle names.

## What mirrored-from refers to

- The annotation `csi.qumulo.com/mirrored-from` is set on both the mirrored PV and the mirrored PVC.
- Its value is the name of the source PV.
- The source PV is on the original Qumulo cluster's side; the annotation does not name a Qumulo cluster, a path or a replication relationship.
- The mirrored PV also records the source's volume handle and `server` in two further annotations.
- The repoint tool reads these annotations back later.
- The failover and failback subcommands find each pair by following mirrored-from from the mirrored PV to its source.
- They refuse a mirrored PV whose source is not in the input, and two PVs that both claim the same source.
- A person can read it too, to tell which PV a mirrored PV is a copy of.

## Why you need it before a failover

- When the StorageClass `server` is a DNS name, a failover flips the DNS record and restarts the pods, and changes no Kubernetes object.
- When `server` is an IP address, a failover rebinds each PVC onto its mirrored PV and PVC.
- The tool's failover and failback subcommands work only from objects that mirroring already wrote.
- They dial no Qumulo cluster and hold no credential.
- With no mirrored pair in the namespace, they stop and tell you to run `mirror` first.
- Run `mirror` before an incident, because it is the slow path during one.
- `mirror` reads the source PVs from the Kubernetes cluster or from files, and reads each replica's file ID from the peer Qumulo cluster.
- It does not contact the source Qumulo cluster.
- The mirror step checks that the replica directory exists on the peer before it writes anything.
- It stops with an error for a volume whose replica is missing.
- The check needs the peer's REST endpoint and a token file for the peer.

## How you run it

- The subcommand prints a plan and the manifests, and changes nothing, unless you tell it to write.
- You can apply the printed manifests yourself on the Kubernetes cluster that will run the workloads.
- When you tell it to write, the tool applies the PV and PVC through the Kubernetes API.
- For every flag, see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).

## How the node treats a mirrored PV

- The mirrored PV carries the attribute `csi.qumulo.com/replicated`, set to true.
- The node plugin logs that attribute when it refuses a read-write publish of a read-only replica.
- The node refuses such a publish by testing that the mount is writable, so the refusal does not depend on the attribute.
- A pod that starts before the promote is therefore refused at mount, not left writing into a read-only copy.
- verify: a pod that mounts a mirrored PV before the promote stays in a mount error and starts once the promote completes.

## What mirroring does not do

- It does not enable replication or create a relationship; the `VolumeReplication` objects do that.
- It does not create the `VolumeReplication` objects.
- It does not promote anything or move any workload.
- It does not flip a DNS record.
- It does not keep the mirrored objects up to date; run it again after you add or change a protected volume.
- It does not read or change anything on the source Qumulo cluster.
- It does not create the replica directory; replication does that.
- It skips PVs that another driver provisioned.
- It refuses a source PV that has no claim, because there is nothing to reserve the mirror for.

## Where to go next

- [Replication](replication.md) describes the three layers the mirrored objects sit beside.
- [Failover versus failback](failover-versus-failback.md) says what happens once the mirrored pair exists.
- [Which failover applies to you](../decisions/which-failover-applies.md) picks the procedure.
- [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md) lists the flags.
