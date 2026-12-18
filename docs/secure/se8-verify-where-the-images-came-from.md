---
title: 'Verify where the images came from'
description: State what the release workflow and Makefile show about where the driver images and chart are published, how they are signed or attested, and that no SBOM step exists, with a command to check the provenance.
type: howto
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 20/21 found; 1 open
---

# Verify where the images came from

This page is for a security reviewer who must show where the driver's [images](../glossary.md#image-driver) and chart were built and published.
It states only what the release workflow and the Makefile show at this release.
For the vulnerability scans, see [Check the images for vulnerabilities](se7-check-the-images-for-vulnerabilities.md).
For a mirror in a network with no internet, see [Install in an air-gapped environment](../install/in4-install-in-an-air-gapped-environment.md).
The examples use release `0.1.5`.

## 1. Know where the artifacts are published

- The release publishes the controller image as `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller:<VERSION>`.
- It publishes the node image as `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node:<VERSION>`.
- It publishes the chart as an OCI artifact at `oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver`.
- The release builds both images for `linux/amd64` and `linux/arm64`.
- The release pushes one manifest list for each image.
- The Makefile checks that every platform is present in the pushed manifests of the controller and node images.

## 2. Check the signed provenance

The release workflow runs `actions/attest-build-provenance` for the controller image, the node image and the chart.
The workflow's notes say this signs a SLSA provenance statement with Sigstore, keyless, tied to the workflow run.
The workflow's notes say the statement is pushed next to the artifact.
The attestations are bound to the digest of the manifest list of each image.
The csi-addons sidecar that the chart pins is attested by its own workflow.

Verify an image with the GitHub CLI.

```bash
gh attestation verify oci://ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller:0.1.5 \
  --owner Qumulo --source-ref refs/tags/v0.1.5
```

The workflow's notes give the same `gh attestation verify` command, with the owner `Qumulo` and the release tag as the source ref.
verify: run the command on a published image and confirm it passes, because the workflow cannot show that an attestation exists in the registry.

## 3. Know what ties an image to a tag

- The release workflow runs only from a tag named `v<VERSION>`, and refuses any other ref.
- It refuses a `VERSION` that is already published.
- It requires a dated section for `VERSION` in the changelog.
- The workflow's notes say the job runs in an environment named `release` with required reviewers, so a tag push alone cannot publish.
- The GitHub Release carries the packaged chart and a checksums file.
- The checksums file records the image and chart digests that the attestations are bound to.
- The Dockerfile pins the Go build image by digest.
- The Dockerfile pins the UBI base images by digest.
- Every sidecar image in `values.yaml` is pinned by tag and digest.
- A release refuses an image the chart pins that cannot be pulled with no credentials.

## 4. What the release does not show

The release workflow and the Makefile have no step that generates or attaches an SBOM.
The release workflow and the Makefile have no step that signs an image with a key, and the only signing step is the provenance attestation above.
The chart pins the third-party sidecars by digest.
verify: ask the project whether an SBOM or another signature is published outside the release workflow, because none is produced at this release.
verify: confirm that nothing in the chart checks a signature or attestation of the third-party sidecars, because the chart only pins their digests.
verify: confirm on your admission controller whether it can verify the Sigstore attestation on pull, because the chart does not enforce it.
