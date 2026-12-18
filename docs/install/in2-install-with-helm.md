---
title: 'Install with Helm'
description: Install the Qumulo CSI driver from the published Helm chart, add a first StorageClass, and prove with helm test that the driver runs and that a volume on your Qumulo cluster mounts.
type: howto
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 13/24 found; 3 link-only; 8 open
---

# Install with Helm

This page is for a platform administrator who installs the driver on a [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes) that can reach the chart and the images.
It installs the chart, gives it one [StorageClass](../glossary.md#storageclass-kubernetes) for a [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes), and runs the chart's tests.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com` and the namespace `qumulo-csi`.
The chart version at this ref is `0.1.5`.

## What to know first

- The chart keeps no address and no token for a Qumulo cluster; each StorageClass names its own `server` and its own `secretName`.
- The values schema requires `basePath`, `name`, `secretName` and `server` in every `storageClasses` entry.
- The chart renders no Secret, so the Secret that holds the token must exist before a volume is requested.
- The chart installs with `storageClasses` empty, and then creates no StorageClass.
- Install the published chart, not the chart folder of a source checkout, because the folder follows the branch that was checked out.

## Steps

1. **Check the prerequisites.** Work through [Check the prerequisites](in1-check-the-prerequisites.md).
   You should now have a Kubernetes cluster at the chart's floor, a Qumulo cluster the controller can reach, and a token.

2. **Create the namespace.**

   ```sh
   kubectl create namespace qumulo-csi
   ```

   You should now see `namespace/qumulo-csi created`.

3. **Create the Secret that holds the token.** Follow [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md), and name the Secret `qumulo-api-token`.
   A class looks for its Secret in the release namespace unless the class sets `secretNamespace`.
   You should now see the Secret listed by `kubectl -n qumulo-csi get secret qumulo-api-token`.

4. **Write the values file.** Name the Qumulo cluster in `server`, the Secret in `secretName`, and the folder in which the driver creates volumes in `basePath`.

   ```yaml
   # values.yaml
   storageClasses:
     - name: qumulo-nfs
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/k8s
   tests:
     storageClass: qumulo-nfs
   ```

   `server` is the host the nodes mount from, written as a bare host name or IPv4 address, with no `/` and no `:`.
   The driver calls the REST API at `https://<server>:8000` unless the class sets `apiUrl`.
   `basePath` must exist already, and for the default shared-subdirectory layout an export that you created must cover it; see [Export the base folder for the driver](../prepare-qumulo/qp3-export-the-base-folder-for-the.md).
   `tests.storageClass` makes `helm test` run the volume test in step 7.
   The other keys are in [Chart values](../reference/chart-values.md) and [StorageClass parameters](../reference/storageclass-parameters.md).
   You should now have a file `values.yaml` with one class.

5. **Install the chart.** Name the chart version in the command, so that the release you install is the one you chose.

   ```sh
   helm install qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   The images come from `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller` and `ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node`.
   An empty image tag uses the chart's `appVersion`, which is `0.1.5` here.
   A bare release tag is pulled with the policy `Always`, and a digest is pulled with `IfNotPresent`.
   The chart's install notes print the image names that the release uses.
   You should now see Helm print `STATUS: deployed` and the install notes.
   verify: that the Kubernetes cluster and the machine that runs Helm can pull from `ghcr.io`.

6. **Wait for both workloads.**

   ```sh
   kubectl -n qumulo-csi rollout status deploy/qumulo-csi-qumulo-csi-driver-controller
   kubectl -n qumulo-csi rollout status ds/qumulo-csi-qumulo-csi-driver-node
   ```

   The names are the release name followed by the chart name; a release name that already contains `qumulo-csi-driver` is used alone.
   The controller runs two replicas by default.
   You should now see each rollout finish.
   verify: the pod list with `kubectl -n qumulo-csi get pods`, with one node pod for each node and every container ready.

7. **Run the chart's tests.** Do not add the log option of `helm test`: Helm deletes a passing test pod at once, finds no log to print, and exits 1.

   ```sh
   helm test qumulo-csi -n qumulo-csi
   ```

   The readiness test always runs.
   It checks that the controller Deployment is Available, that the node pods are Ready, and that the kubelet registered the driver on as many nodes as run a node pod.
   It calls no Qumulo cluster.
   The volume test runs because step 4 set `tests.storageClass`.
   Its pod writes a file to a 1 GiB volume on that class, reads the file back and removes it.
   A pass of the volume test therefore shows that the controller reached the Qumulo cluster with the token, and that a node mounted the volume.
   You should now see `Phase: Succeeded` for each test.
   verify: the output of `helm test` on your Kubernetes cluster.

8. **If a test fails, read the failed pod.** A failed test keeps its pod, and the volume test keeps its claim.

   ```sh
   kubectl -n qumulo-csi get pods
   kubectl -n qumulo-csi logs <test-pod>
   kubectl -n qumulo-csi describe pvc
   ```

   The driver reports a Qumulo cluster that is unreachable, or a token that fails, as `ProvisioningFailed` events on the claim.
   A ready controller does not show that the token works, because neither the controller nor the node contacts a Qumulo cluster to answer a probe.
   The next `helm test` replaces the kept pods.
   The volume test pod runs as a non-root user, so a class whose `mountPermissions` stops a non-root user from writing fails it.
   You should now know which of the Qumulo cluster, the token or the mount stopped the volume.

## Where to go next

- [Install from rendered manifests](in3-install-from-rendered-manifests-gitops.md), if your pipeline cannot run Helm against the Kubernetes cluster
- [Install in an air-gapped environment](in4-install-in-an-air-gapped-environment.md)
- [Install on OpenShift](in5-install-on-openshift.md)
- [Chart values](../reference/chart-values.md)
