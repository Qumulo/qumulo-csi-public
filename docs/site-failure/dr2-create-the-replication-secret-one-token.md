---
title: 'Create the replication Secret (one token per Qumulo cluster)'
description: Write one Kubernetes Secret that holds an API token for each Qumulo cluster, keyed by the host the controller dials, so replication works in both directions.
type: howto
areas: [replication, chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 46/57 found; 3 link-only; 8 open
---

# Create the replication Secret (one token per Qumulo cluster)

This page is for a platform administrator.
It shows how to write the one Secret that lets the driver reach both Qumulo clusters of a replication pair.
For the terms, see the [glossary](../glossary.md).
For the reasons behind the two-cluster layout, see [Choose the DR topology](../evaluate/ev7-choose-the-dr-topology-one-or.md).
Settle [addressing](../evaluate/ev8-choose-addressing-before-provisioning-dns-name.md) before you write the keys, because the keys follow the addresses.

## What the Secret does

- Either Qumulo cluster can be the source after a failover, so the Secret holds a token for each of them.
- Each entry of the chart's `volumeReplicationClasses` names this Secret with `secretName`.
- The chart writes that name into the [VolumeReplicationClass](../glossary.md#volumereplicationclass-csi-addons-driver) as the parameter `replication.storage.openshift.io/replication-secret-name`.
- The csi-addons controller reads the Secret and sends its contents with every replication call.
- The driver therefore stores no credential of its own.
- The driver keeps no fallback token: a replication call whose Secret has no token for the Qumulo cluster the volume lives on is refused.
- A replication call that carries the class and finds no token for the peer is refused as well.
- A Secret with one token per Qumulo cluster serves both directions, so you do not need one Secret for each class.

## Which host is the key

- Each key is the host of the REST endpoint the controller dials for that Qumulo cluster.

### Calls that carry the class

- Every replication call except the status request carries the class's parameters.
- For the Qumulo cluster the volume lives on, such a call dials the class's `apiUrl`, else the `apiUrl` the volume recorded when it was created, else `https://<server>:8000`.
- It reads the key named after that host, then a key named after the volume's `server`, then a key named `token`.
- For the peer, such a call reads only the key named after the host of the class's `targetApiUrl`, when the class sets one.
- With an IP address for `targetServer` and no `targetApiUrl`, the controller dials `https://<targetServer>:8000`, so the key is that address.
- A DNS name in `server` can move to the other Qumulo cluster at failover, so the chart requires the replication class's `apiUrl` whenever a StorageClass `server` is a DNS name.
- The chart also refuses a class whose `targetServer` is a DNS name and that sets no `targetApiUrl`.
- The chart refuses a `targetServer` that contains `://`, `:` or `/`.

### The status request

- A status request carries no class parameters, so it ignores the class's `apiUrl` and `targetApiUrl`.
- For the Qumulo cluster the volume lives on, it dials the StorageClass `apiUrl` the volume recorded, or `https://<server>:8000` when the StorageClass set none.
- It reads the key named after that host, then a key named after the volume's `server`, then a key named `token`, and is refused with `InvalidArgument` when none is there.
- From the source end, it finds the peer from the address the relationship recorded, which is the class's `targetServer` at the time replication was enabled.
- It reads only the key named exactly that address, and dials `https://<address>:8000`.
- With no such key, the status request still answers, but it does not consult the peer and reports no error about it.
- From the target end, the status request does not consult the peer.

### What this means for the Acme setup

- Pods mount the floating name `qumulo.acme.example.com`, which is the StorageClass `server`.
- Set the StorageClass `apiUrl` to the Qumulo cluster's own endpoint, such as `https://qumulo-a.acme.example.com:8000`, so status, expand and delete find the key `qumulo-a.acme.example.com`.
- Without it, those calls dial the floating name, find neither host key, and are refused unless the Secret has a `token` key.
- Each volume records the StorageClass `apiUrl` when it is created, and a StorageClass's parameters cannot change once it exists, so set `apiUrl` before you create the StorageClass.
- Set `targetServer` to the same host as `targetApiUrl`, such as `qumulo-b.acme.example.com`, so the status request finds the peer's key.
- Do not rely on the `server` and `token` fallbacks: expand and delete read only the dialled host and `token`, and never a `token` key for the peer.

## Steps

1. **Write down the two keys.** For Acme, the primary Qumulo cluster is `qumulo-a.acme.example.com` and the DR Qumulo cluster is `qumulo-b.acme.example.com`.
   The floating name `qumulo.acme.example.com`, which pods mount, is not a key.
   You should now see two host names, one for each Qumulo cluster, that match the hosts in `apiUrl` and `targetApiUrl`.

2. **Create a token on each Qumulo cluster.**
   Each token needs the privileges that provisioning needs, which already include `PRIVILEGE_REPLICATION_SOURCE_READ` and `PRIVILEGE_REPLICATION_TARGET_READ`.
   Replication adds five more, and both tokens need all five:
   `PRIVILEGE_REPLICATION_SOURCE_WRITE`, `PRIVILEGE_REPLICATION_TARGET_WRITE`, `PRIVILEGE_REPLICATION_REVERSE_RELATIONSHIP`, `PRIVILEGE_SNAPSHOT_DIFFERENCE_READ` and `PRIVILEGE_TIME_READ`.
   Without `PRIVILEGE_TIME_READ`, every status request fails.
   Without `PRIVILEGE_SNAPSHOT_DIFFERENCE_READ`, a planned promote cannot confirm that its drain finished.
   Without `PRIVILEGE_REPLICATION_REVERSE_RELATIONSHIP`, a resync cannot reverse the relationship.
   You should now see one token for each Qumulo cluster.
   verify: how you create a role with these privileges and a token for it on the Acme Qumulo clusters.

3. **Write the Secret.** Use the namespace the class will name, which is the release namespace unless the class sets `secretNamespace`.

   ```yaml
   apiVersion: v1
   kind: Secret
   metadata:
     name: qumulo-replication-tokens
     namespace: qumulo-csi
   stringData:
     qumulo-a.acme.example.com: <token created on the primary Qumulo cluster>
     qumulo-b.acme.example.com: <token created on the DR Qumulo cluster>
   ```

   You should now see a Secret with two keys, each named after a host.
   When the StorageClass sets `apiUrl` or uses an IP address as `server`, a Secret keyed by host needs no `token` key.

4. **Create the Secret in the Kubernetes cluster that runs the class.**
   Run `kubectl apply -f` on the file.
   You should now see the Secret in the namespace you chose.
   verify: with two Kubernetes clusters, that each one needs its own copy of the Secret.

5. **Name the Secret in the class.** Set `secretName` to `qumulo-replication-tokens`.
   The chart refuses a class without `secretName`.
   Set `secretNamespace` only when the Secret is not in the release namespace.
   Choose the name and namespace before you install the class, because they are class parameters and the chart refuses to change the parameters of an existing class.
   To move or rename the Secret later, give the class a new name, or delete the old class and install it again.
   To rotate a token, edit the Secret's contents in place and keep its name.
   verify: that the csi-addons controller sends the edited Secret contents on the next replication call after a rotation.
   The parameters are explained in [Create one replication class per direction](dr3-create-one-replication-class-per-direction.md).
   You should now see a class that names the Secret, and the host in its `apiUrl` and `targetApiUrl` matches a key in the Secret.

## If a key is missing

- A call that finds no token for the local Qumulo cluster is refused with an `InvalidArgument` error that names the array host.
- A call that finds no token for the peer is refused with an `InvalidArgument` error that says the Secret has no token for the peer host and that you should key it by that address.
- The fix in both cases is to add a key named after the host the error names, then retry.

## One Secret for other calls

- For the Qumulo cluster the volume lives on, expand and delete read the key named after the host they dial, and then a key named `token`.
- The host they dial is the one the volume recorded: the StorageClass `apiUrl`, or `server` when the StorageClass set no `apiUrl`.
- A StorageClass can therefore name this same Secret for expand and delete.
- Expand and delete carry no class parameters, so for a protected volume they read `targetServer`, `targetApiUrl` and `replicationDeletePolicy` from keys in the Secret itself.
- Without a `targetServer` key, they take the peer from the address the relationship recorded.
- They dial the Secret's `targetApiUrl`, or `https://<peer address>:8000` when the Secret has none, and read only the key named after that host.
- A `targetServer` key that holds a DNS name needs a `targetApiUrl` key beside it, or the call is refused with `InvalidArgument`.
- An expand of a replication source volume whose Secret has no token for the peer is refused with `FailedPrecondition`.
- A delete of a replication source volume is refused unless the Secret sets `replicationDeletePolicy` to `disable` or `disable-orphan`.
- With `replicationDeletePolicy` set to `disable`, the delete also needs the peer's token, and is refused with `FailedPrecondition` without it.
- With `replicationDeletePolicy` set to `disable-orphan`, the delete goes ahead without the peer and leaves the replica on the peer.
- A snapshot of a replication source volume asks the peer whether it holds the promoted copy, and is refused when the Secret has no token for the peer.
- The peer's key for a snapshot follows the same rules as for expand and delete, so a `VolumeSnapshotClass` for protected volumes can name this Secret too.
- verify: that a snapshot of a protected volume succeeds when its `VolumeSnapshotClass` names this Secret.

## Where to go next

- [Create one replication class per direction](dr3-create-one-replication-class-per-direction.md)
- [Protect selected volumes](dr4-protect-selected-volumes.md)
- [Understand what replication, recovery points and failover mean here](dr1-replication-recovery-points-failover.md)
