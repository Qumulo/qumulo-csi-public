---
title: 'Turn on TLS to the Qumulo API and trust a private CA'
description: Check that the controller verifies the certificate of the Qumulo REST API, give it a private certificate authority bundle when your Qumulo cluster uses one, and see what the driver does when verification fails.
type: howto
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 33/54 found; 2 link-only; 19 open
---

# Turn on TLS to the Qumulo API and trust a private CA

This page is for a security reviewer and a platform administrator who want the controller to verify the certificate of the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) on every REST call.
For the install-time steps and the proxy, see [Install behind a proxy, or with a private CA](../install/in7-install-behind-a-proxy-or-with.md).
For OpenShift, see [Proxy and CA failures on OpenShift](../fix/fx20-proxy-and-ca-failures-on-openshift.md).
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the namespace `qumulo-csi` and the release `qumulo-csi`.
For how Qumulo installs a signed certificate, see [[Q39]](https://docs.qumulo.com/administrator-guide/authentication-qumulo-core/installing-signed-ssl-certificate.html "Qumulo: Installing signed ssl certificate").

## What to know first

- The chart value `qumulo.insecureSkipTlsVerify` is `false` by default.
- With it `false`, the driver sets no TLS settings of its own, so the verification of Go's HTTP client applies.
- With it `true`, the chart passes `-insecure-skip-tls-verify` to the driver container.
- The driver then skips the verification of the certificate.
- The driver logs a warning at start: `TLS certificate verification is disabled for the qumulo api; do not use this in production`.
- The install notes carry a warning when the value is `true`.
- The driver also reads the environment variable `QUMULO_INSECURE_SKIP_TLS_VERIFY`, and the value `true` turns the skip on.
- The skip applies to every Qumulo cluster that the controller talks to, not to one.
- The `qumulo-csi-repoint` tool has the same flag `-insecure-skip-tls-verify`, and it is `false` by default.
- The chart sets `HTTPS_PROXY` on the driver container when you set a proxy; see the install page for the proxy.
- Only the controller pod calls the REST API, so only it gets a CA mount.
- A class with no `apiUrl` dials `https://<server>:8000`, and the driver refuses an `apiUrl` that is not `https://`.
- Verification needs a certificate whose name matches the address the driver dials, and a CA that the controller trusts.
- The chart values say that a stock Qumulo certificate has no subject alternative name, and Go ignores the common name.
- verify: the subject alternative names of the certificate on your Qumulo cluster.
- A certificate from a public CA needs no bundle.
- A private or self-signed CA needs `qumulo.caBundle`.
- The ConfigMap name is `qumulo.caBundle.existingConfigMap`, which is empty by default.
- The key is `qumulo.caBundle.key`, which is `ca.crt` by default.
- The chart sets `SSL_CERT_FILE` on the driver container, pointing at the mounted file.
- The chart says that Go reads `SSL_CERT_FILE` in place of the image's own bundle.
- verify: that a certificate from a public CA no longer verifies once `SSL_CERT_FILE` names your bundle, so the bundle must hold every CA that your Qumulo clusters need.
- One bundle serves every Qumulo cluster that the release talks to.
- On OpenShift, `openshift.trustedCABundle` is `false` by default, and it takes the place of `qumulo.caBundle`.
- With `openshift.trustedCABundle`, the chart creates a ConfigMap labelled `config.openshift.io/inject-trusted-cabundle=true`, mounts its key `ca-bundle.crt` at `/etc/qumulo-ca` on the controller, and sets `SSL_CERT_FILE` to `/etc/qumulo-ca/ca-bundle.crt`.
- On OpenShift, the Cluster Network Operator fills a ConfigMap with that label with the cluster's trusted CA bundle [[O5]](https://github.com/openshift/openshift-docs/blob/52b00bed601cab165485ef53a48397bf74e52186/modules/certificate-injection-using-operators.adoc "GitHub: Certificate injection using operators.adoc").
- Until the ConfigMap is filled, the key `ca-bundle.crt` does not exist, and the controller pod stays in `ContainerCreating`.
- A cluster that does not run that operator, such as MicroShift, never fills the ConfigMap; use `qumulo.caBundle` there.

## What the chart refuses

- `qumulo.caBundle.existingConfigMap` together with `qumulo.insecureSkipTlsVerify: true`.
- `openshift.trustedCABundle` together with `qumulo.caBundle.existingConfigMap`.
- `openshift.trustedCABundle` together with `qumulo.insecureSkipTlsVerify: true`.
- `qumulo.caBundle.existingConfigMap` with no `qumulo.caBundle.key`.

## Steps

1. **Check the certificate of the Qumulo cluster.**

   ```sh
   openssl s_client -connect qumulo.acme.example.com:8000 -servername qumulo.acme.example.com </dev/null 2>/dev/null | openssl x509 -noout -ext subjectAltName
   ```

   You should now see `DNS:qumulo.acme.example.com` among the names.
   If you must install a certificate, the chart values name the command `qq ssl_modify_certificate -c chain.pem -k cluster.key`.
   verify: that command and its options on your Qumulo cluster.

2. **Put the CA in a ConfigMap.** Skip this step if a public CA signed the certificate.

   ```sh
   kubectl -n qumulo-csi create configmap qumulo-ca --from-file=ca.crt=ca.crt
   ```

   You should now see the ConfigMap `qumulo-ca` in `qumulo-csi`.

3. **Set the values and upgrade.**

   ```yaml
   qumulo:
     insecureSkipTlsVerify: false
     caBundle:
       existingConfigMap: qumulo-ca
       key: ca.crt
   ```

   Apply them with the upgrade of [Upgrade the driver on Kubernetes](../maintain/ma1-upgrade-the-driver-on-kubernetes.md).
   You should now see Helm print `STATUS: deployed`.

4. **Check what the controller got.**

   ```sh
   kubectl -n qumulo-csi get deploy qumulo-csi-qumulo-csi-driver-controller -o jsonpath='{.spec.template.spec.containers[0].args}'
   kubectl -n qumulo-csi get deploy qumulo-csi-qumulo-csi-driver-controller -o jsonpath='{.spec.template.spec.containers[0].env}'
   ```

   You should now see no `-insecure-skip-tls-verify` in the arguments, and `SSL_CERT_FILE` in the environment.
   verify: that the driver container is the first container of the pod on your Kubernetes cluster.

5. **Make a call that reaches the Qumulo cluster.** Run `helm test` with `tests.storageClass` set, or create a small claim as in [Create a first test volume](../install/in9-create-a-first-test-volume.md).
   You should now see the claim bind with no TLS error.

6. **Restart the controller after a change of the CA.** The README says a changed CA needs a controller restart.

   ```sh
   kubectl -n qumulo-csi rollout restart deploy/qumulo-csi-qumulo-csi-driver-controller
   ```

   You should now see the new controller pod become `Ready`.

## When verification fails

- A certificate that does not verify ends a create with `InvalidArgument`, and the message says `its TLS certificate does not verify`.
- The message says that a retry cannot fix it, and names the StorageClass `server` or `apiUrl`, or the controller's CA bundle.
- The capacity check classifies the same failure in the same way.
- A connection that does not finish its TLS handshake in `5` seconds fails.
- verify: the text of the refusal in the claim events on your Kubernetes cluster.

## How to confirm it worked

- The controller arguments carry no `-insecure-skip-tls-verify`.
- The controller environment carries `SSL_CERT_FILE` when you use a private CA.
- A new claim binds, and the controller log shows no certificate error.

## Where to go next

- [Install behind a proxy, or with a private CA](../install/in7-install-behind-a-proxy-or-with.md)
- [Know what is not encrypted, and encrypt NFS with Kerberos](se3-know-what-is-not-encrypted-and.md)
