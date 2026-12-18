---
title: 'Fail over: two Kubernetes clusters'
description: Planned page. This release has no automated and no tested manual failover when each site runs its own Kubernetes cluster; this page says what the repoint tool does and does not do in that topology.
type: howto
areas: [repoint, replication]
requires: ['dr5-pre-create-the-dr-objects-with.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 21/30 found; 2 link-only; 6 open; 1 unchecked
---

# Fail over: two Kubernetes clusters

!!! note "Planned, not in this release"
    This page has no procedure to follow.

This page is for a platform administrator or on-call SRE whose two Qumulo clusters are each used by their own Kubernetes cluster.
It says where this release stops, so that you do not find out during an incident.
For the choice between one Kubernetes cluster and two, see [Choose the DR topology](../evaluate/ev7-choose-the-dr-topology-one-or.md).
For the case this release does automate, see [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md).

## What the tool does not do

- Reading live from one Kubernetes cluster, the `failover` and `failback` subcommands of the [repoint tool](../glossary.md#repoint-tool-driver) find no pairs for objects that live on two.
- On the Kubernetes cluster that holds the source PVs, they stop with an error that no mirrored volume pairs were found in the namespace.
- That error ends by telling you to run `qumulo-csi-repoint mirror` first, which does not apply here, because `mirror` has already written its objects for the other Kubernetes cluster.
- On the Kubernetes cluster where you applied what `mirror` wrote, they stop with an error that the mirrored PV names a source PV which is not in the input.
- In this topology, either error means the topology is not supported, not that you skipped a step.
- The reason is that each of them needs both sides of every pair in one namespace of one Kubernetes cluster.
- The tool's own help text says the flow for two Kubernetes clusters is not implemented.
- That flow would need two kubeconfigs and a way to say which side is promoted.
- It would also need the promote and demote to be ordered across two API servers, and a pairing by claim name across the Kubernetes clusters.
- Its first and last steps would stop pods on one Kubernetes cluster and start them on the other.
- Each run of the tool reads one Kubernetes cluster, named by the current context of one kubeconfig.
- The `-kubeconfig` flag picks which kubeconfig file a run reads.
- No flag picks a context, so one run cannot read a second Kubernetes cluster.
- With `-f`, a run reads the objects from files instead of from a Kubernetes cluster.

## What the tool does for two Kubernetes clusters

- The `mirror` subcommand can write the peer-side objects for a second Kubernetes cluster.
- On a second Kubernetes cluster the claim suffix can stay empty, so the claim keeps its name and namespace.
- The repoint tool is not published in a release; you run it from a source checkout.
- The `-pv-suffix` flag defaults to `-dr`, so the mirrored PV gets a new name unless you pass an empty suffix.
- When `-pv-suffix` and `-claim-suffix` are both empty, the tool prints a note that this is right only on a second Kubernetes cluster.
- The CSI secret references on the mirrored PV follow its volume handle, which now names the peer Qumulo cluster, so on a second Kubernetes cluster you usually have to pass `-secret-name`.
- The `-secret-namespace` flag replaces the namespace in those secret references.
- For how to write those objects, see [Pre-create the DR objects with `mirror`](dr5-pre-create-the-dr-objects-with.md#two-kubernetes-clusters).

## What you can do in this release

- No manual failover procedure for two Kubernetes clusters has been tested in this release, and this page gives none.
- verify: whether a manual sequence on two Kubernetes clusters moves the workloads to the peer Qumulo cluster with no lost writes beyond the recovery point.
- To see what the topology needs from you now, read the steps listed under [Choose the DR topology](../evaluate/ev7-choose-the-dr-topology-one-or.md), which separate what is automated from what is yours to write.
- If your sites cannot share one Kubernetes cluster, treat failover as not yet available in this release and plan for that.

## Where to go next

- [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md) lists what each subcommand reads and writes.
- [Understand what replication, recovery points and failover mean here](dr1-replication-recovery-points-failover.md)
