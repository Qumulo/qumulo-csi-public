---
title: Read the known issues and the boundaries that are not defects
description: Read the driver's known defects and its deliberate boundaries before you adopt it, and decide which ones touch your design.
type: howto
areas: [provisioning, replication]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 2/10 found; 2 open; 6 unchecked
---

# Read the known issues and the boundaries that are not defects

This page is for the architect who is evaluating the driver at v0.1.5. [Known issues and boundaries](../known-issues.md) owns the facts.
This page says which entries to read for which design choice. The two parts differ: a defect is a behaviour the maintainers know goes wrong,
and a boundary is deliberate, so a workaround does not remove it.

## Steps

1. **Read the defects first.** See [Defects the maintainers know](../known-issues.md#defects-the-maintainers-know).

2. **If you plan dedicated exports, read the dedicated-export defect.** See
   [A dedicated export is refused when an ancestor export exists](../known-issues.md#a-dedicated-export-is-refused-when-an-ancestor-export-exists), which applies under NFSv4.
   Compare it with the layout choice in [Choose a volume layout](ev6-choose-a-volume-layout-shared-subdirectory.md).

3. **If you plan to replicate, read the replication defects.**
   - [A frozen source drops appends to files that are already open](../known-issues.md#a-frozen-source-drops-appends-to-files-that-are-already-open)
   - [Enabling replication again after a Disable can be refused](../known-issues.md#enabling-replication-again-after-a-disable-can-be-refused)
   - [The driver reads whole tables where the Qumulo API has no lookup](../known-issues.md#the-driver-reads-whole-tables-where-the-qumulo-api-has-no-lookup)

4. **Read the boundaries that are not defects.** See [Boundaries that are not defects](../known-issues.md#boundaries-that-are-not-defects).

5. **Decide for each entry whether your workload meets it.** An entry that does not touch your design needs no action.
   The page promises no fix and no date, so plan with the behaviour as written.

For what a failover can lose, see [Failover versus failback](../concepts/failover-versus-failback.md).
