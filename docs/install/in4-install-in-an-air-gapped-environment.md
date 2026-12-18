---
title: 'Install in an air-gapped environment'
description: Mirror the driver's chart and every image the chart can run to your own registry, point the chart at the mirror, trust a private certificate authority, and install without reaching the public internet.
type: howto
areas: [chart]
requires: ['in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 31/37 found; 3 link-only; 3 open
---

# Install in an air-gapped environment

This page is for a platform administrator whose [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes) cannot reach `ghcr.io`, `registry.k8s.io` or `registry.access.redhat.com`.
It brings the chart and its images into your own registry and installs from there.
Do [Install with Helm](in2-install-with-helm.md) for the values file and the Secret; this page covers only what changes.
For the terms, see the [glossary](../glossary.md).
The examples use the registry `registry.acme.example.com` and the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`.

## What the chart pulls

- The chart pulls two driver [images](../glossary.md#image-driver), a controller image and a node image.
- Each [sidecar](../glossary.md#sidecar-kubernetes) is a separate image, and the volume test is one more.
- The chart's defaults come from three registries.
- The values name the sidecar images and the test image as follows.

| Key | Default image, without its digest |
|---|---|
| `image.controller.repository` | `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller` |
| `image.node.repository` | `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node` |
| `sidecars.provisioner.image` | `registry.k8s.io/sig-storage/csi-provisioner:v6.4.1` |
| `sidecars.resizer.image` | `registry.k8s.io/sig-storage/csi-resizer:v2.3.1` |
| `sidecars.nodeDriverRegistrar.image` | `registry.k8s.io/sig-storage/csi-node-driver-registrar:v2.18.1` |
| `sidecars.livenessProbe.image` | `registry.k8s.io/sig-storage/livenessprobe:v2.20.1` |
| `sidecars.snapshotter.image` | `registry.k8s.io/sig-storage/csi-snapshotter:v8.7.1` |
| `sidecars.healthMonitor.image` | `registry.k8s.io/sig-storage/csi-external-health-monitor-controller:v0.19.0` |
| `sidecars.csiAddons.image` | `ghcr.io/qumulo/qumulo-csi-public/csi-addons-k8s-sidecar:v0.15.1-qumulo.2` |
| `tests.image` | `registry.access.redhat.com/ubi9/ubi-micro:9.9` |

- Every sidecar image in the table is written with a tag and a digest in the chart.
- The snapshotter, the health monitor and the csi-addons sidecar run only when you enable them.
- The volume test image runs only when you set `tests.storageClass`.
- The readiness test runs from the controller image, so it needs no further image.
- A sidecar's `image` is one complete reference string, and a reference with neither a tag nor a digest is refused, as is the tag `latest`.

## Steps

1. **Bring the chart inside.** Pull the published chart as a file on a machine that reaches `ghcr.io`, and carry the file in.

   ```sh
   helm pull oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver --version 0.1.5
   ```

   You should now have the file `qumulo-csi-driver-0.1.5.tgz` on the machine inside.
   verify: the file name that Helm writes for this chart version.

2. **List the images that your values resolve to.** Render the chart file that you carried in, so that the listing needs no network.

   ```sh
   helm template qumulo-csi ./qumulo-csi-driver-0.1.5.tgz \
     --kube-version 1.35.0 \
     --values values.yaml \
     | grep -E '^\s+image:' | sort -u
   ```

   You should now see one line for each image that your values make the release run.
   The chart renders a sidecar only when its feature is enabled, so list again after you enable one.
   verify: that the listing names every image your values need.

3. **Copy each image with its whole index.** Copy the driver images, the sidecars and the test image to your registry.

   ```sh
   skopeo copy --all \
     docker://ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node:0.1.5 \
     docker://registry.acme.example.com/qumulo-csi-driver-node:0.1.5
   ```

   The images are published for `linux/amd64` and `linux/arm64`, and the all-platforms option of `skopeo copy`, used in the command above, copies every platform.
   The chart's comment says that a mirror keeps a pinned digest only if it copies the whole index, for example with `skopeo` or `crane`.
   Where no host reaches both registries, copy to an archive on one side and from the archive on the other.
   You should now see each image in your registry under the tag that you copied.
   verify: with your registry's tool that each copy lists both platforms and the digest of its source.

4. **Create a pull secret, if your registry needs one.** The chart's `image.pullSecrets` takes a list of objects, each with a `name`.
   The Secret has the type `kubernetes.io/dockerconfigjson` and lives in the release namespace.
   The chart gives the list to the controller, the node pods and both test pods.
   You should now see the Secret in the namespace `qumulo-csi`.

5. **Give the controller the certificate authority of the Qumulo cluster.** A private authority needs a ConfigMap with the certificate in PEM form.

   ```sh
   kubectl -n qumulo-csi create configmap qumulo-ca --from-file=ca.crt=ca.crt
   ```

   The chart mounts that ConfigMap on the controller only, and points `SSL_CERT_FILE` at the file.
   The node plugin never calls the REST API, so it gets no certificate authority.
   You should now see the ConfigMap `qumulo-ca`.

6. **Point the values at your registry.** Add this to the values file of [Install with Helm](in2-install-with-helm.md).

   ```yaml
   image:
     controller:
       repository: registry.acme.example.com/qumulo-csi-driver-controller
     node:
       repository: registry.acme.example.com/qumulo-csi-driver-node
     pullSecrets:
       - name: acme-registry
   qumulo:
     caBundle:
       existingConfigMap: qumulo-ca
   sidecars:
     provisioner:
       image: registry.acme.example.com/sig-storage/csi-provisioner:v6.4.1
   tests:
     image: registry.acme.example.com/ubi9/ubi-micro:9.9
   ```

   Override each sidecar that step 2 listed in the same way, with its complete reference.
   An empty tag uses the chart's `appVersion`, so keep the driver images at the tag `0.1.5` in your registry.
   To pin an exact build, set `image.controller.tag` and `image.node.tag` to `0.1.5@sha256:<digest>`.
   `qumulo.caBundle.existingConfigMap` is refused together with `qumulo.insecureSkipTlsVerify`.
   You should now see the render of step 2 list only images from your registry.
   verify: that the listing of step 2, run again with these values, names no image outside your registry.

7. **Install from the chart file.**

   ```sh
   helm install qumulo-csi ./qumulo-csi-driver-0.1.5.tgz \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.
   On OpenShift, a mirror set can redirect pulls instead; the chart's comment says that an `ImageDigestMirrorSet` redirects the digest-pinned sidecar images.

8. **Run the tests.** Follow step 7 of [Install with Helm](in2-install-with-helm.md).
   The volume test needs the test image in your registry and a class whose export the nodes can mount.
   You should now see both tests pass.
   verify: that every pod pulled from your registry, with `kubectl -n qumulo-csi get pods` and the events of a pod that waits.

## Where to go next

- [Install with Helm](in2-install-with-helm.md)
- [Install on OpenShift](in5-install-on-openshift.md)
- [Chart values](../reference/chart-values.md)
