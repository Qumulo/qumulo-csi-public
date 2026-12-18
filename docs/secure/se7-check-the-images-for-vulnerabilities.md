---
title: 'Check the images for vulnerabilities'
description: List the images the chart pulls (the two driver images and every sidecar in values.yaml, pinned by tag and digest), list them from a rendered chart, and see what the project's own scans cover.
type: howto
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-16; v0.1.5 (258e7b8); 24/26 found; 2 open
---

# Check the images for vulnerabilities

This page is for a security reviewer who runs their own scanner over the images before the driver goes into production.
It says which [images](../glossary.md#image-driver) the chart pulls, how to list them from your own values, and what the project's own scans cover.
It makes no claim about scan results, because a result changes with the vulnerability database.
For where the images come from, see [Verify where the images came from](se8-verify-where-the-images-came-from.md).
For an air-gapped mirror of the same list, see [Install in an air-gapped environment](../install/in4-install-in-an-air-gapped-environment.md).
For an image that will not pull, see [Image pull failures](../fix/fx9-image-pull-failures.md).
The commands use the namespace `acme-apps`.

## 1. List the images from a rendered chart

Render the chart with your own values file and list every `image:` line.
Use the same values you install with, because the list depends on which sidecars you enable.

```bash
helm template qumulo-csi ./qumulo-csi-driver-0.1.5.tgz -n acme-apps \
  --values values.yaml | grep -E '^\s+image:' | sort -u
```

The project's air-gapped guide lists images this way.
verify: run the command on your own values and confirm that every image it prints is one you have scanned.

## 2. Know what the chart pulls

The two driver images are published under `ghcr.io/qumulo/qumulo-csi-public`.
Their tag is empty in `values.yaml`, and the chart then uses its `appVersion`.
Each sidecar image is pinned by tag and digest, in the form `<name>:<tag>@sha256:<d>`.
The chart says each digest is the multi-arch image index, so the pin covers `linux/amd64` and `linux/arm64`.

| Image | Rendered |
|---|---|
| `registry.k8s.io/sig-storage/csi-provisioner:v6.4.1` | By default. |
| `registry.k8s.io/sig-storage/csi-resizer:v2.3.1` | By default. |
| `registry.k8s.io/sig-storage/livenessprobe:v2.20.1` | By default. |
| `registry.k8s.io/sig-storage/csi-node-driver-registrar:v2.18.1` | By default. |
| `registry.k8s.io/sig-storage/csi-snapshotter:v8.7.1` | With `sidecars.snapshotter.enabled`, which is `false` by default. |
| `ghcr.io/qumulo/qumulo-csi-public/csi-addons-k8s-sidecar:v0.15.1-qumulo.2` | With `sidecars.csiAddons.enabled`, which is `false` by default. |
| `registry.k8s.io/sig-storage/csi-external-health-monitor-controller:v0.19.0` | With `sidecars.healthMonitor.enabled`, which is `false` by default. |
| `registry.access.redhat.com/ubi9/ubi-micro:9.9` | In the optional volume test, pinned by tag and digest. |

verify: run the listing in step 1 with each of those switches on, and confirm which of these images appear.
The volume test's readiness check uses the controller image, and not a separate image.
The chart says its values schema refuses an image with no tag and no digest, and the tag `latest`.

## 3. Know what the project's own scans cover

- The project's CI scans the two driver images it builds with Trivy.
- That scan gates on a fixable HIGH or CRITICAL finding, and the full scan is report-only.
- A separate CI job scans every digest-pinned image in `values.yaml`, including the optional sidecars and the volume test image.
- That job fails on a fixable HIGH or CRITICAL finding.
- Unfixed findings are not counted in that job.
- An image held on purpose is listed with an expiry in an exceptions file, and it is still scanned and printed.
- The exceptions file at this release holds one entry, for the health monitor sidecar `v0.19.0`.
- The release workflow builds both driver images and scans them before anything is published, and a fixable HIGH or CRITICAL finding fails the release.
- A scheduled workflow rescans the published driver images at 06:00 UTC every Monday.
- By default that workflow scans only the latest release.
- The scan of the other images reads them from `values.yaml`.
- The project's CI also runs `govulncheck` on the Go module dependencies.

verify: the scans run in the project's CI, so confirm on your own scanner that your findings match, because a scan result depends on the database date.
verify: confirm in your own registry mirror that each image digest you scan is the digest the chart pins.
