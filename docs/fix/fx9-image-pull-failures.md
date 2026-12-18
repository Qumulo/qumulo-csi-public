---
title: 'Image pull failures'
description: Find why a driver pod sits in ErrImagePull or ImagePullBackOff, from a private mirror without a pull Secret to a pull policy that cannot work for a locally loaded image, and fix it.
type: troubleshooting
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 14/26 found; 1 link-only; 11 open
---

# Image pull failures

This page is for a platform administrator or on-call SRE whose driver pods do not start because an image cannot be pulled.
For a disconnected site, see [Install in an air-gapped environment](../install/in4-install-in-an-air-gapped-environment.md).
For a proxy or a private certificate authority, see [Install behind a proxy, or with a private CA](../install/in7-install-behind-a-proxy-or-with.md).
For every image value, see [Chart values](../reference/chart-values.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- A pod of the driver's controller or node [image](../glossary.md#image-driver) shows `ErrImagePull` or `ImagePullBackOff`.
- verify: the exact status text and event wording the kubelet gives for each pull failure.

## Confirm

- List the driver pods: `kubectl -n qumulo-csi get pods`.
- Read the events of the failing pod: `kubectl -n qumulo-csi describe pod <pod>`.
- The event names the image reference that failed; compare it with the values you installed.
- The driver itself has not started, so its log holds nothing about the pull.

## The registry needs credentials

- The released images are on the GitHub Container Registry, and the chart says a pull of them needs no credentials.
- Cause: you point `image.controller.repository` or `image.node.repository` at a private mirror, and the pod carries no credential for it.
- Fix: create a `kubernetes.io/dockerconfigjson` Secret in the release namespace and list it under `image.pullSecrets` as an entry with a `name`.
- The chart passes `image.pullSecrets` to the controller pods and the node pods.
- You should now see the pods leave `ImagePullBackOff` on the next retry.

## The sidecar or test image is not in your mirror

- Cause: the chart runs more than the two driver images; each [sidecar](../glossary.md#sidecar-kubernetes) is a separate image pinned by tag and digest.
- The volume test pod uses one more image, set by the test image value.
- Fix: mirror every image the chart can run, then set each image value to the mirror; see [Install in an air-gapped environment](../install/in4-install-in-an-air-gapped-environment.md).
- Keep the digest when you mirror a sidecar, so the pin still names the same bytes.

## The tag does not exist in the registry

- Cause: `image.controller.tag` and `image.node.tag` are empty by default, which uses the chart's `appVersion`.
- A mirror that holds a different tag than the chart's `appVersion` fails the pull.
- Fix: copy that tag to the mirror, or set the tag value to the one the mirror holds.

## A locally loaded image is pulled from a registry

- Cause: an empty `image.controller.pullPolicy` or `image.node.pullPolicy` gives `Always` for a bare release tag.
- A digest, or a tag with a `-`, gives `IfNotPresent` instead.
- A locally built image has no registry in its name, so an `Always` pull has nowhere to fetch it.
- Fix: set the pull policy to `IfNotPresent` or `Never`, which the chart says a locally loaded image needs.

## The registry cannot be reached

- Cause: the node cannot reach the registry through the network, a proxy or a certificate authority.
- verify: whether a proxy or a private certificate authority for the container runtime is set on the node, outside the chart.
- Fix: see [Install behind a proxy, or with a private CA](../install/in7-install-behind-a-proxy-or-with.md).
