---
title: 'Replication setup errors: missing token key, 403 on a privilege, wrong peer'
description: Match the error a replication call returns, a missing token key in the Secret, a 403 for a missing Qumulo privilege, or a class that names the wrong peer, to its cause and its fix.
type: troubleshooting
areas: [replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 43/59 found; 16 open
---

# Replication setup errors: missing token key, 403 on a privilege, wrong peer

This page is for a platform administrator whose `VolumeReplication` does not enable, or whose replication calls fail right after setup.
For the Secret, see [Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md).
For the privileges, see [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).
For the class, see [Create one replication class per direction](../site-failure/dr3-create-one-replication-class-per-direction.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- A replication call fails with one of the messages below.
- verify: where the csi-addons controller shows the message, on the `VolumeReplication` or in the controller log.

## Missing token key for the Qumulo cluster

- Message: `the replication secret carries no token for array` followed by the host.
- The call is refused with `InvalidArgument`.
- Cause: the Secret has no key named after the host the controller dials, none named after the volume's `server`, and none named `token`.
- The driver keeps no fallback credential.
- Fix: add a key named after the host in the message, with the token minted on that Qumulo cluster.
- verify: that the csi-addons controller retries a call refused with `InvalidArgument`, so the call succeeds after the fix without recreating the `VolumeReplication`.

## Missing token key for the peer

- Message: `the replication secret carries no token for peer array` followed by the host and `key it by that address`.
- Cause: the Secret has no key named after the host of the peer endpoint, which is the host of `targetApiUrl`, or `targetServer` when that is an IP address.
- The peer's key is looked up by that host and by nothing else.
- Fix: add a key named after the host in the message.
- verify: that the csi-addons controller retries a call refused with `InvalidArgument`, so the call succeeds after the fix without recreating the `VolumeReplication`.

## 403 on a privilege

- Message: the call fails with `qumulo api` and the route, then `HTTP 403` and the class and text the Qumulo cluster gave.
- Cause: the token's role lacks a privilege.
- The driver passes on the Qumulo cluster's answer as it came and adds no privilege name to it.
- verify: that the Qumulo cluster's 403 answer names the missing privilege.
- The starter alert `QumuloCSIPrivilegeMissing` fires when 403 answers keep arriving for ten minutes on any route except resolving a file ID to a path and measuring a snapshot's data.
- Its description says the operation's error names the privilege.
- The missing-token message lists seven privileges for each replication token: the five replication privileges plus `PRIVILEGE_REPLICATION_SOURCE_READ` and `PRIVILEGE_REPLICATION_TARGET_READ`, which provisioning already needs.
- Fix: add the missing privilege to the role on the Qumulo cluster that answered; see [Add the five replication privileges](../prepare-qumulo/qp2-add-the-five-replication-privileges-on.md).
- A delete or expand can instead fail with `FailedPrecondition` and `may not read the replication relationship table`.
- The driver reads both relationship tables on every delete of a volume it still finds, and on every expand that grows a volume, before it knows whether the volume is protected.
- So a token without those two privileges blocks the delete and expand of unprotected volumes too.
- That token comes from the StorageClass's Secret, which the chart names for provisioning, delete and expand, not from the replication class.
- Fix for the relationship table: grant `PRIVILEGE_REPLICATION_SOURCE_READ` and `PRIVILEGE_REPLICATION_TARGET_READ` to that token's role.
- verify: whether a token already issued picks up privileges added to its role, or must be minted again.
- verify: that the csi-addons controller retries the failed call after the privilege is added.

## The class names the volume's own Qumulo cluster as the target

- Message: `the VolumeReplicationClass names` the target, `which is the array volume` it lives on, and `on this cluster the class must name the peer array`.
- The word cluster in that message means the Kubernetes cluster that runs the class.
- The call is refused with `InvalidArgument`, before the peer's token is read.
- Cause: the class names the same endpoint for the target as for the volume.
- The driver checks the token for the volume's own Qumulo cluster first, so a Secret that also lacks that key shows the missing-token message instead.
- The check compares the two endpoint URLs as text, ignoring case, so the same Qumulo cluster written two ways passes it and the call goes on to look up the peer's key.
- Fix: on each Kubernetes cluster, use the class for the direction that names the peer; see [Create one replication class per direction](../site-failure/dr3-create-one-replication-class-per-direction.md).

## The peer answers but holds no end of the relationship

- Message: `peer` and its host, `answered but lists no end of relationship`, and `The VolumeReplicationClass disagrees with the relationship: check targetbasepath and targetserver`.
- Cause: the class has a mistyped `targetBasePath`, or `targetServer` names a third Qumulo cluster.
- Fix: correct the class so that the peer is the Qumulo cluster that holds the replica, at the path where it lives.
- Create the corrected class under a new name, because the chart refuses to change the parameters of an existing class.
- verify: whether csi-addons accepts a changed class name on an existing `VolumeReplication`.

## The relationship is ENDED

- Message: `relationship` and its id, `is ENDED on`, and `the other end of the relationship was deleted on` the peer.
- Cause: the other Qumulo cluster deleted its end, so nothing replicates.
- Fix: delete the `VolumeReplication` and enable it again from the side whose copy is to be kept.
- Enable removes what remains of the ENDED relationship on both Qumulo clusters, then creates a new relationship into the peer's directory, which still holds the old copy.
- If that copy is writable, Enable refuses with `FailedPrecondition` and `refusing to protect volume`.
- If the peer refuses to authorize the new relationship, Enable fails with `FailedPrecondition` and `refused to authorize relationship`.
- That message suggests setting `allowNonEmptyTarget` to `"true"` in the class when the directory already holds data and overwriting it is intended, which takes a new class.
- verify: that the peer refuses to authorize a relationship into a directory that already holds data unless `allowNonEmptyTarget` is set.
- You should now see a relationship that is no longer ENDED.

## A class parameter is missing

- Message: `missing required VolumeReplicationClass parameter: targetserver`.
- Message: `a DNS name, so the VolumeReplicationClass must set apiurl`, when the volume's `server` is a DNS name, the class sets no `apiUrl`, and the volume recorded no `apiUrl` when it was created.
- Message: `is a DNS name, so targetapiurl is required`, when `targetServer` is a DNS name and the class sets no `targetApiUrl`.
- When the chart installs the class, it fails the render instead with `apiUrl is required because` a StorageClass `server` `is a DNS name`.
- For the peer, the chart fails the render with `is a DNS name, so targetApiUrl is required`.
- Fix: create a new class that sets the named parameter, because the chart refuses to change the parameters of an existing class.
- For a DNS name, use an endpoint that never moves between the Qumulo clusters.
- Point the `VolumeReplication` at the new class.
- verify: whether csi-addons accepts a changed class name on an existing `VolumeReplication`.
