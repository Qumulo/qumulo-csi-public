---
title: Recovery point
description: What a recovery point is in the Qumulo CSI driver, how it is computed, what it says about data a failover can lose, and what it does not promise.
type: concept
areas: [replication, metrics]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 31/63 found; 1 link-only; 31 open
---

# Recovery point

A recovery point is the one number that tells a platform administrator or on-call SRE how far behind a replica is.
This page says what the number is, how to read it and what it does not promise.
For the other terms, see the [glossary](../glossary.md).

## What it is

A [recovery point](../glossary.md#recovery-point-qumulo-driver) belongs to one Qumulo replication relationship.

It is the start time of the last replication job that completed.

Qumulo stamps it, so it is a time on the clock of the Qumulo cluster that reported it.

A relationship that has never completed a job has no recovery point.

A freshly authorized relationship is in that state, and its target holds an empty directory.

## How the driver computes the age

The driver does not compute the recovery point; it reads it from the Qumulo cluster.

It keeps the age as a time difference: the current time minus the recovery point.

With `metrics.enabled`, the metric `csi_qumulo_replication_recovery_point_age_seconds` carries that difference in seconds.

The age is computed when Prometheus scrapes the metric, not when the driver last read the relationship.

A stored recovery point therefore ages on its own between reads.

The driver measures the age on the Qumulo cluster's clock once a status request has read that clock.

Before that, it measures the age on the controller's clock.

To do that it records the drift between its own clock and the Qumulo cluster's clock, and adds it back at each scrape.

If the recovery point lies in the future, because the two clocks disagree by more than the lag, the age is shown as zero.

A relationship with no recovery point has no series for this metric.

The driver updates the stored value when a replication call runs, not on a timer.

verify: the age on a real Qumulo cluster pair stays within a few seconds of the age you compute from the recovery point shown by Qumulo.

## What it means for data loss

A failover can lose the writes made after the recovery point.

The Qumulo make-target-writable call reverts the target directory to the latest recovery point.

Writes the source accepted after that point never reached the target, so a promote that skips the final sync does not have them.

When the source cannot be reached, the driver's promote asks for force.

With force, the driver skips the final sync and logs that the recovery point is the achieved RPO.

A planned promote freezes the source first and then drains it, so it is meant to lose nothing; see [Failover](../glossary.md#failover-qumulo-csi-addons-driver).

A frozen source drops writes it has already acknowledged, without an error.

## How it differs from RPO

[RPO](../glossary.md#rpo-general) is a target: how much data loss you accept, measured as time.

A recovery point is a state: how far behind the replica is now.

The driver's metric help text calls the age the RPO, which is the achieved RPO and not the target.

An age under your RPO target means the replica is inside the target at this moment.

It does not say the next failover will be.

The replication mode sets how large the age can be when everything is healthy; see [Choose a replication mode and the RPO it gives](../evaluate/ev9-choose-a-replication-mode-and-the.md).

In `continuous` mode the recovery point moves every few seconds when the relationship is idle.

In a policy-only mode the recovery point moves in steps of the snapshot policy interval.

A healthy policy-only relationship therefore has an age that climbs to about that interval before each step.

## How you see it

There are two places.

### The metric

`csi_qumulo_replication_recovery_point_age_seconds` is a gauge with the labels `relationship_id` and `role`.

The controller exports it.

The alert `QumuloCSIReplicationRecoveryPointStale` fires when the age is above its thresholds, scoped by mode and policy interval.

The chart value `metrics.prometheusRule.recoveryPointAgeSeconds` sets the age that counts as too far behind.

See [metrics reference](../reference/metrics.md).

Alert on the age and not on `csi_qumulo_replication_state`.

A target Qumulo cluster can report `ESTABLISHED` with no error while its source is dead.

### The VolumeReplication status

The driver answers the csi-addons replication info call with the recovery point as the last sync time.

It also reports the last job's duration and the bytes it moved.

The driver grades the relationship `HEALTHY`, `DEGRADED`, `ERROR` or `UNKNOWN`.

With no recovery point yet, the grade is `DEGRADED` with the note "initial sync: no recovery point yet".

An age over the class interval grades `DEGRADED`.

An age over three intervals grades `ERROR`.

The interval is graded only when the request carries the class parameters; without them the age is reported and not graded.

Inside a Qumulo blackout window the age is not graded, because lag is expected.

verify: which fields of the `VolumeReplication` status show the last sync time and duration, as the csi-addons sidecar copies them.

## What it does not mean

It is not a [snapshot](../glossary.md#snapshot-qumulo-kubernetes).

You cannot mount it, browse it or restore from it as a named object.

The Qumulo cluster identifies the snapshot a recovery point came from, but the driver uses that only to prove a job finished after a freeze.

It is not a guarantee.

It says how stale the replica was when last read, not what a failover will recover.

It does not say the replica is consistent with the source at that time for every application.

verify: application-level consistency of a promoted volume, tested with your workload.

It says nothing about the RTO, which the driver does not measure.

It does not stop moving after a failover.

A resync reverts the target directory to the recovery point and discards writes made there since.

Before a revert, the Qumulo cluster snapshots the directory as it was, and the driver gives that snapshot an expiry of seven days.

verify: the revert snapshot on a real Qumulo cluster exists and expires after seven days.
