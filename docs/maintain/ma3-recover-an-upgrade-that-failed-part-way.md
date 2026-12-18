---
title: 'Recover an upgrade that failed part-way'
description: Read what state a failed or interrupted helm upgrade of the Qumulo CSI driver leaves on the Kubernetes cluster, and get the release back to a working state without losing mounted volumes.
type: howto
areas: [chart]
requires: ['ma1-upgrade-the-driver-on-kubernetes.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 39/69 found; 3 link-only; 27 not a claim
---

# Recover an upgrade that failed part-way

This page is for a platform administrator whose `helm upgrade` of the driver ended in an error, or was interrupted, after it had begun to change objects.
It says what state that leaves and how to reach a good state again.
For a clean upgrade, see [Upgrade the driver on Kubernetes](ma1-upgrade-the-driver-on-kubernetes.md); on OpenShift, also [Upgrade the driver on OpenShift](ma2-upgrade-the-driver-on-openshift.md).
For the terms, see the [glossary](../glossary.md).
The examples use the release `qumulo-csi` in the namespace `qumulo-csi` and the workload namespace `acme-apps`.

## When to use this page

- Helm printed `UPGRADE FAILED` for the upgrade (Helm 3). [[R15]](https://github.com/helm/helm/blob/cc58e3f5a3aa615c6a86275e6f4444b5fdd3cc4e/cmd/helm/upgrade.go "GitHub: Upgrade.go")
- A revision of the release has the status `failed`, which Helm defines as a release that was not successfully deployed. [[R12]](https://github.com/helm/helm/blob/cc58e3f5a3aa615c6a86275e6f4444b5fdd3cc4e/pkg/release/status.go "GitHub: Status.go")
- The upgrade was cut off, for example by a lost connection, and a rollout is half done.
- A node pod or a controller pod of the new version does not become ready.
- If the render was refused before anything changed, there is nothing to recover; fix the cause as in [Upgrade the driver on Kubernetes](ma1-upgrade-the-driver-on-kubernetes.md).

## What state a part-way upgrade leaves

- The chart's guards fail the render before Helm applies anything, so a refused upgrade leaves the objects as they were.
- The guard's message says that, without it, Helm would roll the new images before failing on the field.
- The guards read live objects, so a render with no live Kubernetes cluster does not run them.
- Helm applies each object and collects the errors; before the guards, an upgrade that changed a field the API server refuses rolled the new images and then left the release failed.
- The chart's only Helm hooks are its two test pods, which run on `helm test`; the chart has no hook that runs during an upgrade.
- The test pods are deleted after a pass and before the next run.
- A [StorageClass](../glossary.md#storageclass-kubernetes) that the release made stays on the Kubernetes cluster, because the chart marks it with `helm.sh/resource-policy: keep`.
- A [node pod](../glossary.md#node-pod-driver-kubernetes) counts as available only after it has been ready for `node.minReadySeconds`, and ready means the kubelet registered the plugin.
- A new node pod that never registers therefore does not count, and the [DaemonSet](../glossary.md#daemonset-kubernetes) rollout does not move past it.
- The chart sets no update strategy on the node DaemonSet unless `node.updateStrategy` is set.
- With `controller.leaderElection` set to false, the chart sets the controller rollout to `Recreate`, unless `controller.strategy` is set.
- The chart's comment says the default `RollingUpdate` would start the new controller pod before the old one stops.
- The chart's comment says the `Recreate` strategy is for a controller without leader election, where two controllers must never run at once.
- verify: that `Recreate` stops the old controller pod before it starts the new one, so that no controller pod runs between the old pods and the new ones.
- verify: that pods which already mount a volume keep working while the node pods or the controller pods are replaced or stuck.
- verify: that the mix of old and new node pods during a stuck rollout still mounts new volumes on the old nodes.

## Before you start

- Keep the values file of the release, for example `values.yaml`.
- Write down the error text of the failed upgrade, because step 3 depends on it; an upgrade that was cut off may have printed none.

## Steps

1. **Read the release state.**

   ```sh
   helm -n qumulo-csi status qumulo-csi
   helm -n qumulo-csi history qumulo-csi
   ```

   You should now see the status of the latest revision, and the last revision with the status `deployed`.

   A latest revision in `pending-upgrade` means Helm records an upgrade operation as underway. [[R12]](https://github.com/helm/helm/blob/cc58e3f5a3aa615c6a86275e6f4444b5fdd3cc4e/pkg/release/status.go "GitHub: Status.go")
   Helm's error `another operation (install/upgrade/rollback) is in progress` means another instance of Helm is already applying an operation on a release (Helm 3). [[R13]](https://github.com/helm/helm/blob/cc58e3f5a3aa615c6a86275e6f4444b5fdd3cc4e/pkg/action/action.go "GitHub: Action.go")

   verify: that a revision left in `pending-upgrade` by an interrupted upgrade makes Helm refuse new upgrades with that error, on your Helm version.
   Clear it before step 6, then continue:

   ```sh
   helm -n qumulo-csi rollback qumulo-csi <last deployed revision>
   ```

2. **Read what changed on the Kubernetes cluster.**

   ```sh
   kubectl -n qumulo-csi get deploy,ds,pods -o wide
   kubectl -n qumulo-csi rollout status deploy/qumulo-csi-qumulo-csi-driver-controller --timeout=60s
   kubectl -n qumulo-csi rollout status ds/qumulo-csi-qumulo-csi-driver-node --timeout=60s
   ```

   You should now see which workload has new pods, which has old ones, and which pod is not ready.

3. **Name the cause.**
   Match the error text to the list under "If the upgrade fails" in [Upgrade the driver on Kubernetes](ma1-upgrade-the-driver-on-kubernetes.md).
   For a pod that is not ready, read its events and its log.

   ```sh
   kubectl -n qumulo-csi describe pod <pod-name>
   kubectl -n qumulo-csi logs <pod-name> --all-containers
   ```

   You should now know whether the cause is a value, a missing CRD, an image that cannot be pulled, or a pod that does not register.

4. **Check that the workloads still run.**

   ```sh
   kubectl -n acme-apps get pods
   kubectl -n acme-apps get pvc
   ```

   You should now see the pods `Running` and the claims `Bound`.

5. **Fix the cause in your values file or on the Kubernetes cluster.**
   A wrong `node.kubeletDir` is one cause of a node pod that never registers.
   You should now have a values file that the guards accept.

6. **Render the repair against the live Kubernetes cluster.**

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version <version> \
     --namespace qumulo-csi \
     --values values.yaml \
     --dry-run=server
   ```

   Use the version you meant to reach, or the version of the last `deployed` revision to go back.
   You should now see the manifests with no refusal.

7. **Run the same upgrade again.**

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version <version> \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.

   `helm status` prints a `STATUS:` line with the release status, and the status `deployed` means the release has been pushed to Kubernetes (Helm 3). [[R14]](https://github.com/helm/helm/blob/cc58e3f5a3aa615c6a86275e6f4444b5fdd3cc4e/cmd/helm/status.go "GitHub: Status.go") [[R12]](https://github.com/helm/helm/blob/cc58e3f5a3aa615c6a86275e6f4444b5fdd3cc4e/pkg/release/status.go "GitHub: Status.go")

   verify: that a repeated `helm upgrade` replaces the settings of the failed revision that remained on the live objects, on your Helm version.

8. **If a workload keeps the settings of the failed revision, replace it.**
   The driver's OpenShift notes say that Helm compares the next upgrade with the last successful revision, so it may not remove those settings, and that `helm rollback` does not repair this.
   They name an upgrade with Helm's force option for Helm 3.
   For Helm 4, they name deleting the controller Deployment, then upgrading again.

   ```sh
   kubectl -n qumulo-csi delete deployment qumulo-csi-qumulo-csi-driver-controller
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version <version> \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   While the controller Deployment is gone, new claims, resizes and snapshots wait, because the provisioner and the other sidecars run in the controller pod.
   Name the node DaemonSet instead when the node plugin's settings are the ones that are stuck.

   verify: that this repair works on your Helm version, and what it does to claims that are Pending while the Deployment is gone.

## How to confirm it worked

- `helm -n qumulo-csi list` shows the release as `deployed`.
- By default, `helm list` shows only releases that are deployed or failed (Helm 3). [[R16]](https://github.com/helm/helm/blob/cc58e3f5a3aa615c6a86275e6f4444b5fdd3cc4e/cmd/helm/list.go "GitHub: List.go")
- Both rollouts finished.
- `helm test qumulo-csi -n qumulo-csi` runs the chart's test pods.
- The readiness test runs unless `tests.ready.enabled` is false.
- The volume test runs only when `tests.storageClass` names a class.
- For each test hook that has started, `helm status` prints a `Phase:` line (Helm 3). [[R14]](https://github.com/helm/helm/blob/cc58e3f5a3aa615c6a86275e6f4444b5fdd3cc4e/cmd/helm/status.go "GitHub: Status.go")
- verify: that a passing test shows `Phase: Succeeded`, and that `helm test` prints it, on your Helm version.
- The pods in `acme-apps` are `Running`, and the claims are `Bound`.

## What can go wrong

- The chart refuses a render that sets a class whose group, version and kind the Kubernetes cluster does not serve.
- The chart's notes say the refusal names what to install.
- The chart's comment says Helm's own message for this case ("no matches for kind") also wedged every later upgrade and rollback.
- verify: that installing the CRD first, or removing the class from the values, clears the refusal.
- The chart's notes say that a release whose earlier revision holds such a class, and whose CRD was removed, cannot be read by Helm, and that every upgrade and rollback then fails.
- verify: that Helm cannot read the manifest of such a release, on your Helm version.
- The chart's notes give this recovery order: re-install the CRD, run `helm rollback` to the last deployed revision, then upgrade.
- The chart's notes say that, to remove the feature, that upgrade empties `volumeSnapshotClasses` or `volumeReplicationClasses` and sets `allowClassRemoval=true`.
- Without `allowClassRemoval=true`, the chart refuses an upgrade that drops classes the release manages.
- The chart keeps the classes on the Kubernetes cluster, so delete them with `kubectl`.
- The chart's notes say to remove the CRD only after that.
- A rollout that stalls with `ImagePullBackOff` means Kubernetes could not pull a container image, and keeps retrying with an increasing back-off delay [[K23]](https://v1-35.docs.kubernetes.io/docs/concepts/containers/images/ "Kubernetes: Images"); see [Install in an air-gapped environment](../install/in4-install-in-an-air-gapped-environment.md).
- verify: that `helm rollback qumulo-csi <revision> -n qumulo-csi` succeeds when the failed revision changed only the workloads, on your Helm version.
- For limits that are known and not fixed, see [Known issues and boundaries](../known-issues.md).

## Where to go next

- [Upgrade the driver on Kubernetes](ma1-upgrade-the-driver-on-kubernetes.md)
- [Upgrade the driver on OpenShift](ma2-upgrade-the-driver-on-openshift.md)
