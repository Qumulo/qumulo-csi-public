# Changelog

All notable changes to the Qumulo CSI Driver are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Each release covers the driver images and the Helm chart together: the chart
`version` and `appVersion` track the driver version.

## [Unreleased]

### Changed

- Documentation: the pages under `docs/` are replaced by a task-based doc set
  (install, storage classes, volumes, snapshots, site failure, monitor,
  secure, maintain, fix), updated for 0.1.6. The old page addresses redirect
  to their new pages on the published site, and every link from the chart,
  the README and the code now points at the new pages.

## [0.1.6] - 2026-12-18

A security and fixes release: Go, x/net and UBI base-image CVE fixes,
optional Red Hat sidecar images for OpenShift 4.22, faster bulk deletes on
large clusters, and per-install dashboards. See Added, Changed, Fixed and
Security.

### Added

- `values-openshift-4.22.yaml`, shipped in the chart, switches the five CSI
  sidecars (provisioner, resizer, snapshotter, registrar, livenessprobe) to
  Red Hat's OpenShift 4.22 builds from `registry.redhat.io`, pinned by digest.
  It changes only the images. See Install on OpenShift.

### Changed

- The controller and node now log the volume or snapshot ID at the default
  log level for publish, unpublish, expand and snapshot calls, so a failure
  can be traced to its volume without raising the log level.

### Fixed

- Deleting many volumes at once no longer stalls on large clusters. Every
  `DeleteVolume` read the whole PersistentVolume list for its ownership checks,
  so 100 parallel deletes on a cluster of 10,000 PVs sent 2,000 requests
  through a 20-a-second client and each ran past csi-provisioner's 60 s
  timeout; 9 of 10,000 volumes were deleted in 4 hours. Callers waiting at the
  same moment now share one list (one that started after they arrived, so the
  checks are as fresh as before), and the PersistentVolume client has its own
  limit of 50 requests a second, burst 100.
- A PersistentVolume list that fails or times out no longer says the
  controller's ServiceAccount needs list permission; that is said only when
  the API answers Forbidden.
- The read-only volume docs (chart README, mount options, troubleshooting,
  supported features) said a read-only publish is refused whenever the NFS
  superblock is read-write. The driver accepts it when the request itself is
  read-only (`readOnly: true` on the pod's `persistentVolumeClaim` volume or
  on the PV), as when the same export is already mounted read-write on the
  node. The docs now say so, and recommend `readOnly: true` on the pod's
  volume as well as on its `volumeMount`, since the `volumeMount` flag alone
  does not reach the driver.

- Each install's dashboard now has its own uid and title,
  `qcsi-<namespace>-<release>` and `Qumulo CSI driver (<namespace>/<release>)`.
  Before, every install shipped the uid `qumulo-csi-driver`, so a second
  release, or a second cluster importing into one Grafana, overwrote the
  first. Set them with the new `metrics.dashboard.uid` and
  `metrics.dashboard.title`. A bookmark to the old uid needs updating once.
- Every dashboard panel is now filtered by a new **Install** selector, which
  picks an install by its namespace, so a Prometheus that scrapes several installs no
  longer adds them up. The array selector variable is renamed from `cluster`
  to `array`, so the OpenShift console no longer labels it "Cluster"; a saved
  link with `var-cluster` needs `var-array` instead.

- With `controller.hostNetwork: true`, a `controller.affinity` of your own
  (for example a node affinity alone) no longer drops the required
  anti-affinity that keeps the controller replicas on different nodes. Two
  host-network replicas on one node bind the same node ports, and the second
  crash-loops. The chart now adds that term to your affinity, keeps every rule
  you set, and does not add it twice when you already have it. Without
  `hostNetwork`, `controller.affinity` is still passed verbatim.

### Security

- Go 1.27.4 → 1.27.5 and `golang.org/x/net` v0.62.0 → v0.64.0, for the
  `net/http`, `encoding/json` and `mime/multipart` advisories GO-2026-7037,
  -7038, -7039, -7049, -7051 and -7052 that govulncheck reports.
- The csi-addons sidecar is now `v0.15.1-qumulo.3`: upstream v0.15.1 rebuilt
  with Go 1.27.5 and `golang.org/x/net` v0.64.0, which clears the same Go and
  x/net CVEs from both of its binaries.
- The UBI 9 base images move to Red Hat's December 2026 builds, for glibc
  CVE-2026-136270: the driver images, the csi-addons sidecar recipe and the
  helm test's volume image (`tests.image`).
- The five upstream sidecars report HIGH Go findings (CVE-2026-97044, -97047,
  -97048, -97049, -97053) that no upstream release fixes yet. The image scan
  holds them as exceptions until 2027-01-15.

## [0.1.5] - 2026-12-08

A dashboard release: the bundled dashboard now draws in the OpenShift
console, and a new metric lists the configured arrays. See Added, Changed and
Fixed.

### Added

- New metric `csi_qumulo_array_info{cluster}`, one series per array this
  driver's StorageClasses provision against. The controller reads it from the
  class parameters at start and every 5 minutes, with no credential and no
  call to the array, so it exists before any volume is created and on an idle
  cluster. It says an array is configured, not that it is reachable.

### Changed

- The `helm test` volume check now runs in `ubi9/ubi-micro:9.9` instead of
  `ubi9/ubi-minimal:9.9`. Every `ubi-minimal` 9.9 build ships libzstd
  `1.5.5-1.el9`, which has a fixable HIGH CVE (CVE-2026-124851); `ubi-micro`
  carries no libzstd and has the shell, `cat` and `sync` the check needs.
  Air-gapped installs mirror the new image instead of the old one.
- The dashboard's array selector now lists the arrays in
  `csi_qumulo_array_info` as well as those the driver has called. It used to
  be empty until the driver had called an array, and again after an hour with
  no calls.

### Fixed

- The bundled dashboard no longer shows a blank page in the OpenShift console
  (Observe > Dashboards). Its "Qumulo array" variable held its query as an
  object, which the console's dashboard plugin cannot read. The query is now
  plain text, which Grafana also reads.
- The dashboard's three table panels (Build, Reported state, Volumes without
  protection) now draw in the OpenShift console instead of showing "panel.styles
  attribute not found". The console reads table columns only from the older
  `styles` list, which the tables now carry as well; Grafana ignores it.
- Chart tests now fail on either problem.
- Docs: the offline `helm template` commands (rendered manifests, air-gapped
  image listing, OpenShift RBAC bindings) pass `--kube-version`. Without it,
  older Helm 3 releases assume a Kubernetes version below 1.35 and refuse the
  chart.

## [0.1.4] - 2026-12-03

A docs, chart and release-process release, with two capacity-reporting fixes
in the controller: per-array Secret tokens, and capacity reporting catching up
slowly after many volumes are created or deleted. See Fixed.

### Added

- Every release checks that the chart and every image it deploys can be
  pulled with no credentials, before and after publishing. The weekly rescan
  repeats the check.
- Every release has a GitHub Release titled `v<VERSION>`, with that version's
  CHANGELOG section as its notes and the packaged chart and a checksums file
  attached.

### Changed

- Each release is built from its tag `v<VERSION>`, so its provenance verifies
  against that tag.
- `qumulo-csi-repoint` no longer calls itself Preview; its help and the docs
  say it is not published in a release and is run from a source checkout.

### Fixed

- Docs: a restore into a claim smaller than its snapshot is refused with
  `OutOfRange`, not accepted; size restore claims from the source volume, since
  `restoreSize` can read low right after a large write.
- Docs: revert snapshots left without an expiry come from builds before 0.1.1,
  not 0.1.3; the supported-features page names the current driver version; the
  StatefulSet field list includes `revisionHistoryLimit`; the
  `CSIStorageCapacity` example prints the columns it shows; the snapshot
  controller install is linked; the health monitor's limits are dated; every
  page is in the site navigation; the Kerberos section covers `gssproxy` for
  non-root pods and naming the array by DNS name; FIPS support is stated.
- Docs and examples no longer say the images are private or ask for a pull
  secret.
- Docs: the verify page shows output captured from a real install, and says
  that on a first install a sidecar can restart once or twice while the driver
  image is still pulling.
- The `helm test` volume check's `ubi-minimal` image is pinned to a build with
  the `sqlite-libs` HIGH vulnerabilities fixed.
- Capacity reporting (`GetCapacity`) and the inventory RPCs (`ListVolumes`,
  `ControllerGetVolume`) now pick a class's token the way every other RPC
  does: the Secret key named after the array the call dials, then `token`.
  They read `token` alone, so a Secret holding a token per array -- the layout
  the chart README shows for replication -- sent one array's token to another
  (HTTP 401, and `ListVolumes` failed as a whole), and a Secret keyed by
  address only was refused. A Secret with only a `token` key behaves as before.
- After many volumes were created or deleted, a pod using a newly created
  StorageClass could stay unschedulable for minutes ("did not have enough free
  storage") while capacity reporting caught up. Each capacity check read the
  StorageClass's Secret from the Kubernetes API, which held capacity reporting
  to 20 checks a second. The controller now reuses a Secret it read in the
  last 10 seconds, so a changed token takes effect within 10 seconds; a
  missing or unreadable Secret is still read on every check.

### Upgrading

- `helm upgrade` from 0.1.3 with `--version 0.1.4` changes no Kubernetes object
  except the image tags and the chart labels; the `helm test` volume check uses
  the new `ubi-minimal` pin.
- The `v0.1.3` git tag names the 0.1.2 source commit (`33a03df`), so
  `gh attestation verify --source-ref refs/tags/v0.1.3` does not verify the
  0.1.3 images and chart. 0.1.4 supersedes 0.1.3; it is built from its tag
  `v0.1.4` and verifies against it.

## [0.1.3] - 2026-11-29

### Added

- Both driver images are scanned with Trivy before a release is published; a
  fixable HIGH or CRITICAL stops the release.
- The latest released images are rescanned every week, pulled by tag exactly
  as a customer pulls them. A fixable HIGH or CRITICAL found later is fixed in
  a new version: a released tag is never moved, so a version always names the
  same images.

### Changed

- **The chart's CSIDriver now states `seLinuxMount: false`** instead of leaving
  it to the API server's default, which is also false, so nothing changes on a
  cluster. false is the right choice for shared NFS volumes: with true the
  kubelet mounts a volume with one pod's SELinux context, and pods with
  different contexts could not share it. The field is mutable, so
  `helm upgrade` applies it without a reinstall.

### Fixed

- `helm upgrade --reuse-values` from a 0.1.0 release no longer fails with
  `nil pointer evaluating interface {}.enabled` in `templates/dashboard.yaml`.
  With `--reuse-values` Helm keeps the old chart's defaults, which have no
  `metrics.dashboard` block; the template now treats a missing block as
  "dashboard off". Renders with the current defaults are unchanged.

## [0.1.2] - 2026-11-26

The driver code is that of 0.1.1. This release adds signed build
provenance.

### Added

- Both driver images (`linux/amd64`, `linux/arm64`) and the Helm chart are
  published to `ghcr.io/qumulo/qumulo-csi-public`. A published version is
  never republished, so a released tag is never moved.
- Signed build provenance (SLSA, Sigstore) for both images, the chart and the
  csi-addons sidecar, pushed next to each artifact. Verify with
  `gh attestation verify oci://<image>:<tag> --owner Qumulo`.
- The csi-addons sidecar rebuild is published on its own tag,
  `v0.15.1-qumulo.2`, which the chart pins by digest.

## [0.1.1] - 2026-11-20

### Added

- Red Hat OpenShift support: the chart creates and binds the node plugin's
  SecurityContextConstraints, leaves the controller UID to the namespace's
  restricted SCC, and has test pods follow the controller's SCC. New values
  `openshift.enabled`, `openshift.nodeSCC.create`, `openshift.nodeSCC.name`,
  `openshift.controllerSCC`, `openshift.controllerSCCRole`,
  `openshift.testSCC`, `openshift.assignControllerUID`,
  `openshift.trustedCABundle`.
- Red Hat certification annotations and a chart icon.
- `helm test` readiness check: the controller Deployment is Available, the node
  DaemonSet rollout is complete, and the kubelet has registered the driver on
  every node. Runs as `qumulo-csi-driver ready-check` from the controller image.
  New values `tests.ready.enabled`, `tests.ready.image`.
- `helm test` volume check: writes and reads a real volume. New values
  `tests.image`, `tests.imagePullPolicy`, `tests.size`, `tests.storageClass`.
- `controller.hostNetwork` and `controller.dnsPolicy`, for arrays reachable only
  from the nodes and not from the pod network.
- `controller.proxy.httpProxy`, `controller.proxy.httpsProxy` and
  `controller.proxy.noProxy`, to reach the array through an HTTP proxy.
- The Grafana dashboard ships in the chart as a ConfigMap a Grafana sidecar can
  collect. New values `metrics.dashboard.enabled`, `metrics.dashboard.namespace`,
  `metrics.dashboard.labels.grafana_dashboard`.
- `node.healthPort` and `node.registrarHealthPort`, so a second release in the
  same cluster can take its own ports.
- `rbac.createBindings` and `rbac.checkBindings`, for clusters where
  RoleBindings are managed outside Helm.
- `sidecars.csiAddons.revertSnapshotRetention` (default `168h`), the expiry set
  on the array's revert snapshots.
- Memory and ephemeral-storage requests and limits on every container, and
  liveness and readiness probes on every container.
- `controller.provisionerResources` (512Mi) and `controller.resizerResources`
  (256Mi), separating csi-provisioner and csi-resizer from the shared
  `controller.sidecarResources` (128Mi). Both cache every claim and
  PersistentVolume in the cluster, so their memory grows with the volume count;
  the defaults leave room for roughly 15,000 volumes.
- Documentation: "Get started → OpenShift" and "Operate → OpenShift operations",
  including that an OpenShift downgrade is unsupported and that `helm rollback`
  is the supported way back.

### Changed

- All images rebuilt on Red Hat UBI 9. The controller and node plugin now use
  `ubi9/ubi-micro`; the node image takes `nfs-utils` from RHEL and builds `tini`
  from source. Previously the controller used a distroless base and the node
  plugin a Debian base.
- Every sidecar and base image is pinned by tag and digest, so an install
  resolves to exactly the images the release was tested with.
- Sidecar versions:
  - csi-provisioner `v5.3.0` → `v6.4.1`
  - csi-resizer `v1.14.0` → `v2.3.1`
  - csi-snapshotter `v8.2.0` → `v8.7.1`
  - csi-node-driver-registrar `v2.14.0` → `v2.18.1`
  - livenessprobe `v2.16.0` → `v2.20.1`
  - csi-addons k8s-sidecar `v0.15.0` → `v0.15.1-qumulo.1`, published as
    `ghcr.io/qumulo/qumulo-csi-public/csi-addons-k8s-sidecar`: upstream `v0.15.1` rebuilt from
    its own source with Go 1.27.4 and `golang.org/x/net` v0.62.0 on UBI 9,
    which clears the 12 fixable HIGH findings in the upstream image. The
    chart switches back to the upstream image once a release fixes them.
  - external-health-monitor-controller `v0.19.0` (unchanged, now digest-pinned)
- The metrics are no longer labelled a prototype. No metric was renamed, added
  or removed; dashboards built against 0.1.0 continue to work.
- Node-plugin logs from the Kubernetes mount library are routed through the
  driver's structured logger, so one log format covers the whole node pod.
- A host-port clash between two releases in the same cluster is refused at
  install time instead of producing a half-working install.
- The node SCC's RoleBinding is named after the SCC and no longer repeats the
  release name.
- The dashboard renders in the OpenShift console, not only in Grafana.
- A release is named by its version alone. The published controller image, the
  published node image and the published chart all carry `0.1.1` and nothing
  else. 0.1.0 published each image twice — `0.1.0` and `0.1.0-<commit>` — and
  packaged the chart as version `0.1.0+<commit>` with appVersion
  `0.1.0-<commit>`, so a packaged chart defaulted to the commit-tagged image
  and `helm install` needed the commit to name a version. Installing is now
  `--version 0.1.1`. The commit is still compiled into the driver and reported
  by `qumulo-csi-driver -version`; it is no longer part of any published name.
  See *Upgrading*.
- Log messages, command-line help and the chart's installation refusals no
  longer end with a bracketed reference code. The wording is otherwise
  unchanged. Any alerting or log parsing that matched on those codes needs
  updating.
- Go 1.27.3 → 1.27.4.

### Removed

- The "Get started → Air-gapped install" documentation page.
- The `helm test` readiness check no longer uses an OpenShift CLI image
  (`ose-cli` / `origin-cli`). Any value previously set for that test image no
  longer applies; see *Upgrading* below.

### Fixed

- A 5xx from the array while listing exports is reported as `Unavailable`
  instead of `Internal`. The external provisioner treats `Internal` as a final
  failure, so a claim created during a brief array or proxy outage could record
  a misleading failure event even though it later bound.
- With `controller.proxy` set, a StorageClass naming a host the proxy refuses
  (403 or 407 on CONNECT) now fails with `InvalidArgument` naming the proxy and
  the host to allow. It previously returned `Unavailable` indefinitely and the
  PVC stayed Pending with no indication the proxy was the cause. Gateway errors
  (502, 503, 504) still retry.
- A snapshot's restore size is no longer under-reported. The array's tree totals
  can lag a large write by a wide margin, so the driver now also adds up the
  snapshot's files and uses the larger figure. A claim too small for its
  snapshot is refused with `OutOfRange` before anything is staged, and
  `ListSnapshots` reports the larger size. Previously a 1 GiB claim could
  restore more than its quota and bind over it.
- A cancelled restore's staging directory is removed on schedule. A restore that
  never committed left a progress record that told the cleanup sweep the restore
  might still return, delaying removal by about an hour.
- A replica export is readable on every network its StorageClass names. The
  array may answer an export's allowed-client list as several blocks and the
  driver read only the first, so a class naming two networks staged the replica
  admitting one network only — after a failover no pod could mount an otherwise
  correct replica while replication reported healthy. The driver now reads the
  union of every restriction block.
- The array's revert snapshots expire. Making a target writable (promote, DR
  drill) or reconnecting it (resync, failback) makes the array snapshot the
  target root first with no expiry, and nothing removed them. The driver now
  sets `sidecars.csiAddons.revertSnapshotRetention` on these snapshots, as a
  best effort that never fails the call.
- csi-provisioner is no longer OOM-killed on a cluster with many volumes. Every
  controller sidecar shared one 128Mi limit, which the provisioner exceeded at
  about 5,000 volumes; it now has its own 512Mi default and the resizer 256Mi.
- A revert snapshot taken during a failback is no longer kept indefinitely. The
  array takes that snapshot after the reconnect call returns, and a failback
  whose target already had a recovery point reported ready on the first poll —
  before the snapshot existed — so nothing ever stamped its expiry. A resync now
  reports not ready until a new revert snapshot carries an expiry, for up to two
  minutes, and the final call of a replication relationship stamps any that
  slipped past.
- A pod is no longer stuck `Terminating` when its array is unreachable. A
  blocked filesystem stat held the mount, so the plain unmount returned "device
  is busy" immediately and the forced-unmount escalation never ran. Any plain
  unmount failure now checks the server and escalates.
- A read-only publish is no longer refused on RHCOS. On RHCOS 9.8 the kernel
  leaves the NFS superblock read-write even for a read-only mount, which the
  driver's read-only guard rejected — refusing every read-only publish on
  OpenShift. When the request itself is read-only the guard now accepts it,
  because the container runtime binds the volume read-only regardless.
- Turning `controller.hostNetwork` off, or rolling back to a chart without it,
  no longer hangs. The anti-affinity rule matched every controller pod; it now
  matches host-network replicas only.
- Documentation states that the replication recovery-point age is extrapolated
  between reads rather than measured continuously.

### Security

- A build is not released while any image the chart deploys — driver images,
  sidecars and test images alike — has a fixable HIGH or CRITICAL CVE.
- Go 1.27.4 for a `net/http` advisory.
- `golang.org/x/net` `v0.60.0` → `v0.62.0` for two advisories. Also
  `golang.org/x/sys` `v0.49.0`, `golang.org/x/term` `v0.47.0`,
  `golang.org/x/text` `v0.43.0`.
- The `helm test` readiness check no longer pulls an OpenShift CLI image, which
  carried CVEs of its own and added a third image to every install for the sake
  of three API reads.

### Upgrading

- No chart value was renamed or removed, the Kubernetes floor is unchanged
  (`>=1.35.0-0`), and no metric or StorageClass parameter changed. A normal
  upgrade needs no action beyond the two points below.
- New resource limits apply on upgrade. Review `controller.resources`,
  `controller.sidecarResources`, `controller.provisionerResources`,
  `controller.resizerResources` and `node.resources.*` against your workload
  before upgrading a busy cluster. The controller pod's total memory request
  rises, because csi-provisioner and csi-resizer no longer share the 128Mi
  sidecar allowance.
- If you overrode the `helm test` image, that value no longer applies. Set
  `tests.ready.image` only to a mirror of the controller image.
- If you pin sidecar images, note the major bumps: csi-provisioner 5 → 6 and
  csi-resizer 1 → 2.
- The image tag you pin, if you pin one, changes shape. A values file holding
  `image.controller.tag: "0.1.0-<commit>"` names a tag that 0.1.1 does not
  publish; use `0.1.1`, or `0.1.1@sha256:<digest>` to pin one exact build. An
  install that sets no tag needs no change — the chart names its own release.
- `helm install --version` takes the plain version: `--version 0.1.1`, not
  `0.1.1+<commit>`.
- Install with an exact chart version.

## [0.1.0] - 2026-10-26

### Added

- Initial release of the Qumulo CSI Driver and its Helm chart: dynamic
  provisioning, importing an existing folder, volume expansion, snapshots and
  restore, replication and disaster recovery, mount options, access control,
  and Prometheus metrics. Requires Kubernetes 1.35.0 or later.

[Unreleased]: https://github.com/Qumulo/qumulo-csi-public/compare/v0.1.6...HEAD
[0.1.6]: https://github.com/Qumulo/qumulo-csi-public/releases/tag/v0.1.6
[0.1.5]: https://github.com/Qumulo/qumulo-csi-public/releases/tag/v0.1.5
[0.1.4]: https://github.com/Qumulo/qumulo-csi-public/releases/tag/v0.1.4
[0.1.3]: https://github.com/Qumulo/qumulo-csi-public/releases/tag/v0.1.3
[0.1.2]: https://github.com/Qumulo/qumulo-csi-public/releases/tag/v0.1.2
