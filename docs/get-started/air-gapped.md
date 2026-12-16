# Install in an air-gapped environment

Installing on a cluster that cannot reach `ghcr.io`. The driver itself needs no
internet access at runtime — it talks only to the Qumulo cluster and the
Kubernetes API — so the whole problem is getting the two images and the chart
inside. All three are named after the release, `0.1.5` below; keep the tags
identical on your mirror, because the chart asks for the images of its own
release.

!!! note "On a disconnected OpenShift cluster"
    Mirror as described here, then redirect the cluster's pulls. Two kinds of
    mirror set are needed, because the chart does not reference every image the
    same way:

    - an **`ImageTagMirrorSet`** for the two driver images, which the chart
      pulls by tag;
    - an **`ImageDigestMirrorSet`** for the sidecars and the test image, which
      the chart pins by digest.

    Overriding `image.*.repository` and each `sidecars.*.image` (steps 3 and 4)
    does the same job without a mirror set, and is the simpler route if you are
    writing a values file anyway. See [Install on OpenShift](openshift.md) for
    the rest of the OpenShift install.

    If you use Red Hat's sidecar images (`values-openshift-4.22.yaml`, see
    [Install on OpenShift](openshift.md#use-red-hats-sidecar-images)), mirror
    those five from `registry.redhat.io` instead of the upstream ones. Add
    `--values qumulo-csi-driver/values-openshift-4.22.yaml` to the listing in
    step 3 to see them.

## 1. Mirror the images

From a host that can reach both registries:

```bash
# <-- EDIT: your registry
docker buildx imagetools create \
  -t registry.example.com/qumulo-csi-driver-controller:0.1.5 \
  ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller:0.1.5

docker buildx imagetools create \
  -t registry.example.com/qumulo-csi-driver-node:0.1.5 \
  ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node:0.1.5
```

!!! warning "Use `imagetools create`, not pull-and-push"
    `imagetools create` copies the multi-platform image as a whole. `docker
    pull` followed by `docker push` copies only your machine's platform, and an
    arm64 node then fails to start the node plugin with `no match for platform
    in manifest`.

Confirm both platforms arrived:

```bash
docker buildx imagetools inspect registry.example.com/qumulo-csi-driver-node:0.1.5 \
  | grep -E 'Digest|Platform'
```

### Through a true air gap

Where no host can reach both sides, move an OCI layout on media:

```bash
# outside
skopeo copy --all \
  docker://ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node:0.1.5 \
  oci-archive:qumulo-csi-driver-node-0.1.5.tar

# inside
skopeo copy --all \
  oci-archive:qumulo-csi-driver-node-0.1.5.tar \
  docker://registry.example.com/qumulo-csi-driver-node:0.1.5
```

`--all` is what carries every platform. Repeat for the controller image, for
every sidecar image ([step 3](#3-mirror-the-sidecar-images)), and for the chart
with `helm pull` ([step 2](#2-bring-the-chart-in)).

## 2. Bring the chart in

```bash
# outside: pull the published chart as a file
helm pull oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver --version 0.1.5 # <-- EDIT
```

Carry `qumulo-csi-driver-0.1.5.tgz` inside with the images. Pass `--version`
explicitly: without it Helm resolves whichever version the registry happens to
serve, which need not be the one you mirrored.

Pull the released chart rather than packaging the `charts/` folder, so the
chart you install is exactly the one that was released with the images you
just mirrored.

## 3. Mirror the sidecar images

Most of the chart's sidecar defaults point at `registry.k8s.io`, but not all of
them: the csi-addons sidecar is a Qumulo rebuild of upstream v0.15.1 and comes
from `ghcr.io`, alongside the driver images. The optional volume test pulls a
Red Hat UBI image from `registry.access.redhat.com`. An air-gapped cluster needs
every one of them mirrored. List exactly what your values file resolves to
rather than working from memory.

Do this with the chart you have already brought inside ([step 2](#2-bring-the-chart-in)),
so the listing itself needs no network:

```bash
helm template qumulo-csi ./qumulo-csi-driver-0.1.5.tgz \
  --kube-version 1.35.0 --values values.yaml \
  | grep -E '^\s+image:' | sort -u
```

Mirror each image the listing names, with the same `imagetools create` or
`skopeo copy --all` commands used for the driver images in
[step 1](#1-mirror-the-images). These are the chart's defaults for this
release:

| Sidecar | Default image (chart `0.1.5`) |
| --- | --- |
| `provisioner` | `registry.k8s.io/sig-storage/csi-provisioner:v6.4.1@sha256:9e76a2c599ffd7a66f08feeb62ddec61e3545eaa442f8f8f6a495569c0b06829` |
| `resizer` | `registry.k8s.io/sig-storage/csi-resizer:v2.3.1@sha256:d5b040c2f6ffb25127169feeb845aaf1fa3279e510d71fbebe386b5becc625cc` |
| `nodeDriverRegistrar` | `registry.k8s.io/sig-storage/csi-node-driver-registrar:v2.18.1@sha256:f847fb218cdf1d0f0fa79772ca6f46e11d25635eb49c06efb5dccd00b5245ef5` |
| `livenessProbe` | `registry.k8s.io/sig-storage/livenessprobe:v2.20.1@sha256:d06ac4f9242654f278d9c8a4e343b0516542bfc614218d469959c6428765e97f` |
| `snapshotter` | `registry.k8s.io/sig-storage/csi-snapshotter:v8.7.1@sha256:b534b99edb61a5f95e297da8e2a133d36e27ad098e2f643393986e86f093d425` |
| `healthMonitor` | `registry.k8s.io/sig-storage/csi-external-health-monitor-controller:v0.19.0@sha256:8aaa848b50f27a4d96dda8a267fe8d9d89e49877d126db22048c039688f12b57` |
| `csiAddons` | `ghcr.io/qumulo/qumulo-csi-public/csi-addons-k8s-sidecar:v0.15.1-qumulo.3@sha256:1f2f609868773690a3d22130dfd430eb5b37415af0f133842c6d1e078061c349` |
| `tests.image` (volume test) | `registry.access.redhat.com/ubi9/ubi-micro:9.9@sha256:9a20f9b755ac6d976f5259bc482b244d61afc340fd3b435f4465d5b4c7ba6d50` |

Then override each one. Each `image` is a **single, complete reference
string**, not an object:

```yaml
sidecars:
  provisioner:
    image: registry.example.com/sig-storage/csi-provisioner:v6.4.1@sha256:9e76a2c599ffd7a66f08feeb62ddec61e3545eaa442f8f8f6a495569c0b06829
  resizer:
    image: registry.example.com/sig-storage/csi-resizer:v2.3.1@sha256:d5b040c2f6ffb25127169feeb845aaf1fa3279e510d71fbebe386b5becc625cc
  nodeDriverRegistrar:
    image: registry.example.com/sig-storage/csi-node-driver-registrar:v2.18.1@sha256:f847fb218cdf1d0f0fa79772ca6f46e11d25635eb49c06efb5dccd00b5245ef5
  livenessProbe:
    image: registry.example.com/sig-storage/livenessprobe:v2.20.1@sha256:d06ac4f9242654f278d9c8a4e343b0516542bfc614218d469959c6428765e97f
  snapshotter:
    image: registry.example.com/sig-storage/csi-snapshotter:v8.7.1@sha256:b534b99edb61a5f95e297da8e2a133d36e27ad098e2f643393986e86f093d425
  healthMonitor:
    image: registry.example.com/sig-storage/csi-external-health-monitor-controller:v0.19.0@sha256:8aaa848b50f27a4d96dda8a267fe8d9d89e49877d126db22048c039688f12b57
  csiAddons:
    image: registry.example.com/qumulo-csi-public/csi-addons-k8s-sidecar:v0.15.1-qumulo.3@sha256:1f2f609868773690a3d22130dfd430eb5b37415af0f133842c6d1e078061c349

tests:
  image: registry.example.com/ubi9/ubi-micro:9.9@sha256:9a20f9b755ac6d976f5259bc482b244d61afc340fd3b435f4465d5b4c7ba6d50
```

!!! warning "Keep the tag, and copy the whole image index"
    A sidecar's `image` is used exactly as written. Unlike the driver images,
    nothing fills in a tag from the chart's version, so
    `registry.example.com/sig-storage/csi-provisioner` with no tag resolves to
    `:latest` — a tag your mirror almost certainly does not have, and the
    sidecar then fails to pull.

    The chart's defaults are pinned `<tag>@sha256:<digest>`, and the digest is
    what the kubelet pulls. `imagetools create` and `skopeo copy --all` copy the
    whole multi-arch index, so the digest is the same on your mirror and the
    references above work unchanged. A copy made any other way changes the
    digest: drop the `@sha256:` part of the override in that case, and accept
    that the pin is gone.

!!! tip "Override only the sidecars you run"
    `snapshotter`, `healthMonitor` and `csiAddons` run only when their features
    are enabled, and `tests.image` is pulled only if you set
    `tests.storageClass` to run the volume test. Mirroring them anyway costs
    little and means enabling a feature later does not strand you without an
    image.

## 4. Point the chart at your registry

```yaml
image:
  controller:
    repository: registry.example.com/qumulo-csi-driver-controller
  node:
    repository: registry.example.com/qumulo-csi-driver-node
  pullSecrets:
    - name: internal-registry
```

!!! tip "Pin the digest, not just the tag"
    A mirrored tag can be overwritten. Pinning makes an install reproducible:

    ```yaml
    image:
      controller:
        tag: "0.1.5@sha256:<digest>"
      node:
        tag: "0.1.5@sha256:<digest>"
    ```

## 5. Private CA

An air-gapped estate usually has its own CA for the Qumulo cluster's
certificate. That is fully supported and needs no public CA:

```bash
kubectl -n qumulo-csi create configmap qumulo-ca --from-file=ca.crt=ca.crt
```

```yaml
qumulo:
  insecureSkipTlsVerify: false
  caBundle:
    existingConfigMap: qumulo-ca
```

The chart mounts the ConfigMap on the controller and sets `SSL_CERT_FILE`.
The node plugin never calls the REST API, so it gets no CA mount.

## 6. Install

```bash
helm install qumulo-csi ./qumulo-csi-driver-0.1.5.tgz \
  --namespace qumulo-csi --values values.yaml
```

## What each component still has to reach

Nothing here needs the public internet. Each row is reachability *inside* your
estate.

| Thing | Reachability needed |
|---|---|
| Controller | Qumulo REST API (HTTPS), Kubernetes API |
| Node plugin | Qumulo NFS, the kubelet socket |
| Snapshots, replication | the relevant CRDs, installed from your own mirror |
| Metrics | your in-cluster Prometheus only |

## Next

- [Verify the installation](verify.md)
- [Image pull failures](../provision/troubleshoot.md#image-pull-failures)
