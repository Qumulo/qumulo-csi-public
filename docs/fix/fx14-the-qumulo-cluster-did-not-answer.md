---
title: 'The Qumulo cluster did not answer'
description: Tell apart the errors the driver gives when the Qumulo cluster's REST API does not answer, a retried outage, a final misconfiguration, and a fail-fast pause, and fix the cause of each.
type: troubleshooting
areas: [provisioning]
requires: []
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 29/37 found; 8 open
---

# The Qumulo cluster did not answer

This page is for a platform administrator whose [PVC](../glossary.md#pvc-kubernetes) in `acme-apps` does not provision, or whose volume operation fails, because the controller got no answer from the Qumulo cluster's REST API.
For the proxy and CA settings, see [Install behind a proxy, or with a private CA](../install/in7-install-behind-a-proxy-or-with.md).
For the class's `server` and `apiUrl`, see [StorageClass parameters](../reference/storageclass-parameters.md).
For the terms, see the [glossary](../glossary.md).

## Symptom

- A PVC stays `Pending`, or an operation on an existing volume fails.
- The message says the Qumulo cluster is `unreachable`, `did not answer`, or `cannot be reached as configured`.
- The driver spells the Qumulo cluster as `cluster` in these messages.

## Confirm

- Read the claim's events: `kubectl -n acme-apps describe pvc <name>`.
- Read the controller log: `kubectl -n qumulo-csi logs deploy/<controller-deployment> -c qumulo-csi-driver`.
- verify: the controller Deployment name in your release.
- Test the address from inside the Kubernetes cluster: `kubectl -n qumulo-csi exec deploy/<controller-deployment> -c qumulo-csi-driver -- <your HTTPS client> https://<qumulo-dns-name>`.
- verify: that the controller image carries an HTTPS client; otherwise run a debug pod in the same namespace.

## Cause: the cluster is down or slow

- A CreateVolume with no answer ends as `Unavailable`, with the text `is unreachable`.
- The text names the class's `server` and the REST API address that was dialled.
- `Unavailable` is retried, and the retry adopts what the timed-out attempt left.
- A call on an existing volume that gets no answer within the timeout ends as `Unavailable` with `did not answer in time`.
- The timeout per request is `qumulo.apiTimeout`, which defaults to `10s`.
- Fix: restore the Qumulo cluster or the network path to it, then wait for the retry.
- You should now see the claim bind without further change.

## Cause: the address does not serve the REST API

- A call on an existing volume whose connection is refused ends as `FailedPrecondition` with `did not answer`, naming the REST API address.
- If the class sets no `apiUrl`, the message adds that the address was derived from the volume's NFS address.
- This is the case where a storage or tenant address answers NFS and not the REST API.
- Fix: set `apiUrl` in a new class to an address that serves the REST API; see [Serve two Qumulo clusters from one release](../storage-classes/sc3-serve-two-qumulo-clusters-from-one.md).
- verify: that volumes already provisioned pick up a new `apiUrl`, and from which class.

## Cause: a final misconfiguration

- The error is `InvalidArgument` and says `cannot be reached as configured`.
- It adds `A retry cannot fix this`, so the provisioner does not loop on it.
- Reason a: the name does not resolve in DNS, and the message says `does not resolve`.
- Reason b: the TLS certificate does not verify, and the message says `its TLS certificate does not verify`.
- Reason c: an HTTPS proxy refused the tunnel, and the message says to add the host to the proxy's allow list or to `controller.proxy.noProxy`.
- Fix for a: correct the DNS name in `server` or `apiUrl` in a new class.
- Fix for b: trust the Qumulo cluster's CA in the controller with `qumulo.caBundle`.
- Fix for c: add the host to the proxy's allow list, or to `controller.proxy.noProxy`.

## Cause: the fail-fast pause

- After 2 consecutive unanswered calls to one endpoint, further calls to it fail at once.
- The pause lasts 15 seconds, then one call is let through.
- Any answer from the Qumulo cluster, an HTTP error included, ends the pause.
- The pause message says `the array did not answer its last calls; not calling it again yet`.
- Fix: none needed beyond fixing the cause above; the pause ends by itself.

## Cause: the call was cancelled, not refused

- The message says `the call was cancelled by its caller` and that nothing says the Qumulo cluster is down.
- The causes it names are the provisioner disconnecting or the controller shutting down.
- Fix: check whether the controller pod restarted; see `kubectl -n qumulo-csi get pods`.
