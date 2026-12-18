---
title: Check features and limits
description: Read what the Qumulo CSI driver supports and refuses before you commit to it, and the three choices to make before the first volume is provisioned.
type: howto
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 0/10 found; 5 link-only; 5 open
---

# Check features and limits

This page is for the architect who is deciding whether the driver fits a workload. It does not repeat the list of features and limits;
[Supported features and limits](../reference/supported-features-and-limits.md) owns it. This page says what to read there, in order.

## Steps

1. **Confirm the page describes your driver.** Qumulo's administrator guide documents a different, older driver. Read
   [Which driver this page describes](../reference/supported-features-and-limits.md#which-driver-this-page-describes) first.

2. **Read the capabilities.** [CSI capabilities the driver reports](../reference/supported-features-and-limits.md#csi-capabilities-the-driver-reports)
   lists what Kubernetes can ask of the driver.

3. **Match your workloads to the access modes.** See
   [Volume capabilities and access modes](../reference/supported-features-and-limits.md#volume-capabilities-and-access-modes).

4. **Check expansion, snapshots and clones.** See
   [Expansion, snapshots and clones](../reference/supported-features-and-limits.md#expansion-snapshots-and-clones).

5. **Check volume size and name limits.** See [Volume size and name](../reference/supported-features-and-limits.md#volume-size-and-name).

6. **Check protocols.** See [Protocols and Kerberos](../reference/supported-features-and-limits.md#protocols-and-kerberos).

7. **Check what a StorageClass may and may not set.** See
   [StorageClass restrictions](../reference/supported-features-and-limits.md#storageclass-restrictions).

8. **Make the three choices that cannot be changed on a volume later.** Each has its own page:
   [the volume layout](ev6-choose-a-volume-layout-shared-subdirectory.md),
   [DNS name or IP address](ev8-choose-addressing-before-provisioning-dns-name.md) and, if you will replicate,
   [the DR topology](ev7-choose-the-dr-topology-one-or.md).

Then read [Known issues and boundaries](../known-issues.md) for what works differently from what you would expect.
verify: the limits of the Qumulo cluster itself, such as the largest quota and the number of NFS exports, because the driver code sets no such maximum.
