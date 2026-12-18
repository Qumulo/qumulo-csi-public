---
title: Create one replication class per direction
description: Declare a VolumeReplicationClass for each direction of a replication pair in the Helm values, with every parameter explained.
type: howto
areas: [replication, chart]
requires: ['dr2-create-the-replication-secret-one-token.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 66/82 found; 3 link-only; 13 open
---

# Create one replication class per direction

This page is for a platform administrator.
It shows how to declare the [VolumeReplicationClass](../glossary.md#volumereplicationclass-csi-addons-driver) objects through the Helm chart and what each setting means.
For the terms, see the [glossary](../glossary.md).
For the three layers a class belongs to, see [Replication](../concepts/replication.md).
Write the [replication Secret](dr2-create-the-replication-secret-one-token.md) first, because every class names it.

## What a class is

- A class holds the settings shared by every volume that names it.
- A class names the peer Qumulo cluster, which is the Qumulo cluster the volumes are copied to.
- A class describes one direction, so a pair of Qumulo clusters needs two classes.
- On each Kubernetes cluster, the class names the other side as its target.
- The driver refuses a class whose peer endpoint equals the local endpoint, with an `InvalidArgument` error.
- The peer endpoint is `targetApiUrl`, or `https://<targetServer>:8000` when `targetApiUrl` is unset.
- The local endpoint is `apiUrl`, or the endpoint derived from the volume's own server when `apiUrl` is unset.
- A class is opt-in: the class changes nothing about a StorageClass, and a volume is replicated only when a `VolumeReplication` names the class.
- The chart creates the class under the name you give, and the object carries `helm.sh/resource-policy: keep`, so Helm never deletes it.

## The parameters

Each chart key except `name`, `secretName` and `secretNamespace` becomes a class parameter of the same name.
`secretName` and `secretNamespace` become the class parameters `replication.storage.openshift.io/replication-secret-name` and `replication.storage.openshift.io/replication-secret-namespace`.
The chart refuses a key it does not know.
The driver refuses a class parameter it does not know.

| Key | Required | Default | What it does |
|---|---|---|---|
| `name` | Yes | none | The name of the `VolumeReplicationClass` object. |
| `targetServer` | Yes | none | The peer's address: a bare host name or IPv4 address, with the same rules as a StorageClass `server`. |
| `targetApiUrl` | When `targetServer` is a DNS name | `https://<targetServer>:8000` for an IP address | The peer's REST endpoint. |
| `apiUrl` | When any StorageClass `server` in the release is a DNS name | Derived from the volume | The REST endpoint of the Qumulo cluster the volumes live on. |
| `targetBasePath` | No | The volume's own parent directory | The directory on the peer that holds the replica. |
| `replicationMode` | No | `continuous` | How Qumulo copies the data: `continuous`, `policy` or `policy+continuous`. |
| `linkSnapshotPolicy` | No | Off | Replicates the volume's scheduled snapshots with its data. |
| `schedulingInterval` | No | `5m` | How often the csi-addons controller asks for status. |
| `allowNonEmptyTarget` | No | Off | Lets the peer adopt a directory that already holds data. |
| `replicationScope` | No | `volume` | Whether one volume or a whole shared-subdirectory class is the unit. |
| `secretName` | Yes | none | The Secret that holds the tokens. |
| `secretNamespace` | No | The release namespace | The namespace of that Secret. |

### Addresses

- `targetServer` must not be a URL, and must not contain `/` or `:`.
- The chart refuses a `targetServer` that contains `://`, `/` or `:`; it makes no other check of the host.
- The driver checks the full host rules of `targetServer` later, when it reads the class, so another malformed value passes the Helm upgrade and is refused by the driver.
- `targetApiUrl` and `apiUrl` must be `https://` URLs, because every call to them carries an API token.
- The driver refuses a class whose `targetApiUrl` or `apiUrl` is not an `https://` URL.
- A DNS name can move between Qumulo clusters at failover, so the controller must dial a fixed endpoint.
- Point `targetApiUrl` and `apiUrl` at an IP address or at a per-Qumulo-cluster name that never moves, such as `qumulo-b.acme.example.com`.
- The chart refuses a class whose `targetServer` is a DNS name and that sets no `targetApiUrl`.
- The chart refuses a class that sets no `apiUrl` while any StorageClass in the release has a DNS name as its `server`.
- For the local Qumulo cluster, the driver reads the Secret key named by the host of the local endpoint, then the key named by the volume's `server`, then the key `token`.
- For the peer, the driver reads only the key named by the host of the peer endpoint; for the full key rules, see [Create the replication Secret](dr2-create-the-replication-secret-one-token.md).
- `targetBasePath` must be an absolute path.
- Leave `targetBasePath` unset so the replica sits at the same path on both Qumulo clusters; then a promoted volume differs from the original only in its server.

### Mode and snapshots

- `replicationMode` accepts `continuous`, `policy` and `policy+continuous`.
- The chart accepts only those exact lower-case spellings.
- The driver ignores letter case, so a class written by hand with `Policy+Continuous` passes; it refuses any other value.
- An empty `replicationMode` means `continuous`.
- For the choice and the recovery point each mode gives, see [Choose a replication mode and the RPO it gives](../evaluate/ev9-choose-a-replication-mode-and-the.md).
- `linkSnapshotPolicy` replicates the snapshots of the policy the driver creates from the StorageClass `snapshotSchedule`, which is named `csi-<volume>`.
- Kubernetes `VolumeSnapshot` objects are not replicated by `linkSnapshotPolicy`.
- The chart and the driver both refuse `linkSnapshotPolicy` with `continuous`, because a continuous relationship carries no policy snapshots.

### Polling and adoption

- The csi-addons controller reads `schedulingInterval` to pace its status polls.
- `schedulingInterval` must be a positive duration such as `5m`.
- `schedulingInterval` is not a threshold that makes a relationship degraded; for how the age is graded, see [Recovery point](../concepts/recovery-point.md).
- The chart always writes `schedulingInterval`; a class you write by hand needs it as well.
- Without `schedulingInterval`, the csi-addons controller asks for status only once, when the relationship is created.
- `allowNonEmptyTarget` is the consent to overwrite data, and it applies in three places.
- First, a new relationship: without `allowNonEmptyTarget`, the peer refuses to authorize a [replication relationship](../glossary.md#replication-relationship-qumulo) over a directory that already holds data, and the driver returns a `FailedPrecondition` error that names the flag.
- With `allowNonEmptyTarget` on, the first replication job overwrites what the peer directory held.
- When the volume has no relationship yet, the flag never lets Enable overwrite a writable copy: when the peer's directory is a promoted copy or a live source that is not frozen, the driver refuses with a `FailedPrecondition` error whatever the flag says.
- Second, re-protecting a promoted ex-target: when a `VolumeReplication` is created again on the side that was [promoted](../glossary.md#promote), the driver deletes the relationship on both Qumulo clusters and overwrites the old primary's directory with the promoted copy.
- Without `allowNonEmptyTarget`, the driver re-protects a promoted ex-target only when the old primary's source end reads frozen, which it does once the old primary's `VolumeReplication` is set to secondary.
- Otherwise the driver refuses with a `FailedPrecondition` error that tells you to set the peer's `VolumeReplication` to secondary or to set `allowNonEmptyTarget`.
- With `allowNonEmptyTarget` on, the driver re-protects even when the old primary is not frozen and may still be taking writes, and those writes are lost.
- Third, a resync that finishes authorizing a relationship onto the local side: the flag lets that authorization overwrite what the local directory holds, as a forced resync does.
- A class's parameters cannot change, so the flag holds for every volume that uses the class for the life of the class.
- Leave `allowNonEmptyTarget` off unless you accept every one of these overwrites.
- verify: on a real pair of Qumulo clusters, that re-creating a `VolumeReplication` on a promoted side with `allowNonEmptyTarget` on overwrites an old primary that is still writable.

### Scope

- `replicationScope` accepts `volume` and `group`.
- The chart accepts only those exact lower-case spellings.
- The driver ignores letter case, so a class written by hand with `Group` passes; it refuses any other value.
- `group` protects a shared-subdirectory class as one relationship rooted at the class's `basePath`.
- A `VolumeReplication` for a single volume of a shared-subdirectory class is refused with a `FailedPrecondition` error.
- A `group` class needs an NFS export at the group root, which is the covering export of the shared-subdirectory class.
- Without that export, the driver refuses to enable replication with a `FailedPrecondition` error, because the replica would have nothing to mount.
- Leave `replicationScope` unset for a dedicated-export class.
- For which scope each provisioning model allows, see [Protect selected volumes](dr4-protect-selected-volumes.md).

## Steps

1. **Turn on the csi-addons sidecar.** Set `sidecars.csiAddons.enabled` to `true` in your values.
   The chart refuses any class while the sidecar is off.
   The csi-addons custom resource definitions and controller must already be installed in the Kubernetes cluster.
   You should now see the csi-addons definitions listed by `kubectl get crd | grep csiaddons` and a `csi-addons-controller` pod in `kubectl get pods -A`.
   The chart also refuses a class when the Kubernetes cluster does not serve `replication.storage.openshift.io/v1alpha1` `VolumeReplicationClass`.

2. **Decide the two class names.** For Acme, use `acme-to-dr` for the class that names the DR Qumulo cluster and `acme-to-primary` for the class that names the primary one.
   You should now see one name for each direction.

3. **Write the class that points at the DR Qumulo cluster.**
   Put it in the values of the Kubernetes cluster whose volumes live on the primary Qumulo cluster.
   Set `apiUrl` to the primary Qumulo cluster's own fixed endpoint, and `targetApiUrl` to the DR Qumulo cluster's.

   ```yaml
   sidecars:
     csiAddons:
       enabled: true

   volumeReplicationClasses:
     - name: acme-to-dr
       targetServer: qumulo-b.acme.example.com
       targetApiUrl: https://qumulo-b.acme.example.com:8000
       apiUrl: https://qumulo-a.acme.example.com:8000
       replicationMode: continuous
       schedulingInterval: 5m
       secretName: qumulo-replication-tokens
   ```

   You should now see a class that names the DR Qumulo cluster as its target.

4. **Write the class for the other direction.** Swap the two Qumulo clusters.
   Put it in the values of the Kubernetes cluster whose volumes live on the DR Qumulo cluster.

   ```yaml
   sidecars:
     csiAddons:
       enabled: true

   volumeReplicationClasses:
     - name: acme-to-primary
       targetServer: qumulo-a.acme.example.com
       targetApiUrl: https://qumulo-a.acme.example.com:8000
       apiUrl: https://qumulo-b.acme.example.com:8000
       replicationMode: continuous
       schedulingInterval: 5m
       secretName: qumulo-replication-tokens
   ```

   You should now see a second class that names the primary Qumulo cluster as its target.
   Each class's `apiUrl` must be the endpoint of the Qumulo cluster that holds the volumes of its own Kubernetes cluster.
   A class used on the wrong side does not get the `InvalidArgument` error, because its `apiUrl` and `targetApiUrl` differ.
   The driver looks the volume up on the Qumulo cluster that `apiUrl` names and refuses with a `NotFound` error that says the path does not name a volume directory there.

5. **Apply the values with a Helm upgrade.**
   You should now see both `VolumeReplicationClass` objects, each with the annotation `helm.sh/resource-policy: keep`.
   verify: the output of `kubectl get volumereplicationclass` on the Kubernetes cluster.
   A `helm template` run or a client dry run skips the check that the Kubernetes cluster serves the class kind and the check that class parameters are unchanged, so a passing dry run does not prove the upgrade passes.

6. **Remember that the parameters cannot change.**
   The chart compares the whole rendered `parameters` map of each class with the live class.
   It refuses a Helm upgrade that changes any parameter, so a new value for any chart key of an existing class other than `name` is refused, including `targetServer`, `targetBasePath`, `linkSnapshotPolicy`, `schedulingInterval`, `secretName` and `secretNamespace`.
   To recover, keep the old value, give the class a new name, or delete the old class with `kubectl` once nothing uses it and upgrade again.
   An existing `VolumeReplication` keeps the class it was created with.

## If you remove a class

- The chart refuses an upgrade that renders fewer classes than the release already manages, unless `allowClassRemoval` is `true`.
- `allowClassRemoval` is not limited to replication classes: set to `true`, it also lets the same upgrade drop StorageClasses and VolumeSnapshotClasses that the release manages.
- Helm never deletes a class, so a class you remove from the values stays until you delete it with `kubectl`.

## Where to go next

- [Protect selected volumes](dr4-protect-selected-volumes.md)
