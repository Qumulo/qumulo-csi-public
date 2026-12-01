# Known issues in 0.1.x

Defects an operator can hit in a supported configuration: what happens, who is
affected, and what to do. Each entry says whether you can work around it here
or whether it needs a change on the Qumulo cluster.

Current as of driver **0.1.3**. Design boundaries that are not defects are at
the end, because they are often reported as bugs.

| Issue | Severity | Workaround |
|---|---|---|
| [Dedicated exports refused under NFSv4](#dedicated-exports-are-refused-under-nfsv4-beneath-another-export) | Blocking, for that one configuration | Yes — use `shared-subdirectory` |
| [Appends after a freeze are not replicated](#appends-made-after-a-planned-freeze-are-not-replicated) | **Silent data loss** | Yes — stop writers first |
| [Re-enabling replication after a plain Disable](#re-enabling-replication-after-a-plain-disable-is-refused) | Volume stays unprotected | Yes — set the share read-only |
| [Some older revert snapshots never expire](#some-older-revert-snapshots-never-expire) | Capacity, not availability | Yes — set an expiry |

---

## Dedicated exports are refused under NFSv4, beneath another export

**Status:** open. Not fixable in the driver — it needs a change on the Qumulo
cluster. **Affects:** every 0.1.x release.

**What happens.** Every PVC on a StorageClass with
`provisioningModel: dedicated-export` stays `Pending`, and
`kubectl describe pvc` reports `nfs_export_tree_name_is_prefix_error`.

Nothing is left half-created: the volume directory and its quota are rolled
back, and the cluster's export table is untouched.

**Who is affected.** All three must be true. Any one of them false and this
cannot happen:

1. a StorageClass sets `provisioningModel: dedicated-export`
2. NFSv4 is enabled on the Qumulo cluster
3. an existing export is an ancestor of that class's `basePath`

**What to do.** Either use `provisioningModel: shared-subdirectory`, or have a
storage administrator remove the ancestor export. Removing an export is
disruptive to whatever uses it, so prefer the first unless the class needs
per-volume export control.

Full diagnosis and the commands to check each condition:
[Troubleshoot provisioning](../provision/troubleshoot.md#dedicated-export-refused-under-nfsv4).

## Appends made after a planned freeze are not replicated

**Status:** open. **Affects:** every 0.1.x release, on any replicated volume.
**This one can lose data without reporting anything.**

**What happens.** A planned promote freezes the source. The freeze stops new
files from being created, but **not** appends to files that already exist.
Those appends are not replicated and are not reported: the promote succeeds,
and the writes made after the freeze are absent from the promoted copy. No
error appears in Kubernetes, in the driver or on the array.

**Who is affected.** Anyone running a planned failover or failback while a pod
is still writing. Readers are unaffected.

**What to do.** Stop the writers before promoting, and confirm no pod still
holds the claim:

```bash
kubectl -n apps scale deploy/app --replicas=0
kubectl -n apps get pod -o wide        # none left holding the claim
```

This is a required step, not a precaution — see
[Planned versus forced failover](../protect/replicate.md#planned-versus-forced-failover).

## Re-enabling replication after a plain Disable is refused

**Status:** open. **Affects:** every 0.1.x release.

**What happens.** A plain `Disable` leaves the DR-side export read-write. The
next `Enable` finds a read-write export it did not create and refuses, rather
than protecting over a copy somebody may have written to. The volume stays
**unprotected** until someone intervenes.

**Who is affected.** Anyone who disables replication on a volume and later
re-enables it. An `Enable` that re-protects a copy unchanged since the Disable
is allowed through.

**What to do.** Set that DR share read-only on the array, then `Enable` again.

## Some older revert snapshots never expire

**Status:** fixed; snapshots left by an earlier build must be cleaned up by
hand. **Affects:** arrays that ran a failover, failback or resync under a
build earlier than **0.1.1**. Every release from 0.1.1 on stamps all of them.

**What happens.** A failover or a resync makes the target array revert its
directory to the recovery point, and the array first saves what was there in a
snapshot named `<id>_revert_to_<recovery point>_for_<name>` with **no
expiry**. The driver stamps one on each: 7 days by default,
`sidecars.csiAddons.revertSnapshotRetention`.

Two earlier builds left some unstamped, and those snapshots consume capacity
indefinitely:

| Build | What it left behind |
|---|---|
| Before `0.1.0+3d52c82` | Nothing stamped any revert snapshot; every one of them has no expiry |
| `0.1.0+3d52c82` | Failovers were stamped, but a failback or resync whose target already had a recovery point reported ready before the array had taken its snapshot, so nothing stamped that one |

Setting `revertSnapshotRetention: "0s"` also leaves them never expiring. That
is deliberate, not this defect, and it applies on every release.

**What to do.** In most cases, nothing: the driver stamps *every* unexpiring
revert snapshot of a directory it operates on, not only the one it just
caused, so the next promote, resync, failback or `Disable` of that volume
picks up the stragglers.

For a volume no longer in use, or to clear them now, list them and set an
expiry by hand. Each is the only copy of what the revert discarded, so check
before deleting:
[Snapshots the array keeps of each revert](../protect/replicate.md#snapshots-the-array-keeps-of-each-revert).

---

## Not defects: boundaries that get reported as bugs

| Boundary | Where it is explained |
|---|---|
| A restore is capped at 50,000 entries / 2 TiB, decided before anything is copied | [Restore](../protect/restore.md) |
| A restore takes several `CreateVolume` attempts before the claim binds, because Qumulo has no tree-clone API and each file is copied server-side | [Restore](../protect/restore.md) |
| `ReadWriteOnce` is not enforced: this driver publishes no `VolumeAttachment`, so Kubernetes cannot hold a second node off | [Access modes](../features/access.md#share-one-volume-between-many-pods) |
| NFSv3 locks hold only within one node, because the driver mounts with `nolock` | [Access and locking](../features/access.md) |
| The health monitor's result never reaches the claim on a supported Kubernetes version, as of 0.1.3 | [Inventory and health](../operate/observe.md#optional-inventory-and-health) |
| `adDomain` is a layout parameter and grants no access | [`adDomain`](storageclass-parameters.md#addomain) |

## Next

- [Supported features](supported-features.md)
- [Troubleshoot provisioning](../provision/troubleshoot.md)
- [Troubleshoot mounts](../operate/troubleshoot-mounts.md)
