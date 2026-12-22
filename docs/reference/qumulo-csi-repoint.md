---
title: qumulo-csi-repoint command
description: The subcommands, flags, objects read and written, refusals and exit codes of the qumulo-csi-repoint operator command, which builds and switches to the DR-side objects for one Kubernetes cluster.
type: reference
areas: [repoint]
requires: []
---

# qumulo-csi-repoint command

`qumulo-csi-repoint` is an operator command for volumes protected by [Qumulo replication](../glossary.md#replication-qumulo-csi-addons). It is separate from the driver, and it is not an image: it is an operator-run CLI, meant to run under your own kubeconfig, never a ServiceAccount a chart creates.

## Get the tool

`qumulo-csi-repoint` ships as a signed binary attached to each `v<VERSION>` [GitHub Release](https://github.com/Qumulo/qumulo-csi-public/releases) of this repository, for `linux/amd64`, `linux/arm64`, `darwin/amd64` and `darwin/arm64`. Download the binary for your platform and its `SHA256SUMS`, check the checksum, and verify the signature before you run it:

```sh
curl -LO https://github.com/Qumulo/qumulo-csi-public/releases/download/v<VERSION>/qumulo-csi-repoint-<VERSION>-linux-amd64
curl -LO https://github.com/Qumulo/qumulo-csi-public/releases/download/v<VERSION>/SHA256SUMS

sha256sum --check <(grep linux-amd64 SHA256SUMS)

# Confirms this exact repository's release workflow built it -- the gh CLI's
# own attestation check, the same one that verifies the driver's images.
gh attestation verify SHA256SUMS --owner Qumulo --repo Qumulo/qumulo-csi-public

chmod +x qumulo-csi-repoint-<VERSION>-linux-amd64
```

Every command on this page assumes the binary is on your `PATH` as `qumulo-csi-repoint`.

## Subcommands

| Subcommand | What it does | Needs the peer Qumulo cluster |
|---|---|---|
| `mirror` | Builds the DR-side PersistentVolume and PersistentVolumeClaim for each protected volume, and writes them with `-dry-run=false`. | Yes |
| `switch` | Plans the move onto the promoted copy. With `-dry-run=false` and an IP-named `server`, and once its refusal checks pass, it deletes each source claim and applies the replacement for each claim that went. | Yes |
| `failover` | Promotes the DR side of every mirrored pair in one namespace, then demotes the old side. | No |
| `failback` | The same steps in the other direction: it promotes the original and demotes the mirror. | No |
| `help`, `version` | `help` prints usage to stderr and `version` prints the command name, version and commit. Neither is an error. | No |

## Flags for every subcommand

| Flag | Meaning | Default | Required |
|---|---|---|---|
| `-f` | Reads PersistentVolumes, PersistentVolumeClaims and, for `failover` and `failback`, VolumeReplications from a YAML or JSON file instead of the Kubernetes cluster. `-` means stdin. The files may also hold VolumeReplicationClasses, Pods, Deployments, StatefulSets and ReplicaSets. Any other kind fails the run. For `failover` and `failback`, a claim with no VolumeReplication of its own is matched to a group object only through the VolumeReplicationClasses in the input; without them it is refused as unprotected. Repeatable. | none: the Kubernetes cluster is read | No |
| `-kubeconfig` | The kubeconfig used to reach the Kubernetes cluster. | empty: the default kubeconfig loading rules, which the flag's help text describes as `KUBECONFIG`, then `~/.kube/config`, then in-cluster credentials | No |
| `-drivername` | Acts only on PersistentVolumes provisioned by this driver. | the driver's own name (`version.DriverName`) | No |
| `-dry-run` | Prints what would be done and changes nothing. `-dry-run=false` writes to the Kubernetes cluster. | `true` | No |
| `-timeout` | The overall timeout for the run. | 5 minutes; 30 minutes for `failover` and `failback` | No |

## Flags for `mirror` and `switch`

| Flag | Meaning | Default | Required |
|---|---|---|---|
| `-peer-server` | The [peer Qumulo cluster](../glossary.md#peer-driver)'s NFS host as it will appear in the mirrored PV's handle and `volumeAttributes.server`. An example is `dr.acme.example`. For DNS-named source volumes, `switch` plans the record flip to this value. | none | Yes |
| `-peer-api-url` | The peer Qumulo cluster's REST endpoint, such as `https://dr.acme.example:8000`. It is used to check that the replica directory exists. It is also written into the mirrored PV's volume handle, unless it equals `https://<peer-server>:8000`, in which case the handle's endpoint field is left empty. | none | Yes |
| `-peer-token-file` | Path to a file holding the peer Qumulo cluster's API token. It is a path only, never the token. | none | Yes |
| `-peer-base-path` | The parent directory the replicas live under on the peer, if it differs from the source. | empty: the same path on both Qumulo clusters | No |
| `-insecure-skip-tls-verify` | Skips verification of the peer Qumulo cluster's TLS certificate, for self-signed development certificates only. | `false` | No |
| `-pv-suffix` | Appended to each source PV name to name its mirror. PV names are cluster-scoped, so the flag's help says it must be non-empty when both PVs live in one Kubernetes cluster. When `-pv-suffix` and `-claim-suffix` are both empty, the command prints a note and carries on. | `-dr` | No |
| `-claim-suffix` | Appended to each PVC name in the mirrored objects. On one Kubernetes cluster a suffix is needed, because the original claim still exists. `switch` applies the replacement claim under the suffixed name, so a pod spec that names the original claim does not name the replacement. | empty | No |
| `-storage-class` | The `storageClassName` of the mirrored objects. | empty: keeps the source's | No |
| `-secret-name` | Replaces the name in every CSI secret reference on the mirrored PV. | empty | No |
| `-secret-namespace` | Replaces the namespace in every CSI secret reference on the mirrored PV. | empty | No |

## Flags for `failover` and `failback`

| Flag | Meaning | Default | Required |
|---|---|---|---|
| `-namespace` | The namespace whose mirrored pairs are failed over. Pairs are derived within one namespace. | none | Yes |
| `-wait` | How long to wait for each VolumeReplication to reach the expected state with `Completed=True`. It also limits how long step 0 waits for the pods that mount an affected claim to go away; if any remain, the promote is refused. | 5 minutes | No |
| `-poll` | How often each VolumeReplication is re-read while waiting. | 5 seconds | No |
| `-route53-zone-id` | Applies the DNS record change as a Route53 UPSERT in this hosted zone, through the `aws` CLI. | empty: the record change is printed and no DNS is touched | No |
| `-aws-profile` | The AWS CLI profile used for every `aws` call. | empty: `AWS_PROFILE`, then the CLI's own default | No |
| `-dns-record` | The record to flip, if it is not the `server` value in the original PVs. | empty | No |
| `-dns-target` | The address to point the record at, or comma-separated `record=address` pairs when the namespace has more than one record. | derived from the promoted side's PV when that differs from the record; with the default record, nothing is derived on a failback | No |
| `-dns-ttl` | TTL for the flipped record, and how long the command waits after flipping it. | 60 | No |
| `-restart-pods` | Scales the owners of every pod mounting an affected claim to zero before the promote, and back after the DNS wait. | `true` | No |
| `-allow-bare-pods` | Deletes pods that have no controller during the quiesce. | `false` | No |

## What each subcommand reads and writes

| Subcommand | Reads | Writes on a real run |
|---|---|---|
| `mirror` | PersistentVolumes of the driver, from the cluster or `-f`, and the replica directory on the peer Qumulo cluster. | A mirror PV and PVC per source volume. It creates and never updates. An existing PV is reported as `exists`. An existing PVC is reported as `exists` only when it is not Terminating and is bound to the same volume; otherwise the run fails with an error. |
| `switch` | The same PVs and the peer Qumulo cluster, and the pods using the claims when no `-f` is given. | For IP-named volumes: deletes the source PVC, waits for it to go, then creates the mirror PV and PVC. For DNS-named volumes: nothing. |
| `failover`, `failback` | PVs, PVCs, VolumeReplications, VolumeReplicationClasses, pods and Deployments, StatefulSets and ReplicaSets in the namespace. | VolumeReplication `spec` patches, replica counts and an annotation on workloads, deleted bare pods with `-allow-bare-pods`, and a Route53 record with `-route53-zone-id`. |

`switch` waits up to 30 seconds for each deleted source claim to go, polling once a second, and has no flag to change this.
A claim that is still present after that is reported `NOT DONE`, and its replacement is not applied.
The delete has already been issued for that claim.
The run goes on with the other claims and then exits non-zero, naming each claim that did not switch.

## The steps of `failover` and `failback`

The two names share one code path, and the direction swaps which side is promoted. `failover` promotes the mirror and `failback` promotes the original. A run goes through these steps, in this order.
For how this tool's `failover` differs from the other layers that share the word, see [Failover versus failback](../concepts/failover-versus-failback.md).

0. Quiesce. Scale the owner of every pod mounting an affected claim to zero and wait until the pods are gone. The original replica count is kept in the `csi.qumulo.com/repoint-quiesced-replicas` annotation.
1. Promote. Patch `replicationState` to primary on the promoted side and wait for Primary with `Completed`.
2. Demote. Patch the other side to secondary with `autoResync` set to true, which is not offered as a choice. If the side has not reached Secondary with `Completed` within `-wait`, the command waits while it is `Resyncing` or `VolumeDegraded`. If it has not moved for that whole wait, the command sets `autoResync` to false and then true once, to force a reconcile, and waits again.
3. DNS. Flip the record and wait one TTL, or print the change when no zone is given. With `-route53-zone-id`, the TTL wait runs once for each flipped record, one after another.
4. Restore. Scale each owner back to the count step 0 recorded.

A demote that has not taken effect does not stop the run: the command prints a warning and goes on, because an unreachable old Qumulo cluster is the expected case.

Before step 0, with `-route53-zone-id`, the run reads the hosted zone and checks that every record is inside it. A failure is reported as `DNS preflight (nothing was changed)`. For an IP-named `server`, the plan lists the claims `switch` must rebind and `failover` does not move them.
Step 4 scales the owners back up, and `switch` refuses to delete a claim while a pod mounts it.

A run that fails in step 0, 1 or 3 returns before step 4. That includes a failed Route53 call and the `-timeout` expiring during the TTL wait.
Every owner scaled in step 0 then stays at zero replicas.
A re-run restores the owners that still carry the `csi.qumulo.com/repoint-quiesced-replicas` annotation.
A step 4 that fails for an owner also leaves that owner at zero, and the error names it and the annotation.

## What the command refuses

| Situation | Subcommand | Behaviour |
|---|---|---|
| The replica directory is missing on the peer | `mirror`, `switch` | Fails with `the replica directory ... is not present on the peer`. |
| An IP-named source PV is not `Retain`, or the set mixes DNS and IP names | `switch` | The plan warns; a real run then refuses with `refusing to switch`. |
| `-f` with `-dry-run=false` | `switch` | When the plan has switches and no warnings, deletes nothing, prints `kubectl` commands, and fails. A plan with no switches (DNS-named volumes) returns without error, and a plan with warnings fails with `refusing to switch` before any `kubectl` command is printed. |
| A pod still mounts a claim to delete, or the pods could not be read | `switch` | Refuses and deletes nothing. |
| The pods cannot be read from the Kubernetes cluster, with or without `-f` | `failover`, `failback` | A real run stops with the error before it plans or promotes. A real run reads the pods from the Kubernetes cluster, not from the `-f` file. |
| `-restart-pods=false` and a pod mounts an affected claim | `failover`, `failback` | Refuses to promote. |
| A bare pod mounts an affected claim, with `-restart-pods` left at `true` | `failover`, `failback` | Refuses to promote unless `-allow-bare-pods` is set. |
| A pod that mounts an affected claim has a controller the command will not scale: a DaemonSet, a Job, a CronJob, another custom resource, or a ReplicaSet or Deployment it cannot read | `failover`, `failback` | Refuses to promote, and `-allow-bare-pods` does not override it. |
| One bare `-dns-target` for several records | `failover`, `failback` | Refuses and asks for `record=address` pairs. |
| `-route53-zone-id` is not a hosted zone id: uppercase, starting with `Z`, optionally with the `/hostedzone/` prefix | `failover`, `failback` | Refuses with `is not a hosted zone id`, when the flags are read and again while planning, before the promote. |
| The DNS target for a Route53 record is a name | `failover`, `failback` | Refuses to build the A record; the target must be an address, so pass `-dns-target`. |
| The DNS target for a Route53 record is an IPv6 address | `failover`, `failback` | Refuses: an A record holds IPv4, and the command writes no AAAA record. |
| The TTL for the record is zero or less, with `-route53-zone-id` | `failover`, `failback` | Refuses and asks for `-dns-ttl`. |
| `-route53-zone-id` is given and the flip has no target address | `failover`, `failback` | Refuses with `no target address for`; pass `-dns-target`. |
| `-dns-target` names a record that no volume in the run uses | `failover`, `failback` | Refuses. |
| Two pairs share one record but their writable copies are on different arrays | `failover`, `failback` | Refuses: one record cannot point at both. |
| A source PV has no `realPath` volume attribute | `mirror`, `switch` | Fails, because the replica's path on the peer cannot be derived. |
| A source PV of the driver has no `claimRef` | `mirror`, `switch` | Fails, because there is no claim to reserve the mirror for. |
| A volume handle has an empty server or path, a path that is not absolute, or the Qumulo cluster root as its path | `mirror`, `switch` | Fails with `is malformed`. |
| A volume handle does not have three `#`-separated fields | `mirror`, `switch` | Fails with `is malformed`. The message names the `<server>/<fileID>/<name>` and `<server>#<path>` forms as earlier encodings the command no longer reads. |
| Two mirrored PVs name one source PV, or two mirrored PVs reserve one claim | `failover`, `failback` | Refuses and names both PVs. |
| A mirrored PV has no `claimRef`, or its source PV is not in the input | `failover`, `failback` | Refuses. |
| A PVC of either side does not exist, when the input holds any PVC | `failover`, `failback` | Refuses and asks to apply what `mirror` emitted. |
| No VolumeReplication and no group object protects a claim | `failover`, `failback` | Refuses. |
| More than one VolumeReplication or group object matches a claim, or one VolumeReplication is the only one found for both sides | `failover`, `failback` | Refuses as ambiguous. |
| No mirrored volume pairs are found in the namespace | `failover`, `failback` | Refuses and asks to run `mirror` first. |

If a promote fails after others succeeded, the promoted objects are left promoted and the error names them. A failed run can be re-run.

## Exit codes

The command exits 0 when the run returns no error, and 1 when it does.
Usage printed for `help` is not an error.
`<subcommand> -h` exits 1, because flag parsing returns the help request as an error.
Running with no subcommand prints usage and exits 1.

## How it reaches the Kubernetes cluster

The command builds its client from the kubeconfig rules, with `-kubeconfig` as an explicit path when given. It passes no overrides, so it uses the kubeconfig's current context, and there is no flag to name another.

The peer Qumulo cluster is reached only by `mirror` and `switch`.

## What it does not do

- It works within one namespace of one Kubernetes cluster. On two Kubernetes clusters `failover` and `failback` find no pairs, and two-cluster automation is not implemented.
- It does not undo a promote it made when a later step fails.
