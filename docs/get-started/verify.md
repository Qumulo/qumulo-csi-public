# Verify the installation

Use these checks to confirm that the Qumulo CSI driver is ready to use

!!! note "On OpenShift, check the SCCs too"
    Every check here applies, with `oc` for `kubectl`. Add the SCC check from
    [Which SCC is each pod using](../operate/openshift-operations.md#which-scc-is-each-pod-using) —
    a wrong SCC is the one failure mode these checks do not surface.
## Check the pods are running

```bash
kubectl -n qumulo-csi get pods
```

Expect two controller pods (one leader, one standby) and one node pod per
node, all with every container ready.

Output from a three-node cluster with the chart installed exactly as in
[Install](install.md) (`helm install qumulo-csi ...`, chart 0.1.3):

```console
NAME                                                       READY   STATUS    RESTARTS   AGE
qumulo-csi-qumulo-csi-driver-controller-6bdd97988d-7wdmp   4/4     Running   0          2m15s
qumulo-csi-qumulo-csi-driver-controller-6bdd97988d-8t4nw   4/4     Running   0          2m15s
qumulo-csi-qumulo-csi-driver-node-bcphw                    3/3     Running   0          2m15s
qumulo-csi-qumulo-csi-driver-node-lfnb8                    3/3     Running   0          2m15s
qumulo-csi-qumulo-csi-driver-node-rj42h                    3/3     Running   0          2m15s
```

Every pod is named `<release>-<chart>-`, so release `qumulo-csi` of the
`qumulo-csi-driver` chart gives `qumulo-csi-qumulo-csi-driver-`; a different
release name changes the prefix. The suffixes are assigned per pod.

On a first install a sidecar may restart once or twice: the CSI sidecar
images are small and start before the driver image has finished pulling, and
they exit after waiting for the driver's socket. Once every pod is `Running`
with all containers ready, restarts stay at the number they reached.

A pod in `ErrImagePull` or `ImagePullBackOff` never started, so its logs are
empty — the reason is in its events.

## Check every node has a plugin pod

```bash
kubectl -n qumulo-csi get pods -l app.kubernetes.io/component=node -o wide
```

Compare the count with `kubectl get nodes`. A node without a plugin pod cannot
mount this driver's volumes.

## Check every node registered the driver

The check people skip, and the one that explains a pod stuck in
`ContainerCreating` on one node but not another:

```bash
kubectl get csinodes -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.drivers[*].name}{"\n"}{end}'
```

Every line must show `csi.qumulo.com`:

```console
control-plane-1	csi.qumulo.com
worker-1	csi.qumulo.com
worker-2	csi.qumulo.com
```

!!! warning "An empty entry means that node cannot mount"
    Any pod scheduled there hangs in `ContainerCreating`. The usual cause is a
    non-default `kubeletDir` — MicroK8s in particular. See
    [Troubleshoot Guide](../operate/troubleshoot-mounts.md).

!!! note "Provisioning needs at least one registered node plugin"
    The driver advertises CSI topology, so with no node plugin ever registered,
    provisioning does not proceed at all. Every new PV also carries a
    `nodeAffinity` satisfied by any node running the DaemonSet.

## Check which images were pulled

```bash
kubectl -n qumulo-csi get pods \
  -o custom-columns='POD:.metadata.name,IMAGE:.status.containerStatuses[?(@.name=="qumulo-csi-driver")].imageID'
```

```console
POD                                                        IMAGE
qumulo-csi-qumulo-csi-driver-controller-6bdd97988d-7wdmp   ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller@sha256:8f3edd707493f3a0d6816fed4c053af3252defab8c7bc7e0bdaecbe6805c8f52
qumulo-csi-qumulo-csi-driver-controller-6bdd97988d-8t4nw   ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-controller@sha256:8f3edd707493f3a0d6816fed4c053af3252defab8c7bc7e0bdaecbe6805c8f52
qumulo-csi-qumulo-csi-driver-node-bcphw                    ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node@sha256:192aad0ea9b01cb49eaff9a1152de4ef110a2fb6bd4a03b68bccd22697a76ca2
qumulo-csi-qumulo-csi-driver-node-lfnb8                    ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node@sha256:192aad0ea9b01cb49eaff9a1152de4ef110a2fb6bd4a03b68bccd22697a76ca2
qumulo-csi-qumulo-csi-driver-node-rj42h                    ghcr.io/qumulo/qumulo-csi-public/qumulo-csi-driver-node@sha256:192aad0ea9b01cb49eaff9a1152de4ef110a2fb6bd4a03b68bccd22697a76ca2
```

These are the 0.1.3 digests; another release shows its own.

The digest is what was really pulled, whatever tag was asked for — worth
checking after a mirrored or per-build install.

## Create a test volume

!!! note "This step needs a storage class"
    The checks above test the installation itself and work straight after
    `helm install`. This one needs a Qumulo cluster configured, which is
    [Create your first volume](first-volume.md) — do that first, or skip to it now, since it
    walks through the same test with more explanation.


A PVC that binds proves the controller and the token work. Only a pod that
**writes** proves the mount does.

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: qumulo-test
spec:
  accessModes: [ReadWriteMany]
  storageClassName: qumulo-nfs          # <-- EDIT to match your class
  resources:
    requests:
      storage: 1Gi
---
apiVersion: v1
kind: Pod
metadata:
  name: qumulo-test
spec:
  containers:
    - name: app
      image: busybox:1.36
      command: ["sh", "-c", "sleep 3600"]
      volumeMounts:
        - {name: data, mountPath: /data}
  volumes:
    - name: data
      persistentVolumeClaim: {claimName: qumulo-test}
```

```bash
kubectl apply -f qumulo-test.yaml
kubectl wait --for=condition=Ready pod/qumulo-test --timeout=120s
```

Then three checks:

- **The mount reached the kernel** with the protocol you asked for:

    ```bash
    kubectl exec qumulo-test -- mount | grep /data
    #    -> qumulo.example.com:/k8s/volumes/pvc-... /data nfs4 rw,...,vers=4.1
    ```

- **The pod can write** — where a permissions problem surfaces:

    ```bash
    kubectl exec qumulo-test -- sh -c 'echo hello > /data/test && cat /data/test'
    ```

- **The bytes are on the Qumulo cluster.** The check nothing can fake:

    ```bash
    PV=$(kubectl get pvc qumulo-test -o jsonpath='{.spec.volumeName}')
    curl -sk -H "Authorization: Bearer $TOKEN" \
      "https://qumulo.example.com:8000/v1/files/%2Fk8s%2Fvolumes%2F$PV/entries/"   # <-- EDIT
    #    -> an entry named "test"
    ```

## Clean up and watch the delete

```bash
kubectl delete pod/qumulo-test pvc/qumulo-test
```

With the default `reclaimPolicy: Delete` the directory disappears from the
Qumulo cluster too. Worth watching once, so you trust it.
