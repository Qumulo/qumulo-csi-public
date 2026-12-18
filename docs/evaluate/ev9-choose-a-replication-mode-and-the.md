---
title: Choose a replication mode and the RPO it gives
description: Pick continuous, policy or policy+continuous replication for each VolumeReplicationClass, and set the alert that tells you when the recovery point falls behind.
type: howto
areas: [replication, chart, metrics]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 18/18 found
---

# Choose a replication mode and the RPO it gives

Each [VolumeReplicationClass](../glossary.md#volumereplicationclass-csi-addons-driver) sets one [replication mode](../glossary.md#replication-mode-driver) for every volume it protects. The mode decides how often the
copy on the [peer](../glossary.md#peer-driver) Qumulo cluster catches up, and so how much data a failover can lose (the [RPO](../glossary.md#rpo-general)). This page is for the
architect who designs the DR layout. Choose the mode before the first volume is protected, because the class cannot
be edited afterwards. For the choice of DNS name or IP address, see
[Choose addressing before provisioning](ev8-choose-addressing-before-provisioning-dns-name.md).

## What the code proves and what it does not

The driver passes the mode to Qumulo and reports how old the recovery point is. It does not decide how fast Qumulo
replicates. So every RPO figure below is a target to measure on your own Qumulo clusters, not a guarantee from the driver.
The [recovery point](../glossary.md#recovery-point-qumulo-driver) is the start time of the last replication job that completed, by the clock of the Qumulo cluster; see [Recovery point](../concepts/recovery-point.md).

## The three modes

| `replicationMode` | Sent to Qumulo as | What moves the recovery point |
|---|---|---|
| `continuous` (default) | `REPLICATION_CONTINUOUS` | Changes as they land. verify: the RPO on an idle and on a busy Acme volume. |
| `policy` | `REPLICATION_SNAPSHOT_POLICY` | Only a linked policy snapshot that has replicated. verify: that the recovery point steps once per schedule interval. |
| `policy+continuous` | `REPLICATION_SNAPSHOT_POLICY_WITH_CONTINUOUS` | Both. verify: that the RPO matches `continuous` while policy snapshots also cross. |

An empty `replicationMode` means `continuous`. Any other value is refused, both by the driver and by the
chart at install.

## Steps

1. **Pick the mode from the RPO you need.** Use `continuous` when you need the smallest RPO and do not need the
   [snapshots](../glossary.md#snapshot-qumulo-kubernetes) on the peer. Use `policy` when an RPO of one snapshot interval is enough. Use `policy+continuous` when
   you want both a small RPO and the scheduled snapshots on the peer. verify: on an Acme Qumulo cluster pair, the
   recovery-point age each mode holds under your write load.

2. **For a policy mode, give the volumes a snapshot schedule.** The StorageClass `snapshotSchedule` parameter
   attaches a Qumulo [snapshot policy](../glossary.md#snapshot-policy-qumulo) to each volume. The driver names that policy `csi-<volume>`. A volume
   on a class without `snapshotSchedule` gets no policy. A complete value reads, for example,
   `daily@02:00,keep=7days,tz=UTC`. There is no hourly form; write `every=1h`.

3. **Set `linkSnapshotPolicy: "true"` on a policy-mode class.** It links the volume's `csi-<volume>` policy to the
   relationship, so its snapshots replicate. It needs `policy` or `policy+continuous`. The chart refuses
   it with `continuous` at install. When the volume has no such policy, the driver logs a warning and creates
   the relationship without a link. The driver does not refuse `policy` without `linkSnapshotPolicy`, and then
   links no policy. verify: what a `policy` relationship with no linked policy replicates on your Qumulo
   version.

4. **Write the class.** With the chart, an entry in `volumeReplicationClasses` looks like this. `apiUrl` and
   `targetApiUrl` are needed here because the servers are DNS names. The chart requires `targetApiUrl`
   when `targetServer` is a DNS name. It requires `apiUrl` when any entry in `storageClasses` has a DNS-name
   `server`, not only the classes this replication class serves. The chart also refuses a
   `volumeReplicationClasses` entry unless `sidecars.csiAddons.enabled=true`, and, on a live Kubernetes cluster,
   unless the csi-addons CRD for `replication.storage.openshift.io/v1alpha1` VolumeReplicationClass is served.

   ```yaml
   volumeReplicationClasses:
     - name: acme-to-dr-hourly
       targetServer: qumulo-dr.acme.example.com
       targetApiUrl: https://qumulo-dr-a.acme.example.com:8000
       apiUrl: https://qumulo-prod-a.acme.example.com:8000
       replicationMode: policy
       linkSnapshotPolicy: true
       secretName: acme-replication-tokens
   ```

5. **Set `schedulingInterval` with the lag it grades in mind.** It sets how often the csi-addons controller polls
   the replication status. It defaults to `5m`. When a health check carries the class's parameters, the
   driver also uses it as the lag threshold. A recovery point older than one interval marks the relationship
   degraded. One older than three intervals marks it failed. Lag is not graded before the first
   recovery point, which reports the initial sync as degraded, or inside a blackout window of the Qumulo
   replication schedule. The status call `GetVolumeReplicationInfo`
   passes no class parameters, so that call does not grade lag.

6. **Turn on the recovery-point alert.** The chart's PrometheusRule is off by default. Its
   `QumuloCSIReplicationRecoveryPointStale` alert fires on recovery-point age, after 10 minutes over the
   threshold. The age is computed at each scrape and is absent until the first job completes.
   Set the thresholds to the RPO you chose:
   - `recoveryPointAgeSeconds`, default `900`, for `continuous` and `policy+continuous`.
   - `policyModeRecoveryPointAgeSeconds`, default `5400`, for `policy`. For a daily schedule, the chart
     suggests about `129600`.
   - `unknownModeRecoveryPointAgeSeconds`, for a controller that sees only the target end. Unset, it takes the
     policy-mode value. Only the source end reports the mode.
   - Once the controller has read a policy's schedule, the threshold becomes `policyIntervalFactor` (default `1.5`)
     times that interval, and never less than `recoveryPointAgeSeconds`.

7. **Plan the failover drain for `policy`.** Before a planned promote, the driver freezes the source and switches a
   policy-only relationship to `policy+continuous` for the drain. A demote of a policy-only source does the
   same. A resync puts the class's mode back. verify: how long the drain of a `policy` Acme volume takes,
   since it carries everything written since the last snapshot.

8. **Treat the mode as fixed.** The chart refuses a Helm upgrade that changes the parameters of an existing
   VolumeReplicationClass. To change the mode, create a class with a new name. verify: what happens to an
   existing relationship when its VolumeReplication is moved to a class with another mode.
