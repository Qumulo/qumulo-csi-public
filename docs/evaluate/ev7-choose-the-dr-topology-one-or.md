---
title: 'Choose the DR topology: one or two Kubernetes clusters'
description: Decide whether the DR copy of your volumes is used from the same Kubernetes cluster or from a second one, knowing that this release automates failover only within one cluster.
type: howto
areas: [repoint, replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 12/18 found; 5 open; 1 unchecked
---

# Choose the DR topology: one or two Kubernetes clusters

Replication copies each protected volume from one Qumulo cluster to a [peer](../glossary.md#peer-driver) Qumulo cluster. Before you protect the first
volume, decide where the workloads run once they move to the copy:

- **One Kubernetes cluster, two Qumulo clusters.** The original and the DR copy of each volume are both bound in the
  same Kubernetes cluster, in the same namespace.
- **Two Kubernetes clusters, one per site.** Each site runs its own Kubernetes cluster and its own driver release, next
  to its own Qumulo cluster.

Choose the addressing first ([Choose addressing](ev8-choose-addressing-before-provisioning-dns-name.md)), and the
replication mode ([Choose a replication mode](ev9-choose-a-replication-mode-and-the.md)).

## What this release gives each topology

- The driver side works the same way in both. A [VolumeReplicationClass](../glossary.md#volumereplicationclass-csi-addons-driver) names the peer Qumulo cluster as its target, so
  on each Kubernetes cluster the class points at the other side.
- The [repoint tool](../glossary.md#repoint-tool-driver), `qumulo-csi-repoint`, is not published in a release; you run it from a source checkout.
- Its `failover` and `failback` commands work within one namespace of one Kubernetes cluster only. Failover across two Kubernetes clusters is not implemented in this release.

## Steps

1. **Decide whether the workloads must survive the loss of the Kubernetes cluster.** verify: where the Acme Kubernetes
   control plane and nodes run, and which of them survive the loss of the primary site. If the Kubernetes cluster survives, one
   Kubernetes cluster is the topology this release automates. If not, plan two Kubernetes clusters and a failover by hand (step 8). The
   tool's help text says that its specification recommends two Kubernetes clusters.

2. **Settle the addressing before the topology.** `failover` decides how to move each volume from the `server` of the
   original volume, the name or address its pods mount through. With an IP address, `failover` does not move any claim.
   Its plan lists the claims that the `switch` command must rebind. `switch` deletes each source PVC and applies a
   replacement bound to the mirrored PV. With a [DNS name](../glossary.md#dns-name-dns), such as `qumulo.acme.example.com`,
   `failover` plans a record flip.

3. **One Kubernetes cluster: install one release that serves both Qumulo clusters.** Create one VolumeReplicationClass per direction.
   One Secret can hold a token per Qumulo cluster, keyed by the host the controller dials, so one Secret serves both directions.
   For the local Qumulo cluster, when no key matches the dialled host, the controller uses the plain `token` key.
   The peer's token is read only from the key named after the peer's host, with no fallback to `token`. For the token's privileges, see
   [Add the replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).

4. **One Kubernetes cluster: build the DR-side objects before an incident.** `mirror` writes a [mirrored PV](../glossary.md#mirrored-pv-driver) and PVC for each
   PV of the driver that it reads. Without `-f`, it reads every PV of the driver in the Kubernetes cluster, protected or
   not. One PV whose replica directory the peer cannot return stops the whole run. So run it only after
   replication has created each replica on the peer. When the Kubernetes cluster also holds unprotected volumes, pass
   only the protected PVs with `-f`. Each source PV must also be bound to a claim and carry the `realPath`
   volume attribute. A re-run without `-f` also mirrors the PVs that the first run wrote, as `<pv>-dr-dr`, because it
   skips only PVs of another driver. It needs the peer's NFS host, its REST endpoint and a file holding its
   token. PV names are unique across the Kubernetes cluster, so the mirrored PV takes a suffix, `-dr` by default. Set
   `-claim-suffix` as well, because on one Kubernetes cluster the original claim still exists. Keep both sides in the same
   namespace: `failover` refuses a pair whose source claim is in another namespace. Each side needs its own
   VolumeReplication. `mirror` writes only the PV and the PVC, so you create the VolumeReplication for each mirrored
   PVC yourself. Without it, `failover` and `failback` stop with `no VolumeReplication protects PVC`, unless one group
   VolumeReplication covers the claim's StorageClass. On a class with `replicationScope: group`, one object per direction
   covers every member, and the driver refuses a per-PVC object. The applied run needs permission to create
   PersistentVolumes and PersistentVolumeClaims. For the procedure and the permissions, see
   [Pre-create the DR objects](../site-failure/dr5-pre-create-the-dr-objects-with.md).

   ```sh
   go run ./cmd/qumulo-csi-repoint mirror \
     -peer-server qumulo-west.acme.example.com \
     -peer-api-url https://qumulo-west.acme.example.com:8000 \
     -peer-token-file /secure/acme-west-token \
     -claim-suffix=-dr
   ```

   All four subcommands default to a dry run; they act only with `-dry-run=false`. In its dry run, `mirror`
   prints the manifests and writes nothing. With `-dry-run=false`, `mirror` writes the objects through its kubeconfig,
   which without `-f` is the Kubernetes cluster it read.

5. **One Kubernetes cluster: rehearse the failover plan.** Run `failover -namespace <ns>` without `-dry-run=false` and read the
   plan. Every plan opens with a header line naming the direction and namespace, followed by the note about a single Kubernetes cluster.
   The order it carries out is quiesce, promote, demote, DNS flip, then restore. Writers must stop first: a promote freezes the source, and a frozen source drops
   acknowledged appends silently. The quiesce scales the owner of every pod that mounts an affected claim to zero and
   waits until the pods are gone. A pod with no controller stops the run unless you pass `-allow-bare-pods`.
   With that flag the pod is deleted, and nothing recreates it. Without `-route53-zone-id`, the DNS step changes no
   DNS record; it prints the record for you to flip. On a failback the tool cannot derive the address to point
   the record at, so pass `-dns-target` or flip the record by hand. Even the dry run lists PVs and VolumeReplicationClasses across the
   Kubernetes cluster, and PVCs, pods, Deployments, StatefulSets, ReplicaSets and VolumeReplications in the namespace. It stops if the
   VolumeReplication CRD is not installed. The applied run also patches Deployments, StatefulSets and ReplicaSets and
   VolumeReplications. See [Rehearse a failover](../site-failure/dr7-rehearse-a-failover-dr-drill.md),
   [Fail over on one Kubernetes cluster](../site-failure/dr8-fail-over-one-kubernetes-cluster-dns.md) and
   [Fail over with DNS outside Route53](../site-failure/dr10-fail-over-with-dns-outside-route53.md).
   verify: on the Acme pair, how long each step takes.

6. **Two Kubernetes clusters: install a release on each.** On each Kubernetes cluster, the VolumeReplicationClass names the other
   site's Qumulo cluster as its target. verify: that the csi-addons controller on each Kubernetes cluster reconciles only the
   VolumeReplication objects of its own Kubernetes cluster.

7. **Two Kubernetes clusters: build the DR-side objects for the second Kubernetes cluster.** The tool
   reads the source PVs from one Kubernetes cluster per run, from the kubeconfig it is given, or from a file passed with `-f`. Leave `-claim-suffix` empty, because on a second
   Kubernetes cluster the same namespace and name are the point. `-pv-suffix` is `-dr` unless you empty it with
   `-pv-suffix=`. Set `-secret-name`: the mirrored PV's secret references
   follow the peer, so on a second Kubernetes cluster they usually have to change. The mirrored objects keep the
   source's StorageClass name unless you pass `-storage-class`. With both suffixes empty the tool prints a
   note that this is right only on a second Kubernetes cluster. Either run `mirror` against the source Kubernetes cluster as a dry run and apply the printed manifests on the DR Kubernetes cluster
   yourself. Without `-f`, `-dry-run=false` writes them to the Kubernetes cluster it read, which here is the source.
   Or save the source PVs to a file and run `mirror` with `-f`, `-kubeconfig` for the DR Kubernetes cluster and `-dry-run=false`; see
   [Pre-create the DR objects](../site-failure/dr5-pre-create-the-dr-objects-with.md#two-kubernetes-clusters).

8. **Two Kubernetes clusters: write the failover runbook by hand.** Run against either Kubernetes cluster alone, `failover` stops with an
   error. On the source Kubernetes cluster no PV carries the [mirrored-from](../glossary.md#mirrored-from-driver) annotation.
   On the DR Kubernetes cluster, with a non-empty `-pv-suffix`, the mirrored PV's source is not in the input.
   With an empty `-pv-suffix`, the mirrored PV names itself as its source, and `failover` finds no separate VolumeReplication
   for each side. So follow the same order as step 5 by hand, on the right Kubernetes cluster for each step; see
   [Fail over two Kubernetes clusters](../site-failure/dr11-fail-over-two-kubernetes-clusters.md).
   verify: on two Acme Kubernetes clusters, that stopping writers on the source Kubernetes cluster, setting the DR side's
   VolumeReplication to `primary` on the DR Kubernetes cluster, demoting the source side and flipping `qumulo.acme.example.com`
   brings the workloads up on the DR Kubernetes cluster with no lost writes.

## Planned: failover across two Kubernetes clusters in the tool

!!! note "Planned, not in this release"
    Nothing in this section is implemented in v0.1.5. It lists what the code says a
    `failover` across two Kubernetes clusters would need.

It would need two kubeconfigs and a way to say which Kubernetes cluster is promoted, an order held across two API servers, pairing
by the same claim name across Kubernetes clusters, and a quiesce on one Kubernetes cluster with a restart on the other.
