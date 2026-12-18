# Qumulo CSI Driver for Kubernetes

![build status](https://github.com/Qumulo/qumulo-csi-public/actions/workflows/ci.yml/badge.svg)

## About

This driver allows Kubernetes to provision persistent volumes on
[Qumulo](https://qumulo.com) storage over NFS. It requires an existing Qumulo
cluster with a directory that is already NFS-exported; each volume is created as
a subdirectory beneath it, or as its own NFS export.

- **CSI plugin name:** `csi.qumulo.com`
- **Project status:** 0.1.6
- **License:** [Qumulo CSI Driver License](LICENSE)

## Documentation

| | |
|---|---|
| New here | [Prerequisites](docs/install/in1-check-the-prerequisites.md) → [Install the driver](docs/install/in2-install-with-helm.md) → [Create your first volume](docs/install/in9-create-a-first-test-volume.md) |
| OpenShift | [Install on OpenShift](docs/install/in5-install-on-openshift.md), [Upgrade on OpenShift](docs/maintain/ma2-upgrade-the-driver-on-openshift.md) |
| What it can do | [Features and limits](docs/evaluate/ev2-check-features-and-limits.md) |
| Settings | [StorageClass parameters](docs/reference/storageclass-parameters.md), [Chart values](docs/reference/chart-values.md) |
| Something is wrong | [Fix a problem](docs/index.md#fix-a-problem), [FAQ](docs/faq.md) |

## Container Images & Kubernetes Compatibility

| Driver Version | Supported K8s Version | Supported OpenShift | CSI Spec | Status |
|---|---|---|---|---|
| 0.1.6 | 1.35+ | OCP 4.22 (RHCOS 9.8) | v1.13.0 | Patch release |
| 0.1.5 | 1.35+ | OCP 4.22 (RHCOS 9.8) | v1.13.0 | Patch release |
| 0.1.4 | 1.35+ | OCP 4.22 (RHCOS 9.8) | v1.13.0 | Patch release |
| 0.1.3 | 1.35+ | OCP 4.22 (RHCOS 9.8) | v1.13.0 | Patch release |
| 0.1.2 | 1.35+ | OCP 4.22 (RHCOS 9.8) | v1.13.0 | Same driver as 0.1.1, with signed build provenance |
| 0.1.1 | 1.35+ | OCP 4.22 (RHCOS 9.8) | v1.13.0 | Patch release |
| 0.1.0 | 1.35+ | OCP 4.22 (RHCOS 9.8) | v1.13.0 | Initial release |

| Image | Tag | Platforms |
|---|---|---|
| `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller` | `0.1.6` | `linux/amd64`, `linux/arm64` |
| `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node` | `0.1.6` | `linux/amd64`, `linux/arm64` |

The images and the chart are public: no registry login, no pull secret. See
[Install with Helm](docs/install/in2-install-with-helm.md).

## Driver Parameters

Please refer to [`csi.qumulo.com` StorageClass parameters](docs/reference/storageclass-parameters.md).

## Installation

Install the driver on a Kubernetes cluster:

OpenShift uses the same chart and the same `helm install`; the chart renders
its own least-privilege SecurityContextConstraint for the node plugin, so
there is no SCC step. See [Install on OpenShift](docs/install/in5-install-on-openshift.md)
and [Upgrade on OpenShift](docs/maintain/ma2-upgrade-the-driver-on-openshift.md).

<!--- Install by [Helm chart](charts/qumulo-csi-driver/README.md)
-->
- [Install](deploy/example/README.md) — a hands-on walkthrough
<!--## Examples

- [Installation guide](docs/install/in2-install-with-helm.md) — the crisp,
  step-by-step path: requirements, the API token, your values file, TLS,
  install, verify and upgrade
- [Basic usage](deploy/example/README.md) — a hands-on walkthrough, one file
  per step
- [Use cases](deploy/use-cases/USE-CASES.md) — runnable manifests, one folder
  per case:
  [shared storage](deploy/use-cases/01-shared-storage/01-shared-storage.md) ·
  [StatefulSet](deploy/use-cases/02-statefulset/02-statefulset.md) ·
  [volume expansion](deploy/use-cases/03-expand-volume/03-expand-volume.md) ·
  [snapshot and restore](deploy/use-cases/04-snapshot-restore/04-snapshot-restore.md) ·
  [team separation](deploy/use-cases/05-team-separation/05-team-separation.md)
-->
## Troubleshooting

- [Fix a problem](docs/index.md#fix-a-problem): provisioning, mount and
  replication errors
- [Supported features and limits](docs/reference/supported-features-and-limits.md) and
  [known issues](docs/known-issues.md) —
  what is supported, and the limits you can hit in a supported configuration

## Community, Discussion, Contribution, and Support

- Report a bug or request a feature:
  [GitHub issues](https://github.com/Qumulo/qumulo-csi-public/issues)
- Qumulo support: [care.qumulo.com](https://care.qumulo.com)

## Links

- [Kubernetes CSI Documentation](https://kubernetes-csi.github.io/docs/)
- [Container Storage Interface (CSI) Specification](https://github.com/container-storage-interface/spec)
- [Qumulo documentation](https://docs.qumulo.com)
