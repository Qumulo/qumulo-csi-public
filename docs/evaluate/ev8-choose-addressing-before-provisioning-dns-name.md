---
title: 'Choose addressing before provisioning: DNS name or IP address'
description: Set each StorageClass server to a DNS name you control, with an IP address as the fallback, before the first volume is provisioned.
type: howto
areas: [provisioning, replication, repoint]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 20/24 found; 4 open
---

# Choose addressing before provisioning: DNS name or IP address

Every [StorageClass](../glossary.md#storageclass-kubernetes) names the Qumulo cluster its volumes live on in its `server` parameter. Choose that value before the
first claim is provisioned: use a DNS name you control, and an IP address only where a name is not possible. This page
is for the platform administrator or architect who writes the StorageClasses. For what happens at failover with each
choice, see [Which failover applies to you](../decisions/which-failover-applies.md).

## Why the choice is made once

- The driver writes `server` into each volume's [handle](../glossary.md#volume-handle-driver), `<server>#<apiURL>#<realPath>`. The handle is
  immutable for the life of the PersistentVolume.
- Each snapshot handle carries `server` and the REST endpoint in the same way, so existing VolumeSnapshotContents keep the old value too.
- With the chart, a Helm upgrade that changes the parameters of an existing class fails.
- The failure tells you to keep the old value, give the class a new name, or delete the old class with kubectl once
  nothing uses it; PersistentVolumes are kept.
- That check needs a live Kubernetes API server, so `helm template` and a client-side dry run do not fail.
- So changing `server` later affects only new volumes. Volumes already provisioned keep the old value.

## Steps

1. **Pick a [DNS name](../glossary.md#dns-name-dns) for `server`.** Use a name you control and can point at the [peer](../glossary.md#peer-driver) Qumulo cluster, for example
   `qumulo.acme.example.com`. With a DNS-named `server`, failover changes nothing in Kubernetes: you flip the record,
   wait one [TTL](../glossary.md#ttl-dns) and recreate the pods, and the same PVC comes back on the same PV. verify: on a real Qumulo cluster pair,
   that a pod recreated after the TTL mounts the peer Qumulo cluster.
   [Promote](../glossary.md#promote) the peer's copy before you recreate the pods.
   Every read-write publish writes a probe file, so a pod on a copy that is still a read-only replica does not start.
   Its publish fails with `replica is read-only; promote before publishing`.
   Do not clear that by moving the [VolumeReplication](../glossary.md#volumereplication-csi-addons) through secondary with `autoResync`: the resync discards every write
   made since the failover.

2. **Use an IP address only as the fallback.** With an IP address in `server`, each claim must be deleted and
   re-bound to a [mirrored PV](../glossary.md#mirrored-pv-driver) at failover, because the PV cannot be edited. The driver treats any value that
   parses as an IP address as an address, and anything else as a name.

3. **Check the value's shape.** `server` must be a bare hostname or IPv4 address. It must not be a URL,
   contain `/`, or contain `:`. So it carries no port, and IPv6 addresses are not supported in this
   release. It may be at most 253 characters. The chart refuses a URL, a `/`, a `:` or a malformed
   name at install. The chart does not check the length: an over-long value installs, and the
   driver refuses it when the first claim is provisioned. The driver also refuses a bad shape when a volume
   is provisioned from a class written by hand.

4. **Decide whether the class needs `apiUrl`.** Without it, the controller calls the REST API at
   `https://<server>:8000`. Set `apiUrl` when REST is not served at that address, for example when NFS
   runs on a tenant network and REST only on the management tenant. `apiUrl` must start with `https://`
   and must not contain `#`. For a DNS-named `server`, point `apiUrl` at an endpoint that never moves: an IP
   address, or a per-array name such as `qumulo-a.acme.example.com`.

5. **If you will replicate, set the fixed endpoints on the [VolumeReplicationClass](../glossary.md#volumereplicationclass-csi-addons-driver) too.** With the chart, the class
   needs `apiUrl` when any StorageClass `server` in the release is not an IPv4 address. The driver itself
   refuses a replication request for a DNS-named volume when neither the replication class nor the volume handle
   carries an endpoint; the status query `GetVolumeReplicationInfo` is the exception. `targetApiUrl` is
   required when `targetServer` is a DNS name.
   Class parameters are immutable, so set these endpoints before you create the class.
   With the chart, an upgrade that changes the parameters of an existing VolumeReplicationClass fails.
   The class's `apiUrl` takes precedence over the endpoint recorded in the volume handle.
   So a replication class shared by StorageClasses on different Qumulo clusters calls one Qumulo cluster for all of
   their volumes; give each Qumulo cluster its own replication class.

6. **Match the TLS certificate and the token to the address the controller calls.** To verify TLS, the Qumulo cluster's
   certificate needs a subject alternative name that matches how the driver addresses the Qumulo cluster: a `DNS:` entry for
   a name, an `IP:` entry for an address. Outside replication requests, the controller looks up the
   token under the host it calls, then under the plain `token` key.
   For a replication request, the local Qumulo cluster's token may also be keyed by the volume's `server`.
   The peer's token is read only from the key named after the host the controller calls for the peer, with no
   fallback to `token`.
   A replication Secret without that key fails with `carries no token for peer array`.
   verify: that the certificate on the Acme Qumulo cluster carries the entry for the host in
   `apiUrl`, or in `server` when `apiUrl` is unset.

7. **Know what a name gives up on a tenant-scoped class.** When the class names a tenant and `server` is an IP
   address, the driver reads the Qumulo cluster's networks before creating anything.
   It refuses the claim when `server` is a floating address of another tenant and not of the class's tenant.
   When it cannot determine the tenant's floating addresses, it logs a warning and does not refuse.
   An address that is in no tenant's floating addresses is not refused either.
   When `server` is a DNS name, the driver does not resolve it and skips this check. verify: that the name
   resolves to the tenant's network from every node.

8. **Create the class and confirm the value.** Check the `server` each class carries, and the `server` each existing
   PV records in its volume attributes:

   ```sh
   kubectl get storageclass <class> -o jsonpath='{.parameters.server}'
   kubectl get pv -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.csi.volumeAttributes.server}{"\n"}{end}'
   ```

   Check whether each PV's handle records a fixed REST endpoint, the middle field of `<server>#<apiURL>#<realPath>`:

   ```sh
   kubectl get pv -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.csi.volumeHandle}{"\n"}{end}'
   ```

   An empty middle field means the endpoint is the default for that `server`, `https://<server>:8000`.

## After a DNS flip

When the StorageClass set `apiUrl` to a fixed endpoint, a handle minted on the source Qumulo cluster still names the
source's REST endpoint after the record is flipped.

When the handle's endpoint field is empty, the controller works the endpoint out from `server` on each call, as
`https://<server>:8000`. For a DNS-named `server`, that call reaches whichever Qumulo cluster the
record names after the flip. verify: that expansion of a volume with an empty endpoint field reaches the peer Qumulo cluster after a flip.

For a protected volume with a fixed-endpoint handle whose peer holds the promoted copy, expansion, snapshots and deletion are then refused with
nothing changed. verify: which operations fail on your classes after a flip, and that demoting the old side
clears them.

The refusal names two ways out: [demote](../glossary.md#demote-csi-addons-driver) this side by setting its VolumeReplication to secondary, or re-point the
PV to the peer with the [repoint tool](../glossary.md#repoint-tool-driver).

The controller can see that the peer holds the promoted copy only when the request's Secret has the peer's token,
keyed by the host the controller calls for the peer.

Without that token, expansion and snapshots are refused with a message that asks you to add the peer's token to the
Secret.

Without that token, deletion is not refused by this check, and the volume's replication delete policy decides.
