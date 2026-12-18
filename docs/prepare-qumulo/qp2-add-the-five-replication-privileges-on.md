---
title: 'Add the five replication privileges on both Qumulo clusters'
description: Give the role behind the driver's API token on each Qumulo cluster of a replication pair the five privileges that replication adds, and know what stops working without each one.
type: howto
areas: [replication, provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 32/47 found; 2 link-only; 12 open; 1 unchecked
---

# Add the five replication privileges on both Qumulo clusters

This page is for the Qumulo storage administrator who owns roles and tokens on both Qumulo clusters of a replication pair.
It shows how to add the privileges that replication needs on top of the privileges that provisioning needs.
For the terms, see the [glossary](../glossary.md).
To write the Kubernetes Secret that holds the two tokens, see [Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md).
For how Qumulo roles and access tokens work, see [[Q20]](https://docs.qumulo.com/administrator-guide/authorization-qumulo-core/managing-role-based-access-control-rbac.html "Qumulo: Managing role based access control rbac") and [[Q8]](https://docs.qumulo.com/administrator-guide/connecting-to-external-services/creating-using-access-tokens-to-authenticate-external-services-qumulo-core.html "Qumulo: Creating using access tokens to authenticate external services qumulo core").

## Why both Qumulo clusters

- Either Qumulo cluster can be the source after a failover.
- Each token therefore needs all five privileges.

## What each privilege is for

| Privilege | What stops working without it |
|---|---|
| `PRIVILEGE_REPLICATION_SOURCE_WRITE` | Creating, changing and starting a [replication relationship](../glossary.md#replication-relationship-qumulo) on the source end. |
| `PRIVILEGE_REPLICATION_TARGET_WRITE` | Authorizing, making writable, reconnecting and deleting the target end. |
| `PRIVILEGE_REPLICATION_REVERSE_RELATIONSHIP` | A [resync](../glossary.md#resync-and-reconnect-csi-addons-qumulo) cannot reverse the relationship. |
| `PRIVILEGE_SNAPSHOT_DIFFERENCE_READ` | A planned promote cannot confirm that its [drain](../glossary.md#drain-driver) finished. |
| `PRIVILEGE_TIME_READ` | Every [Info](../glossary.md#info-csi-addons) request fails. |

- The two `WRITE` privileges do not cover `PRIVILEGE_REPLICATION_REVERSE_RELATIONSHIP`; it must be added by itself.
- `PRIVILEGE_SNAPSHOT_READ` does not cover `PRIVILEGE_SNAPSHOT_DIFFERENCE_READ`.
- A planned promote makes the source copy read-only before it compares snapshots to confirm the drain.
- When the Qumulo cluster refuses that comparison, the promote fails with the gRPC code `Internal`.
  verify: that the csi-addons controller does not re-call a promote that failed with `Internal` with force.
- The source copy stays read-only until one of these runs:
  - a resync of the DR side, once it is set back to secondary and reads as a read-only target;
  - a promote of the frozen source side, once the peer reads as a read-only target.

  See [Recover from a half-done failover](../site-failure/dr14-recover-from-a-half-done-failover.md).
- `EnableVolumeReplication` also compares snapshots on the other Qumulo cluster when it re-protects a DR copy that an earlier disable left unpromoted.
- If that comparison fails, the driver refuses to re-protect the copy.

## What the role needs besides the five

- The privileges `PRIVILEGE_REPLICATION_SOURCE_READ` and `PRIVILEGE_REPLICATION_TARGET_READ` are part of the provisioning set, and every install needs them, even one that never replicates.
- A class that a `VolumeReplicationClass` names cannot drop `PRIVILEGE_SNAPSHOT_READ` and `PRIVILEGE_SNAPSHOT_WRITE`.
- A planned promote takes a [freeze](../glossary.md#freeze-driver) marker snapshot of the source copy.
- For the snapshot route that marker uses, the driver asks for `PRIVILEGE_SNAPSHOT_READ` and `PRIVILEGE_SNAPSHOT_WRITE`.
- A forced promote also freezes and drains the source when the source Qumulo cluster answers, so without those two it fails as well.
- During a resync after a failover, the driver re-links the volume's [snapshot policy](../glossary.md#snapshot-policy-qumulo) only when the `VolumeReplicationClass` sets `linkSnapshotPolicy`.
- That step runs after the relationship has been reversed.
- When the new source has no copy of the volume's snapshot policy, the driver recreates it there from the old source's schedule.
- For the snapshot policy routes, the driver asks for `PRIVILEGE_SNAPSHOT_POLICY_READ` and `PRIVILEGE_SNAPSHOT_POLICY_WRITE`.
- With `linkSnapshotPolicy`, add both to the role on each Qumulo cluster, including a DR Qumulo cluster that has no `snapshotSchedule` class.
  verify: that a Qumulo cluster answers `403` on the snapshot policy routes when the role lacks these two privileges.
- If that step fails, the relationship stays reversed, and a later resync re-applies the policy link before it reconnects.
- None of the built-in Qumulo roles matches the driver's privilege set exactly.
- Qumulo says `PRIVILEGE_REPLICATION_SOURCE_WRITE` grants the permission to access any data on a Qumulo cluster, regardless of file or directory permissions. [[Q27]](https://docs.qumulo.com/administrator-guide/replicating-data/creating-managing-continuous-replication-relationship.html "Qumulo: Creating managing continuous replication relationship")
- Qumulo says `PRIVILEGE_REPLICATION_TARGET_WRITE` grants the permission to authorize replication relationships to any target directory on a Qumulo cluster. [[Q27]](https://docs.qumulo.com/administrator-guide/replicating-data/creating-managing-continuous-replication-relationship.html "Qumulo: Creating managing continuous replication relationship")

## Steps

1. **Write down the two Qumulo clusters.** For Acme, the primary is `qumulo-a.acme.example.com` and the DR Qumulo cluster is `qumulo-b.acme.example.com`.
   You should now see two names, the same hosts you will use as keys in the Secret.

2. **Add the five privileges to the role on the primary Qumulo cluster.** Add them to the role behind the token the driver uses, next to the privileges that provisioning needs.
   You should now see the role on `qumulo-a.acme.example.com` list the five privileges.
   verify: how you add privileges to an existing role on the Acme Qumulo clusters.

3. **Do the same on the DR Qumulo cluster.** Add the same five privileges on `qumulo-b.acme.example.com`.
   You should now see the same five privileges on the role there.

4. **Make sure each token carries the role.** Mint a token for the user that holds the role if you have none yet.
   You should now see one token per Qumulo cluster.
   verify: whether a token already issued picks up privileges added to its role afterwards, or must be minted again.

5. **Put the tokens in the Secret.** Follow [Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md), which keys each token by the host the controller dials.

6. **Check the privileges with a first protected volume.** Follow [Confirm protection is working](../site-failure/dr6-confirm-protection-is-working.md).
   A first protected volume does not test `PRIVILEGE_REPLICATION_REVERSE_RELATIONSHIP`, which only a resync uses.
   It does not test `PRIVILEGE_SNAPSHOT_DIFFERENCE_READ` either, which a planned promote uses.
   To test those, and the snapshot policy step, run a planned promote and a resync on a test volume.
   verify: that a Qumulo cluster with a missing privilege answers `403` and names the privilege, and that the controller log shows it.

## If a privilege is missing

- The Qumulo REST API names the specific missing privilege in its `403` answer.
- The driver returns the Qumulo cluster's answer inside the error of the replication request that failed.
  verify: where the `VolumeReplication` shows that error.
- The `QumuloCSIPrivilegeMissing` alert is part of the chart's Prometheus rules, which `metrics.prometheusRule.enabled` turns on.
- The alert names the Qumulo cluster and the route that answered `403`.
- A `403` on setting an expiration on a [revert snapshot](../glossary.md#revert-snapshot-qumulo-driver) only logs a warning, and the operation goes on.
- A `403` on removing a freeze marker snapshot only logs a warning, and the operation goes on.
- Add the privilege it names to the role on that Qumulo cluster, then retry.
  verify: that the csi-addons controller retries the failed request by itself once the privilege is added.

## Where to go next

- [Create the replication Secret](../site-failure/dr2-create-the-replication-secret-one-token.md)
- [Open the replication path between the two Qumulo clusters](qp7-open-the-replication-path-between-the.md)
