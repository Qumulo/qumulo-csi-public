---
title: 'Check platform support (Kubernetes, OpenShift, distributions)'
description: Check that your Kubernetes version, OpenShift, distribution and node architecture fit the Qumulo CSI driver chart, and see which claims only a real Kubernetes cluster can confirm.
type: howto
areas: [chart]
requires: []
---

# Check platform support (Kubernetes, OpenShift, distributions)

This page is for the architect who decides whether the driver fits a platform. It states what the Helm chart proves at v0.1.6
and marks the rest as something to confirm on your own Kubernetes cluster. For the full list of floors and limits, see
[Supported features and limits](../reference/supported-features-and-limits.md#platform-floor-and-architectures).

## Steps

1. **Check the Kubernetes version.** The chart declares a Kubernetes floor of 1.35.0. It admits a version string with a build suffix.

2. **Check the Helm version.** See the platform floor table in
   [Supported features and limits](../reference/supported-features-and-limits.md#platform-floor-and-architectures).

3. **Check the node architecture.** The release images are built for `linux/amd64` and `linux/arm64`.
   The chart's OpenShift metadata lists `x86_64` and `aarch64`.

4. **Check your distribution.** The chart tests for the presence of an API, not for a distribution or a Kubernetes version.
   Nothing in the chart lists supported distributions.

5. **On OpenShift, leave `openshift.enabled` at its default.** The chart then turns OpenShift handling on when the
   Kubernetes cluster serves SecurityContextConstraints.
   See [Chart values: node, RBAC and tests](../reference/chart-values-node.md#rbac-and-openshift) for the values.

6. **Know what the chart adds on OpenShift.** It renders its own SecurityContextConstraints for the node pods.
   That one allows a privileged container and the host network.
   It grants the constraint to the node service account through a role that allows `use` of that one constraint.
   Each pod names the constraint it needs.

7. **Render offline with `openshift.enabled` set to `true`.** An offline render such as `helm template` sees no Kubernetes
   cluster, so `auto` cannot detect OpenShift there.

8. **Know the failure when the setting is wrong.** With `openshift.enabled` set to `false` on OpenShift, the node DaemonSet creates no pods.

## What the chart records about tested versions

The chart metadata records OpenShift 4.22 as the tested version.
