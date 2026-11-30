# Appendix: all pages

Pages that are not listed in the main menu. Everything here is current and
supported; the menu above covers the common path, and this page covers the rest.

## Install

| Page | What it covers |
| --- | --- |
| [Install in an air-gapped environment](get-started/air-gapped.md) | Mirroring the chart, both driver images and every sidecar into a private registry, and pointing the chart at it. |
| [Install from rendered manifests](get-started/manifests.md) | `helm template` for pipelines that cannot hold cluster credentials. Helm remains the supported path; there is no hand-maintained YAML bundle. |

## Provision volumes

| Page | What it covers |
| --- | --- |
| [Provision a volume dynamically](provision/dynamic.md) | The default path: a PVC names a StorageClass, and the driver creates a directory with a quota. Includes StatefulSets. |
| [Expand a volume](provision/expand.md) | Growing a volume, which is a quota change on the array — no unmount, no pod restart. |
| [Import an existing directory](provision/import.md) | Presenting a directory that already exists on the array as a PersistentVolume. |
| [Dedicated exports and access control](provision/dedicated-export.md) | `provisioningModel: dedicated-export`: one NFS export per volume, with client restrictions and network tenants. |
| [Troubleshoot provisioning](provision/troubleshoot.md) | A PVC that will not bind, a volume that will not delete, a resize that does nothing — each as problem, symptoms, cause, fix. |

## Protect data

| Page | What it covers |
| --- | --- |
| [Snapshot a volume](protect/snapshot.md) | The four kinds of snapshot, who takes each, which ones Kubernetes can see, and who may delete them. |
| [Restore from a snapshot](protect/restore.md) | Creating a new volume from a `VolumeSnapshot`. The source is untouched and need not still exist. |
| [Replicate to a DR array](protect/replicate.md) | Qumulo replication to a peer array through csi-addons, and the failover and failback procedures. |
| [Recover from data loss](protect/recover.md) | The three protection layers side by side, and which one to reach for. |

## Operate

| Page | What it covers |
| --- | --- |
| [Observe what the driver is doing](operate/observe.md) | Answering "is it healthy?" across metrics, Kubernetes objects, logs and the array. |
| [Monitor the driver](operate/monitor.md) | Prometheus scraping, the shipped alerts and the Grafana dashboard. Includes the OpenShift user-workload monitoring step. |
| [Collect logs](operate/logs.md) | Where the logs are, the log levels, and what to gather for a support bundle. |

## Reference

| Page | What it covers |
| --- | --- |
| [Known issues in 0.1.x](reference/known-issues.md) | Defects you can hit in a supported configuration: what happens, who is affected, what to do. |
| [Architecture](reference/architecture.md) | The Identity, Controller and Node services, the sidecars, and which RPC does what. |
| [Metrics](reference/metrics.md) | Every `csi_qumulo_*` series, its labels and when it updates. The endpoint is opt-in, via `metrics.enabled`. |
