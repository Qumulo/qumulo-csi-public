---
title: 'Proxy and CA failures on OpenShift'
description: Match a provisioning failure behind an OpenShift cluster proxy, or against a Qumulo certificate from a private CA, to its cause and its fix, from a proxy refusal to a trusted CA bundle that is not filled.
type: troubleshooting
areas: [chart]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 28/32 found; 4 open
---

# Proxy and CA failures on OpenShift

This page is for a platform administrator whose controller on OpenShift cannot reach the Qumulo REST API through the cluster's proxy, or cannot verify its certificate.
For the OpenShift options, see [Install on OpenShift](../install/in5-install-on-openshift.md).
For a proxy or a private CA on any Kubernetes cluster, see [Install behind a proxy, or with a private CA](../install/in7-install-behind-a-proxy-or-with.md).
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the claim `acme-data` in the namespace `acme-apps`, and the release namespace `qumulo-csi`.

## Symptom

- A claim stays `Pending` and its events show a failed provision.
- Or the controller pod stays in `ContainerCreating`.

## How to confirm

```sh
kubectl -n acme-apps describe pvc acme-data
kubectl -n qumulo-csi describe pod -l app.kubernetes.io/component=controller
kubectl -n qumulo-csi get deploy qumulo-csi-qumulo-csi-driver-controller -o jsonpath='{.spec.template.spec.containers[?(@.name=="qumulo-csi-driver")].env}'
oc get proxy cluster -o jsonpath='{.status}'
```

You should now see the provision error, the controller's events, the proxy and CA variables, and the cluster's proxy settings.

## The proxy refuses the connection

- Message: `the HTTPS proxy` and its address, `refused to connect to`, and the target.
- The message contains `add the host to the proxy's allow list, or to controller.proxy.noProxy if the controller reaches it directly`.
- The call is refused with `InvalidArgument`, and a retry does not help.
- This applies when the proxy answers `403` or `407`.
- Cause: the proxy does not allow the Qumulo cluster's host, or the Qumulo cluster is reached directly and is not in the no-proxy list.
- Fix: ask the proxy's owner to allow the host, or add the host to `controller.proxy.noProxy`.

## The proxy answers 502, 503 or 504

- Cause: the proxy's upstream may be slow or restarting.
- The call is `Unavailable`, which is retried.
- Fix: wait for the retry, then check the proxy.

## The controller has no proxy settings

- The controller pods do not inherit the cluster's proxy settings.
- Only the `qumulo-csi-driver` container gets `HTTPS_PROXY`, `HTTP_PROXY` and `NO_PROXY`.
- The chart always adds `.svc`, `.cluster.local` and the Kubernetes API service address to `NO_PROXY`.
- Fix: copy the settings of `oc get proxy cluster` into `controller.proxy`, and upgrade.

## The certificate does not verify

- Message: `its TLS certificate does not verify`.
- The call is refused with `InvalidArgument`, and the message says a retry cannot fix it.
- Cause: the controller does not trust the CA that signed the Qumulo certificate, or the certificate has no name that matches the class's `server` or `apiUrl`.
- Fix on OpenShift: set `openshift.trustedCABundle` to `true`, and add the CA to the cluster Proxy's `trustedCA`.
- The chart acts on `openshift.trustedCABundle` only when it renders for OpenShift.
- verify: that the CA added to the Proxy's `trustedCA` reaches the controller's ConfigMap.

## The chart refuses the CA options

- Message: `openshift.trustedCABundle is set together with qumulo.caBundle.existingConfigMap`.
- Message: `openshift.trustedCABundle is set together with qumulo.insecureSkipTlsVerify: true`.
- Fix: drop `qumulo.caBundle.existingConfigMap`, or drop `qumulo.insecureSkipTlsVerify`, and keep one source of trust.

## The controller waits in ContainerCreating

- Cause: the pod waits until OpenShift fills the trusted CA ConfigMap.
- The ConfigMap carries the label `config.openshift.io/inject-trusted-cabundle`.
- Fix: check that the ConfigMap exists in `qumulo-csi` and holds the key `ca-bundle.crt`.
- verify: how long OpenShift takes to fill the ConfigMap, and the event your pod shows while it waits.

## A changed CA is not picked up

- The controller reads `SSL_CERT_FILE` once, so it needs a restart.
- Fix: run `kubectl -n qumulo-csi rollout restart deploy/qumulo-csi-qumulo-csi-driver-controller`.
