---
title: 'Install behind a proxy, or with a private CA'
description: Give the controller an HTTP proxy for its calls to the Qumulo REST API, or a private certificate authority bundle to verify the Qumulo cluster's certificate, and confirm the controller got both.
type: howto
areas: [chart]
requires: ['in2-install-with-helm.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 22/34 found; 3 link-only; 9 open
---

# Install behind a proxy, or with a private CA

This page is for a platform administrator whose [Kubernetes cluster](../glossary.md#cluster-qumulo-kubernetes) reaches the Qumulo REST API only through a proxy, or whose [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) has a certificate from a private certificate authority (CA).
It adds two blocks of values to the install in [Install with Helm](in2-install-with-helm.md).
On OpenShift, read [Install on OpenShift](in5-install-on-openshift.md) for the cluster's own proxy and CA bundle.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com` and the namespace `qumulo-csi`.

## What to know first

- Only the [controller pod](../glossary.md#controller-pod-driver-kubernetes) calls the Qumulo REST API, so only it gets the proxy and the CA bundle.
- The [node pod](../glossary.md#node-pod-driver-kubernetes) mounts NFS and never calls the REST API, so the chart gives it no CA mount.
- A certificate from a public CA needs no bundle, because the controller image carries the standard bundle.
- A private or self-signed CA needs `qumulo.caBundle`.
- The bundle applies to every Qumulo cluster that the release talks to.
- A bundle may hold several CAs, so one bundle can verify several Qumulo clusters.
- The chart passes the proxy through `controller.proxy` to the driver container only.
- The sidecars in the controller pod get no proxy settings.
- With `controller.proxy` empty, which is the default, the controller uses no proxy.
- `qumulo.insecureSkipTlsVerify` turns certificate verification off for every Qumulo cluster of the release, and the install notes warn against it.
- The chart refuses `qumulo.caBundle.existingConfigMap` together with `qumulo.insecureSkipTlsVerify`.
- The chart refuses `qumulo.caBundle.existingConfigMap` without `qumulo.caBundle.key`.

## Steps

1. **Check the Qumulo certificate.** The controller verifies the name or address that the class's `server` or `apiUrl` gives against the certificate.
   Go ignores the common name of a certificate, so the certificate needs a subject alternative name that matches how the driver addresses the Qumulo cluster.
   The chart's comments say that a stock Qumulo certificate is `CN=localhost` with no subject alternative name, so it can never verify.
   You should now know whether your Qumulo cluster serves a certificate with a matching name.
   verify: the subject alternative names of the certificate on your Qumulo cluster.

2. **Create the ConfigMap with the CA.** Skip this step if a public CA signed the certificate.
   Put the CA in PEM form into the release namespace.

   ```sh
   kubectl -n qumulo-csi create configmap qumulo-ca --from-file=ca.crt=ca.crt
   ```

   You should now see the ConfigMap `qumulo-ca` in `qumulo-csi`.

3. **Add the options to the values file.** Start from the file in [Install with Helm](in2-install-with-helm.md).

   ```yaml
   # values.yaml (add to the StorageClass entries)
   qumulo:
     caBundle:
       existingConfigMap: qumulo-ca
       key: ca.crt
   controller:
     proxy:
       httpsProxy: http://proxy.acme.example.com:3128
       noProxy: qumulo-b.acme.example.com
   ```

   Keep only the block that your cluster needs.
   `controller.proxy.httpProxy` is the proxy for `http://` URLs.
   `controller.proxy.noProxy` lists the Qumulo clusters that the controller reaches directly.
   The chart always adds `.svc`, `.cluster.local` and the Kubernetes API service address to the no-proxy list, so the controller's own Kubernetes API calls go direct.
   `qumulo.caBundle.key` is the entry in the ConfigMap and the file name it is mounted as; it is `ca.crt` by default.
   You should now have a values file with the block or blocks that you need.

4. **Install the chart.** Run the `helm install` command of [Install with Helm](in2-install-with-helm.md) with this values file.
   The controller pod waits in `ContainerCreating` until the ConfigMap and its key exist.
   You should now see Helm print `STATUS: deployed`.

5. **Check what the controller got.**

   ```sh
   kubectl -n qumulo-csi get deploy qumulo-csi-qumulo-csi-driver-controller -o jsonpath='{.spec.template.spec.containers[0].env}'
   ```

   The CA shows as `SSL_CERT_FILE`, which Go reads in place of the image's bundle.
   The proxy shows as `HTTPS_PROXY`, `HTTP_PROXY` and `NO_PROXY`.
   You should now see each variable that your values call for.
   verify: that the driver container is the first container of the pod on your cluster.

6. **Run the volume test.** Follow step 7 of [Install with Helm](in2-install-with-helm.md).
   A pass shows that the controller reached the Qumulo cluster through the proxy, if any, and verified its certificate.
   You should now see the volume test pass.
   verify: the output of `helm test` on your Kubernetes cluster.

## If the controller cannot connect

- A class whose Qumulo cluster is unreachable is reported as `ProvisioningFailed` events on the claim.
- A certificate that does not verify ends the call with `InvalidArgument`, and the message says that the TLS certificate does not verify.
- That error is final, so the provisioner does not retry it.
- A proxy that refuses the tunnel with `403`, or with `407` for credentials that the driver does not send, is final in the same way.
- The message then names the proxy and the target, and says to add the host to the proxy's allow list or to `controller.proxy.noProxy`.
- A proxy that answers `502`, `503` or `504` is retried like a Qumulo cluster that is down.
- A name that does not resolve in DNS is also final, but a DNS timeout is not.

## Changing the CA later

- The controller reads `SSL_CERT_FILE` once per process, so a changed CA needs a controller restart.

  ```sh
  kubectl -n qumulo-csi rollout restart deploy/qumulo-csi-qumulo-csi-driver-controller
  ```

  verify: that the restarted controller trusts the new CA, with the volume test.

## Where to go next

- [Install on OpenShift](in5-install-on-openshift.md)
- [Install in an air-gapped environment](in4-install-in-an-air-gapped-environment.md)
- [Chart values](../reference/chart-values.md)
