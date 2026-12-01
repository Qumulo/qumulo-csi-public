# Provision a volume dynamically

The default path: a PVC names a StorageClass, and the driver creates a
directory with a quota on the Qumulo cluster.

## Create a volume

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: shared-data
  namespace: my-app
spec:
  accessModes: [ReadWriteMany]
  storageClassName: qumulo-nfs
  resources:
    requests:
      storage: 100Gi
```

```bash
kubectl apply -f pvc.yaml
kubectl get pvc -n my-app shared-data
```

```console
NAME          STATUS   VOLUME        CAPACITY   ACCESS MODES   STORAGECLASS   AGE
shared-data   Bound    pvc-9f3c...   100Gi      RWX            qumulo-nfs     4s
```

On the array this is `/k8s/volumes/pvc-9f3c...` with a 100 GiB directory
quota.

!!! note "`volumeBindingMode` is `Immediate`"
    An NFS export is reachable identically from every node, so there is no
    topology for the scheduler to resolve. A PVC binds as soon as the volume
    exists, without waiting for a consumer.

## Consume it from many pods

`ReadWriteMany` is the native mode: many pods across many nodes read and write
one volume concurrently.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: my-app
spec:
  replicas: 3
  selector:
    matchLabels: {app: web}
  template:
    metadata:
      labels: {app: web}
    spec:
      containers:
        - name: web
          image: nginx:1.27
          volumeMounts:
            - {name: content, mountPath: /usr/share/nginx/html, readOnly: true}
      volumes:
        - name: content
          persistentVolumeClaim: {claimName: shared-data}
```

!!! warning "`ReadWriteOnce` and `ReadOnlyMany` are intent, not enforcement"
    Both are accepted and neither is enforced: this driver has no attach step,
    and Kubernetes enforces the single-node rule only for drivers that have
    one. Two pods on different nodes can both write a `ReadWriteOnce` volume.
    For a volume that really must have one writer, use `ReadWriteOncePod`,
    which Kubernetes enforces itself — see
    [Access modes](../features/access.md#share-one-volume-between-many-pods).

!!! tip "Give each workload its own subdirectory"
    On a shared volume, use `subPath` per workload. If your pods are non-root,
    read [Non-root pods and `subPath`](../features/mount-options.md#non-root-pods-and-subpath)
    first.

## What happens on the array

```mermaid
sequenceDiagram
  participant P as csi-provisioner
  participant C as Controller
  participant Q as Qumulo

  P->>C: CreateVolume
  C->>Q: preflight — NFS settings, covering export
  C->>Q: create directory pvc-<uid>
  C->>Q: set mode (mountPermissions) and NFS owner
  C->>Q: create directory quota = requested capacity
  opt dedicated-export
    C->>Q: create the export
  end
  opt snapshotSchedule
    C->>Q: create snapshot policy csi-<volume>
  end
  C-->>P: volume_id
```

!!! note "The quota is the capacity"
    There is no pre-allocation. A volume consumes space as it is written, up
    to its quota, out of the cluster's free space.

## Deleting a volume

With `reclaimPolicy: Delete` (the chart's default), deleting the PVC runs a
Qumulo tree-delete plus quota, export and policy cleanup.

```bash
kubectl -n my-app delete pvc shared-data
```

!!! warning "Several things deliberately refuse a delete"
    - A volume that **is** a replication source or replica — the refusal names
      the relationship and the remedy.
    - A volume another PV still in use names, or a directory below one.
    - A PV that does not **own** its directory: a hand-written or imported PV
      must carry `csi.qumulo.com/delete-directory: "<real-path>"` to opt in.
    - A handle the driver cannot parse.

    A volume counts as deleted only when the cluster itself reports it absent,
    and a PV is never dropped while its directory still exists.

!!! tip "Use `Retain` for anything you would not re-create from scratch"
    ```yaml
    storageClasses:
      - name: qumulo-retain
        reclaimPolicy: Retain
    ```

## Idempotency and retries

A `CreateVolume` cut short by a timeout or a controller restart is resumed by
the provisioner's retry, which adopts the earlier attempt rather than
duplicating it.

!!! note "A create cut between the directory and its quota"
    The retry finds an **empty** directory with no quota at exactly the
    volume's path, takes it as its own interrupted create, sets the quota and
    carries on. A directory there that holds anything is never
    adopted; see [Troubleshoot provisioning](troubleshoot.md).

## StatefulSets

A StatefulSet's `volumeClaimTemplates` gives each replica its own PVC, and so
its own Qumulo directory and quota. Two things are this driver's doing:

- **Scheduling.** Every new PV carries a `nodeAffinity` satisfied by any node
  running the node DaemonSet, so a replica cannot be scheduled onto a node
  without the plugin. If one sticks in `ContainerCreating`, check that its
  node registered the driver — [Verify the installation](../get-started/verify.md#check-every-node-registered-the-driver).

- **Expansion is per claim.** `volumeClaimTemplates` cannot be edited on a
  live StatefulSet. The API server refuses any change to it: only `replicas`,
  `ordinals`, `template`, `updateStrategy`, `revisionHistoryLimit`,
  `persistentVolumeClaimRetentionPolicy` and `minReadySeconds` can be updated.

    Patch each existing PVC instead, which is an online quota change:

    ```bash
    kubectl -n my-app patch pvc data-app-0 --type merge \
      -p '{"spec":{"resources":{"requests":{"storage":"50Gi"}}}}'
    ```

    To change the size that *future* replicas get, recreate the StatefulSet
    with its pods and claims left in place, then apply the new template:

    ```bash
    kubectl -n my-app delete statefulset app --cascade=orphan
    kubectl -n my-app apply -f statefulset.yaml
    ```

    The pods keep running and the claims are untouched, so a replica that
    already exists keeps the size you patched it to.

!!! note "Scaling down keeps the claims, unless you ask otherwise"
    By default a StatefulSet's `persistentVolumeClaimRetentionPolicy` is
    `Retain` for both `whenScaled` and `whenDeleted`, so the claims survive
    and a replica scaled back up re-attaches to its existing data. Delete the
    PVC yourself after a permanent scale-down; with `reclaimPolicy: Delete`
    that removes the directory on the array too.

    To have Kubernetes do it instead, set the policy — stable since
    Kubernetes 1.32, so available on every version this driver supports:

    ```yaml
    spec:
      persistentVolumeClaimRetentionPolicy:
        whenScaled: Delete      # scaling down deletes the surplus claims
        whenDeleted: Delete     # deleting the StatefulSet deletes them all
    ```

    With `reclaimPolicy: Delete` on the class, that deletes the Qumulo
    directory as well. The policy acts only when pods are removed by a
    scale-down or by deleting the StatefulSet.

## Volume naming and validation

Kubernetes names volumes `pvc-<uid>`. Names containing `#`, `/` or NUL, and
the names `.` and `..`, are refused before any array call — only a direct CSI
caller can send one.

## Next

- [Expand a volume](expand.md)
- [Snapshot a volume](../protect/snapshot.md)
- [Volume Layout Architecture](../features/layout.md)
