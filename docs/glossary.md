---
title: Glossary
description: Definitions of the Kubernetes, Qumulo, csi-addons and driver terms the Qumulo CSI driver docs use, with each ambiguous word split by meaning.
type: reference
areas: [replication, repoint, provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 154/229 found; 12 link-only; 63 open
---

# Glossary

Each entry gives the term, its context in brackets, and a short definition. A word with more than one meaning has one
entry with a labelled list of meanings. These pages never use "cluster" on its own; they write Qumulo cluster or
Kubernetes cluster.

## Access mode (kubernetes, csi)

The part of a volume capability that says how many nodes may use the volume and whether they may write, such as `ReadWriteOnce` or `ReadWriteMany`.

The driver requires an access mode to be set and accepts every mount access mode.

It refuses block volumes.

## adDomain (driver)

A StorageClass parameter that nests the class's volumes one level deeper, under a folder named for an Active Directory
domain.

It is a path namespace, not access control.

## Admission policy engine (kubernetes)

A Kubernetes add-on, such as Gatekeeper or Kyverno, that checks each new object against a site's own rules and refuses the ones that break them.

It works beside [Pod Security Admission](#pod-security-admission-kubernetes), and either can refuse the driver's pods.

## allowNonEmptyTarget (driver)

A `VolumeReplicationClass` parameter that consents to replicating into a peer directory that already holds data.

It is off by default.

With it on, the first replication job overwrites what the peer directory held.

It is also one of the two consents that let Enable re-protect a [promoted ex-target](#promoted-ex-target-driver).

## Array (qumulo)

Another word for a Qumulo cluster. These docs say "Qumulo cluster". The driver's own metric and alert names, such as the `array_info` metric and the `QumuloCSIArrayUnreachable` alert, say "array" for the same thing.

See [Cluster](#cluster-qumulo-kubernetes).

## Bare pod (kubernetes)

A pod created on its own, with no Deployment, StatefulSet or other owner that would recreate it.

The repoint tool's failover stops when a bare pod mounts an affected claim, unless you give it the flag that allows bare pods; see [qumulo-csi-repoint command](reference/qumulo-csi-repoint.md).

With that flag the tool deletes the pod, and nothing recreates it.

## basePath (driver)

The StorageClass parameter that names the directory in which the driver creates the volumes.

The directory must already exist.

For a shared-subdirectory class, an NFS export must already cover it.

## Certificate authority (security)

A CA, the issuer whose certificate a client trusts in order to trust the certificates it signs, such as the HTTPS certificate of a Qumulo cluster.

The controller image already trusts the public authorities.

A private or self-signed authority goes in a ConfigMap that the chart value `qumulo.caBundle.existingConfigMap` names.

The chart mounts it on the controller pod only.

## Cluster (qumulo, kubernetes)

- **Qumulo cluster**: the Qumulo storage system that holds the files and runs the REST API the driver calls.
- **Kubernetes cluster**: the cluster that runs the driver's pods and the workloads that use the volumes.

## ConfigMap (kubernetes)

A Kubernetes object that holds non-secret settings or files as string pairs, which pods can read as files or environment variables.

The chart reads a private certificate authority from a ConfigMap.

## Controller pod (driver, kubernetes)

The pod that the Helm chart runs from the controller image, with the driver container and the CSI sidecars.

See [How the driver works](concepts/how-the-driver-works.md).

## CSI (kubernetes)

The Container Storage Interface, the gRPC specification through which Kubernetes asks a storage driver to create,
attach and mount volumes.

## csi-addons (csi-addons)

A set of CSI extensions, with a sidecar, that adds replication calls such as promote, demote and resync.

The Helm value `sidecars.csiAddons.enabled` turns the sidecar on, and it is off by default.

## CSIDriver object (kubernetes)

The cluster-scoped Kubernetes object, named for the driver, that tells the kubelet and the scheduler how to treat the driver's volumes.

The chart sets `attachRequired` to false on it, and `fsGroupPolicy` to `None` by default.

## DaemonSet (kubernetes)

A Kubernetes workload that runs one pod on every node.

## Dedicated export (driver)

A volume layout, chosen with `provisioningModel: dedicated-export`, in which the driver creates one NFS export for each volume.

For the choice, see [Choose a volume layout](evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md).

## Demote (csi-addons, driver)

A csi-addons call that freezes the old source so its copy cannot drift.

It does not make a copy writable, delete data or reverse the relationship.

## Deployment (kubernetes)

A Kubernetes workload that runs a set number of replica pods.

## Directory (qumulo, driver)

The folder on the Qumulo cluster that holds one volume's files; each volume is one directory.

With the shared-subdirectory layout, the directory sits beneath an export an administrator created. With the dedicated-export layout, the driver also creates an NFS export for it. See [basePath](#basepath-driver).

## DNS name (dns)

A host name, such as `qumulo.acme.example.com`, that you can point at a different Qumulo cluster by changing its
record.

A `server` value that is a DNS name selects the record-flip failover path.

## Drain (driver)

The wait during a planned promote until the frozen source has sent its remaining changes to the peer.

## Enable and Disable (csi-addons)

- **Enable**: the csi-addons call that creates the replication relationship for a volume, authorizes it on the peer and pre-stages the replica's export and quota.
- **Disable**: the csi-addons call that removes both ends of the relationship. It deletes no data; the replica directory, its export and its quota stay on the peer.

Enable does not wait for the first sync, so the volume is not protected until a recovery point exists.

## ENDED (qumulo)

The state a replication relationship's end reports when the relationship is over, typically because the other end or one root directory was deleted.

An ENDED end replicates nothing.

Enable removes an ENDED relationship on both Qumulo clusters and protects the volume anew.

## Error class (qumulo)

The name that the Qumulo cluster puts in the `error_class` field of an error reply, such as `nfs_export_tree_name_is_prefix_error`.

It names the condition more precisely than the HTTP status code, and the driver matches both.

## Export (qumulo)

An NFS export, which makes a directory on a Qumulo cluster mountable over NFS.

A shared-subdirectory class needs an export that an administrator created; a dedicated-export class has the driver create one per volume.

## Fail-fast pause (driver)

A short pause in which the driver stops calling a Qumulo cluster that has not answered its last calls.

Two unanswered calls in a row to one host open a 15-second pause, in which calls to that host fail at once; then one call is let through.

Any answer from the host, an HTTP error included, ends the pause.

A promote's check of its peer goes out even during a pause.

## Failover (qumulo, csi-addons, driver)

- **Qumulo make-target-writable**: a Qumulo call that reverts the target directory to the latest recovery point, disconnects the relationship and makes the directory writable.
- **csi-addons promote**: the request that a `VolumeReplication` object sends when its replication state becomes primary.
- **The driver's promote**: the driver's answer to that request. It freezes the source, drains it, checks that policy snapshots crossed and then makes the peer writable; if the source cannot be reached, it asks for force.
- **`qumulo-csi-repoint` failover**: the repoint tool's `failover` subcommand, which scales the pods to zero, promotes one side and demotes the other.
  For a DNS-named class it then flips the DNS record only when you give it a Route53 zone, and otherwise it prints the record to change and does not change it. By default it then scales the pods back.

For the layers side by side, see [Failover versus failback](concepts/failover-versus-failback.md). For what each can lose, see [Understand what replication, recovery points and failover mean here](site-failure/dr1-replication-recovery-points-failover.md).

## Finalizer (kubernetes)

A name in an object's `metadata.finalizers` list that makes Kubernetes hold the object, marked for deletion, until a controller has done its clean-up and removed the name.

## Floating name (dns)

A [DNS name](#dns-name-dns), such as `qumulo.acme.example.com`, that pods mount and that you point at whichever Qumulo cluster holds the live copy.

When `targetServer` is a DNS name, the `VolumeReplicationClass` must also set `targetApiUrl`, a REST endpoint that does not move at failover.

## Force (csi-addons, driver)

A flag on a csi-addons request that confirms a step the driver would otherwise refuse.

On a promote it matters only when the source cannot be reached. On a resync it confirms that a writable copy may be overwritten.

## Forced and lazy unmount (nfs)

`umount -f` forces an NFS unmount and aborts the requests still in flight on it.

`umount -l` detaches the mount at once and finishes the clean-up when nothing uses it any more.

When a plain unmount fails because the Qumulo cluster is gone, the node service tries `umount -f` and then `umount -l`.

It skips `umount -f` when other mounts share the same kernel NFS superblock.

## Freeze (driver)

Making the source copy read-only during a planned promote or a demote.

A frozen source drops appends it has already acknowledged, without an error.

## Freeze marker (driver)

A snapshot of the frozen source directory, whose name holds `csi-freeze-`, that a planned promote or a demote takes on the source Qumulo cluster. See [Freeze](#freeze-driver).

The drain compares the last replicated snapshot with it to decide that the peer holds the frozen tree.

It expires after one day.

## Frozen source end (qumulo, driver)

The source end of a replication relationship whose source directory is read-only, which a [freeze](#freeze-driver) makes it.

Enable re-protects a [promoted ex-target](#promoted-ex-target-driver) without `allowNonEmptyTarget` only when the old primary's source end reads frozen.

## fsGroup (kubernetes)

A pod security setting that names a group ID; with it, the kubelet can change the group ownership of a volume's files to that group when it mounts the volume.

The chart sets the [CSIDriver object](#csidriver-object-kubernetes)'s `fsGroupPolicy` to `None` by default, so the kubelet does not change ownership on this driver's volumes.

## Hard and soft mounts (nfs)

A hard NFS mount retries a request until the server answers, so I/O pauses while the server is away.

A soft mount gives up after its retries and returns an error to the application.

The chart gives a StorageClass that sets no `mountOptions` the options `hard` and `timeo=600`.

## Health monitor (kubernetes, driver)

The `external-health-monitor` sidecar of the controller pod, which the chart leaves off by default.

It asks the driver for the health of each bound volume: whether the directory still exists, whether an NFS export still covers it and whether it has its quota.

## Helm release (kubernetes)

One installation of a Helm chart in a Kubernetes cluster, with a name and a history of revisions that `helm upgrade` and `helm rollback` move through.

The chart marks each StorageClass, VolumeSnapshotClass and VolumeReplicationClass with `helm.sh/resource-policy: keep`, so Helm leaves them in place when it would otherwise delete them.

## idmap domain (nfs)

The NFSv4 domain in which a client and a server map user and group names to numeric IDs.

The controller refuses to provision a volume of a Kerberos class when the Qumulo cluster has no `idmap_domain` set, because every Kerberos principal would map to nobody.

## Image (driver)

- **Controller image**: the driver image that serves the controller service.
- **Node image**: the driver image that serves the node service and adds an NFS client userland.

See [How the driver works](concepts/how-the-driver-works.md).

## Image index (containers)

Also called a manifest list: one registry entry that lists the images of the same tag for several CPU architectures, under one digest.

The chart pins each sidecar image by the digest of its multi-arch image index.

## Image scan (containers)

A check of a container image's packages against a database of known vulnerabilities, made here with the scanner Trivy.

The project's CI scans the controller and node images with Trivy and fails on a fixable HIGH or CRITICAL finding.

A scheduled job rescans the published images.

## Info (csi-addons)

The csi-addons call that reports on a replicated volume; the driver answers with the time of the relationship's last sync.

## IP address (network)

A numeric network address, such as 203.0.113.10, as opposed to a [DNS name](#dns-name-dns).

The driver treats a `server` value that parses as an IP address as an address, and anything else as a name.

A volume whose `server` is an IP address cannot follow a DNS change, so at failover its claim moves to a [mirrored PV](#mirrored-pv-driver).

## Kerberos (security, nfs)

A network authentication system in which each client and server proves who it is with tickets.

A host keeps its long-term key in a keytab file, and on an NFS client the `rpc.gssd` daemon fetches the tickets.

NFS offers three Kerberos flavours: `krb5` authenticates, `krb5i` also protects integrity, and `krb5p` also encrypts the traffic.

The StorageClass `securityFlavor` parameter takes `sys`, `krb5`, `krb5i` or `krb5p`.

A Kerberos flavour needs a dedicated-export class, and the driver refuses it with `protocol: nfs3`.

## kubelet (kubernetes)

The Kubernetes agent on each node that starts the pods and asks the node service to mount volumes.

## Leader election (kubernetes)

The way replicas of the controller pod agree that one of them works while the others stand by.

The chart turns it on by default with the value `controller.leaderElection`.

## Marker snapshot (driver)

A snapshot the driver takes on a Qumulo cluster to record a replication state, rather than to keep data.

A Disable takes one of the replica directory on the peer, named `csi-unpromoted-` followed by the start of the relationship ID, and it expires after 30 days.

A later Enable reads it to judge whether the copy changed since the Disable. For the promote's marker, see [Freeze marker](#freeze-marker-driver).

## Mirrored-from (driver)

The annotation `csi.qumulo.com/mirrored-from` that the repoint tool puts on a mirrored PV, set to the name of the source PV.

See [Mirrored-from](concepts/mirrored-from.md).

## Mirrored PV (driver)

The PV and PVC that `qumulo-csi-repoint mirror` writes for a protected volume, pointing at the peer Qumulo cluster.

## Network tenant (qumulo)

A Qumulo partition of the front-end network, with its own addresses and its own enabled protocols, so separate groups of clients reach the Qumulo cluster apart.

The StorageClass `tenantID` parameter attaches a dedicated export to a tenant, by number or by name.

## NFS version and nolock (nfs)

The NFS protocol version a mount uses, such as NFSv3 or NFSv4.1.

NFSv3 handles file locks through a separate lock service, and the `nolock` mount option keeps locks within one client instead.

The StorageClass `protocol` parameter takes `nfs3` or `nfs4.1`.

The node adds `nolock` to an NFSv3 mount that sets no lock option, because the node image runs no `rpc.statd`.

## Node pod (driver, kubernetes)

The pod that the Helm chart runs from the node image on every node, with the driver container and the sidecars `node-driver-registrar` and `liveness-probe`.

See [How the driver works](concepts/how-the-driver-works.md).

## Peer (driver)

The other Qumulo cluster in a replication relationship. For a protected volume it holds the replica, and after a promote it holds the live copy. The class names it with `targetServer`, and a call that carries no class parameters reads it from the relationship instead.

## Pod Security Admission (kubernetes)

The built-in Kubernetes admission check that compares each pod with the Pod Security Standard (`privileged`, `baseline` or `restricted`) that its namespace's labels name, and refuses a pod that breaks it.

## Primary and secondary (csi-addons, qumulo)

- **csi-addons**: the two values of `replicationState` on a `VolumeReplication` object. Primary asks for the writable copy, and secondary asks for the copy that receives replication.
- **Qumulo**: Qumulo's own words for the two ends of a replication relationship are source and target. The source sends changes and the target receives them.

## Promote

See Failover; the csi-addons promote and the driver's promote are two of its meanings.

## Promoted ex-target (driver)

A copy that was the target of a replication relationship until a promote made it writable; its end is disconnected and replicates to nobody.

Enable refuses to re-protect it unless the old primary's source end reads frozen or the class sets `allowNonEmptyTarget`, because re-protecting overwrites the old primary's copy.

## Provenance attestation (containers)

A signed statement, stored beside an image or chart, that records which build produced it and from which source.

The release workflow signs one for the controller image, the node image and the chart.

## PV (kubernetes)

A PersistentVolume, the Kubernetes object that represents one provisioned volume and holds its volume handle.

## PVC (kubernetes)

A PersistentVolumeClaim, the request for storage that a workload makes and that Kubernetes binds to a PV.

## Quiesce (driver)

Step 0 of the repoint tool's failover: it scales each Deployment, StatefulSet and unowned ReplicaSet that mounts an affected claim to zero, and waits until the pods are gone.

It keeps each owner's replica count in the annotation `csi.qumulo.com/repoint-quiesced-replicas`.

A pod whose owner is another kind stops the command.

## Quota (qumulo)

A size limit that Qumulo applies to a directory.

## RBAC (kubernetes)

Role-based access control: a Role (one namespace) or a ClusterRole (the whole Kubernetes cluster) lists what may be done, and a RoleBinding or ClusterRoleBinding grants it to a user or a ServiceAccount.

The chart value `rbac.createBindings` is `true` by default.

With `false`, the chart renders no RoleBinding and no ClusterRoleBinding.

## Reclaim policy (kubernetes)

The setting on a PV, copied from its StorageClass, that says what happens to the volume when its claim is deleted: `Delete` removes it, and `Retain` keeps it.

The chart sets `Delete` on a StorageClass that names none.

The repoint tool gives every mirrored PV `Retain`.

## Recovery point (qumulo, driver)

The start time of the last replication job that completed, as the Qumulo cluster stamps it.

See [Recovery point](concepts/recovery-point.md).

When metrics are on (`metrics.enabled`; the chart leaves it off), the driver exports its age as `csi_qumulo_replication_recovery_point_age_seconds`.

## ReplicaSet (kubernetes)

A Kubernetes object that keeps a set number of identical pods running. A Deployment normally owns one and scales it.

The repoint tool scales a ReplicaSet only when nothing owns it.

## Replication (qumulo, csi-addons)

- **Qumulo replication relationship**: Qumulo's copy of a directory from a source Qumulo cluster to a target Qumulo cluster, which the driver creates and controls.
- **The `VolumeReplication` object**: the csi-addons Kubernetes object that asks the driver to protect one volume and to promote, demote or resync it.

See [Replication](concepts/replication.md).

## Replication mode (driver)

The `replicationMode` of a `VolumeReplicationClass`: `continuous`, `policy` or `policy+continuous`.

`continuous` is the default: the chart sets it when the value is empty, and the driver treats an empty value as `continuous`. For the choice, see [Choose a replication mode and the RPO it gives](evaluate/ev9-choose-a-replication-mode-and-the.md).

## Replication relationship (qumulo)

Qumulo's link that copies one directory, the source, to a directory on a peer Qumulo cluster, the target. The driver creates the target's export read-only, and a promote makes it read-write.

The driver creates the relationship when csi-addons calls Enable for a volume that has none. See [Replication](#replication-qumulo-csi-addons).

## Replication scope (driver)

The `replicationScope` parameter of a `VolumeReplicationClass`; the value `group` protects a shared-subdirectory class as one group.

## Replication source volume (driver)

A volume whose directory is the source of a replication relationship.

The driver refuses to delete it unless its delete Secret sets `replicationDeletePolicy` to `disable` or `disable-orphan`.

## replicationDeletePolicy (driver)

A key, read from the StorageClass's delete Secret, that says what a delete of a replication source volume does.

`refuse`, the default, keeps the volume. `disable` removes the relationship on both Qumulo clusters and then deletes the volume, and refuses when it cannot remove the peer's end. `disable-orphan` deletes even when the peer's end cannot be removed.

No value deletes the replica on the peer.

## Repoint tool (driver)

The `qumulo-csi-repoint` command, which builds the peer-side PV and PVC objects and moves workloads onto the promoted copy.

It is not published in a release; you run it from a source checkout. See [qumulo-csi-repoint command](reference/qumulo-csi-repoint.md).

## REST API (qumulo)

The HTTPS interface through which a program manages a Qumulo cluster.

The controller calls it, at `https://<server>:8000` when the StorageClass sets no `apiUrl`.

## Resync and reconnect (csi-addons, qumulo)

- **csi-addons resync**: the request that brings the local copy back into step as the target. If the local copy is writable, the driver refuses unless `force` is set, because the resync discards what was written there since the recovery point.
- **Qumulo reconnect**: a Qumulo call that reverts the target directory to the recovery point and resumes replication from the source.
- **Qumulo reverse relationship**: a Qumulo call that swaps the source and target roles of a relationship.

## Revert snapshot (qumulo, driver)

The snapshot that the Qumulo cluster takes of a target directory just before it reverts that directory to its recovery point, which happens on a make-writable and on a reconnect.

The Qumulo cluster gives it no expiry; the driver sets one, a week unless the chart value `sidecars.csiAddons.revertSnapshotRetention` says otherwise.

It is the only copy of what the revert discarded.

## RPO (general)

Recovery point objective: how much data a failover can lose, measured as time.

The driver describes the recovery point age as the RPO.

## RTO (general)

Recovery time objective: how long it takes to get the workloads running again after a failure.

The driver does not measure it. verify: the RTO you get on a real cluster pair, from promote to pods running.

## SBOM (containers)

A software bill of materials: a list of the packages and versions inside an image.

The release workflow and the Makefile generate no SBOM for this driver.

## Secret (kubernetes)

A Kubernetes object that holds sensitive values, such as tokens, as string pairs.

The controller reads a Qumulo API token from the Secret key named after the host it dials, or else from the key `token`.

## SecurityContextConstraints (openshift)

An SCC, OpenShift's object that says which security settings a pod may use, such as its user ID, host networking or privilege.

The chart's `openshift.enabled` is `auto` by default, which turns the OpenShift settings on when the Kubernetes cluster serves SecurityContextConstraints.

On OpenShift, each pod names its SCC in the annotation `openshift.io/required-scc`.

Unless you name another SCC, the controller pods use `restricted-v2`, or `hostnetwork-v2` with `controller.hostNetwork`.

## Service mode (driver)

The mode flag of the driver binary, which decides which CSI services it serves.

Its values are `controller`, `node` and `all`.

The chart sets the mode to `controller` for the controller image and to `node` for the node image.

See [How the driver works](concepts/how-the-driver-works.md).

## ServiceAccount (kubernetes)

The Kubernetes identity a pod runs as when it calls the Kubernetes API; RBAC bindings grant it permissions.

## Shared subdirectory (driver)

The default volume layout, chosen with `provisioningModel: shared-subdirectory`, in which each volume is a directory under one NFS export that an administrator created.

For the choice, see [Choose a volume layout](evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md).

## Sidecar (kubernetes)

A container that runs next to the driver container in the same pod and talks to it over the CSI socket.

The CSI sidecars watch the Kubernetes API for the driver, because the driver itself opens no watch.

See [How the driver works](concepts/how-the-driver-works.md).

## Snapshot (qumulo, kubernetes)

- **Qumulo snapshot**: a point-in-time copy of a directory tree on a Qumulo cluster.
- **Kubernetes VolumeSnapshot**: the Kubernetes object that asks the driver to take a snapshot of a PV. The chart's snapshot support is off by default.
- **Scheduled snapshot**: a Qumulo snapshot taken by a snapshot policy that the driver creates from the StorageClass `snapshotSchedule` parameter and names `csi-<volume>`.

## Snapshot policy (qumulo)

A Qumulo schedule that takes snapshots of a directory.

The driver creates one named `csi-<volume>` when the StorageClass sets `snapshotSchedule`.

## Split brain (driver)

Two copies of the same volume being writable at once.

The driver grades the relationship ERROR when it can see both ends.

## Stale mount (nfs)

An NFS mount whose file handle the server no longer honours, so every call on it fails with `ESTALE` or `ENOTCONN`.

When the node service is asked to mount a volume where a stale mount sits, it unmounts the stale mount and mounts afresh.

A running pod keeps its own view of the dead mount, so you delete the pod to move it onto the new mount.

## StatefulSet (kubernetes)

A Kubernetes workload whose pods keep stable names and each get their own claims from `volumeClaimTemplates`.

## StorageClass (kubernetes)

The Kubernetes object whose parameters tell the driver how to provision volumes, such as `server`, `basePath` and `provisioningModel`.

Its parameters cannot be changed afterwards. See [StorageClass parameters](reference/storageclass-parameters.md).

## subPath (kubernetes)

A field of a pod's volume mount that mounts one subdirectory of the volume instead of its root.

The kubelet creates a missing `subPath` directory itself.

## Tree delete (qumulo)

A Qumulo operation that removes a directory and everything under it.

The controller starts one when it deletes a volume. See [How the driver works](concepts/how-the-driver-works.md).

## TTL (dns)

Time to live: how long resolvers may cache a DNS record.

After it flips a record in a Route53 zone, the repoint tool waits one TTL before it scales the pods back.

Without a Route53 zone, the tool changes no record and does not wait.

## Volume (kubernetes, qumulo)

- **PV**: the Kubernetes PersistentVolume that a PVC binds to.
- **Qumulo directory with a quota**: the directory on the Qumulo cluster that the driver creates for the PV and gives a size limit.

## Volume context (kubernetes, driver)

A set of string pairs that the driver returns when it creates a volume and that Kubernetes stores in the PV.

The node service reads the server and the export path from it when it mounts the volume.

## Volume handle (driver)

The identifier the driver writes into a PV, in the form `<server>#<apiURL>#<realPath>`.

DeleteVolume, ControllerExpandVolume and CreateSnapshot parse it to find the Qumulo cluster and the volume's absolute path on it.

See [How the driver works](concepts/how-the-driver-works.md).

## VolumeAttachment (kubernetes)

The Kubernetes object that records a volume attached to a node.

The driver implements no controller publish call and the chart sets `attachRequired` to false, so no `VolumeAttachment` is created for its volumes.

## VolumeReplication (csi-addons)

The csi-addons object that protects one volume by default, or a whole shared-subdirectory class with one relationship when its `VolumeReplicationClass` sets `replicationScope` to `group`; it names a `VolumeReplicationClass` and a `replicationState`.

## VolumeReplicationClass (csi-addons, driver)

The csi-addons object that holds the replication settings shared by the volumes that name it, such as the peer Qumulo cluster and `replicationMode`.

The chart refuses a Helm upgrade that changes the parameters of an existing one.
