---
title: Which failover applies to you
description: Pick the failover procedure by the value of server in your StorageClass, a DNS name or an IP address.
type: decision
areas: [repoint, provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 45/45 found
---

# Which failover applies to you

Your primary site is lost and the replicas have been promoted on the [peer](../glossary.md#peer-driver) Qumulo cluster. This page tells a platform
administrator or on-call SRE which procedure moves the workloads, from one value: `server` in the [StorageClass](../glossary.md#storageclass-kubernetes) that
provisioned the volumes. For what promotion, recovery points and data loss mean, see
[Understand what replication, recovery points and failover mean here](../site-failure/dr1-replication-recovery-points-failover.md).

## Check your `server` value

```sh
kubectl get storageclass <class> -o jsonpath='{.parameters.server}'
```

| `server` is | Example | Your path |
|---|---|---|
| A [DNS name](../glossary.md#dns-name-dns) | `qumulo.acme.example.com` | [DNS name: flip the record, restart the pods](#dns-name-flip-the-record-restart-the-pods) |
| An IP address | `203.0.113.60` | [IP address: rebind each claim with pods stopped](#ip-address-rebind-each-claim-with-pods-stopped) |

The [repoint tool](../glossary.md#repoint-tool-driver) makes the same test on a different value: it reads `server` from each PV's volume attributes, not from the StorageClass.
A value that parses as an IP address is the IP case, anything else is the DNS
case. A class you edit later does not change existing volumes. Check the PVs as well:

```sh
kubectl get pv -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.csi.volumeAttributes.server}{"\n"}{end}'
```

## Why the value decides it

- The driver writes `server` into each volume's [handle](../glossary.md#volume-handle-driver), `<server>#<apiURL>#<realPath>`, when it creates the
  volume. It also writes `server` into the volume attributes, which is how the node learns where to
  mount from. Both end up in the PV's `spec.csi`.

So a name you control can be pointed at the peer, and the PV stays valid. An address cannot, so the claim has to move
to a different PV.

## DNS name: flip the record, restart the pods

Use this path when `server` is a DNS name.

- No Kubernetes object changes. You flip the record to the peer Qumulo cluster, wait one [TTL](../glossary.md#ttl-dns), and recreate the pods; the
  same PVC comes back on the same PV.
- A planned promote freezes the source. The driver's source notes record that, on the arrays it was measured on, an append to an existing file on a frozen source returned success to the application and was then dropped.
- So stop the workloads before promoting: `failover` refuses to promote while a pod still mounts an affected claim.
- If the class sets `apiUrl`, the handle still names the old Qumulo cluster's REST endpoint after the flip; without it the
  endpoint is derived from `server` and follows the name. For a protected source whose peer reports it promoted,
  expansion, snapshots and deletion are refused with nothing changed, naming two ways out: demote the old side, or
  re-point the PV with the repoint tool. When the peer cannot be reached, a deletion goes ahead only if the delete Secret sets `replicationDeletePolicy: disable-orphan`. verify: which
  operations fail on your classes.
- `qumulo-csi-repoint failover` plans only by default; pass `-dry-run=false` to act.
- `failover` finds its pairs only from mirrored PVs and PVCs that `mirror` wrote and you applied.
- Without such a pair it stops with "no mirrored volume pairs found" and tells you to run `mirror` first.
- On one Kubernetes cluster, run `mirror` with a non-empty `-claim-suffix`; otherwise both sides' VolumeReplications name the same PVC and `failover` refuses as ambiguous.
- `failover` also needs a VolumeReplication on each side and the csi-addons CRDs installed.
- `qumulo-csi-repoint failover` runs the whole sequence for one namespace: scale the pods to zero, promote, demote
  the old side, flip the record and wait one TTL in a Route53 zone you name, scale back. It works only when both sides of each pair
  live in one namespace of one Kubernetes cluster; on two Kubernetes clusters it finds no pairs. On the DR side it reports that the mirrored PV names a source PV that is not in the input. It flips the record
  itself only in a Route53 zone you name; otherwise it prints the change for you to make and does not wait.
- Outside Route53, the default run scales the pods back right after it prints the change, before you have made it.
  So stop the pods yourself and run with `-restart-pods=false`, then change the record, wait one TTL and restart the
  pods; see [Fail over with DNS outside Route53](../site-failure/dr10-fail-over-with-dns-outside-route53.md).
- By default `failover` scales the owners of the pods that mount an affected claim to zero before it promotes.
- A bare pod, one with no controller, stops the run unless you pass `-allow-bare-pods`, which deletes it; nothing recreates it.
- A pod owned by a DaemonSet, a Job or another kind of owner always stops the run.
- With `-restart-pods=false`, `failover` refuses to promote while any pod still mounts an affected claim. Stop the pods yourself.
- A demote that has not landed does not stop the run: the old array stays writable until it does.
- verify: that the run can then exit 0 with a warning that the old array is still writable.

## IP address: rebind each claim with pods stopped

The PV cannot be edited, so each claim is deleted and recreated, bound to a second PV that points at the
peer. This path is written from the code. verify: the whole IP path on a real Qumulo cluster pair, end to end.

### Before the incident

- `qumulo-csi-repoint mirror` plans only by default; it writes objects with `-dry-run=false`, or you apply the manifests it prints.
- `mirror` requires `-peer-server`, `-peer-api-url` and `-peer-token-file`.
- `mirror` fails when a replica directory is not yet present on the peer Qumulo cluster.
- Without `-f`, `mirror` reads every PV of the driver in the Kubernetes cluster, in every namespace, replicated or not. One PV whose replica directory is not on the peer, or that has no `claimRef`, stops the whole run. To mirror only the protected volumes, pass `-f` with a manifest that holds only their PVs.
- `qumulo-csi-repoint mirror` writes the peer-side [mirrored PV](../glossary.md#mirrored-pv-driver) and PVC for each protected volume. The mirrored PV differs in, among other things,
  `server`, the handle, a replicated marker, a `Retain` reclaim policy and a pre-set `claimRef`.
- Set the source PVs to `Retain`. On a real run (`-dry-run=false`), `switch` refuses while any IP-named source PV is not `Retain`, because deleting its claim
  would delete the source volume.

### During the incident: `qumulo-csi-repoint switch`

- Requires `-peer-server`, `-peer-api-url` and `-peer-token-file`, because it checks again that each replica directory
  exists on the peer Qumulo cluster.
- Re-derives the mirrored PV and PVC from its own flags, so run it with the same naming flags `mirror` used, such as `-claim-suffix` and `-pv-suffix`.
- A different `-claim-suffix` gives a replacement claim whose name does not match the existing mirrored PV's pre-set `claimRef`.
- Exits non-zero when any claim is reported NOT DONE.
- With `-f` and `-dry-run=false` it also exits non-zero, because it refuses to delete.
- Changes nothing by default. It prints the plan and the replacement PVCs; pass `-dry-run=false` to act.
- With `-dry-run=false` and without `-f`, reads the pods using each claim and deletes nothing if one still mounts a claim or the pods
  could not be read. Scale the owners to zero first.
- Deletes each source PVC, waits until it is gone, then applies its replacement. A claim that does not go is
  reported NOT DONE and its replacement is not applied.
- With `-f` (objects read from files), deletes nothing even with `-dry-run=false`, because it reads no pods; it prints the `kubectl` commands to run by hand.
- On one Kubernetes cluster, without `-f`, `switch` also takes the mirrored PVs that `mirror` wrote as source PVs, because it does not skip them; with an IP `-peer-server`, a real run would delete the mirrored claims and plan second mirrors of them. Run `switch` there with `-f` and a manifest that holds only the source PVs and their claims.

Then recreate the pods. The replacement claim is named `<source claim name><claim-suffix>`, the suffix `mirror` was given, so on one Kubernetes cluster the pods must reference that name.

## If you have both

A namespace can mix DNS-named and IP-named classes. The plan warns that you must do both: the record flip for
the DNS ones and the rebind for the IP ones. A real `switch` run (`-dry-run=false`) refuses to act while any warning
stands, so a mixed set is not switched in one run. verify: how to switch a mixed namespace in practice. `failover` does not move a claim; it tells you to run `switch` for
the IP pairs.

In a mixed namespace, `failover` still adds the IP-named pairs' claims to its plan.
It scales their pods to zero first and scales them back up afterwards, with no record flip for them.

The repoint tool is not published in any release; you run it from a source checkout.
