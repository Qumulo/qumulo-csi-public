---
title: 'Know what the driver logs and how it keeps secrets out'
description: Read which log levels the driver has, what it logs for each CSI call, what the code does to keep the API token and Secret values out of the log, where the chart sets the verbosity, and what stays a verify note.
type: howto
areas: [chart, provisioning]
requires: []
---

# Know what the driver logs and how it keeps secrets out

This page is for a security reviewer who needs to know what the driver writes to its log.
The driver has no redaction filter.
What it does instead is keep the token out of the code paths that write log lines, and this page shows each of those paths.
That is a statement about the code at this release, and it covers neither every future log line nor the [sidecars](../glossary.md#sidecar-kubernetes).
For reading and filtering the logs day to day, see [Read the logs and change the log level](../monitor/mo7-read-the-logs-and-change-the.md).
For the Secret that holds the token, see [Check how the API token is stored and scoped](se1-check-how-the-api-token-is.md).
For logs to attach to a support case, see [Collect logs for a support case](../fix/fx26-collect-logs-for-a-support-case.md).
The commands use the namespace `acme-apps`.

## 1. Know the levels and the format

- The driver takes `-log-level`, with the values `debug`, `info`, `warn` and `error`.
- It also reads the environment variable `LOG_LEVEL`, and the default is `info`.
- A value outside that list stops the driver at start with an error.
- The driver writes `key=value` text lines to standard error.
- The driver routes the `klog` output of its mount library into the same log, so a failed mount is one structured line.

## 2. Know what is logged for each CSI call

- The driver logs each CSI call through one interceptor.
- A failed call is logged at `ERROR` as `rpc failed`, with the method, the duration and the error.
- A successful call is logged at `DEBUG` as `rpc served`, with the method and the duration.
- At the default level `info`, successful calls are therefore not logged.
- At the default level `info`, the driver logs one line with the volume or snapshot ID when it mounts or unmounts a volume, expands a volume, and creates or deletes a snapshot.
- The interceptor logs the method name and the outcome, and it does not log the request.
- A panic in a call is logged at `ERROR` with the method, the panic value and a stack trace.
- At start the driver logs one line with its name, version, commit, mode, services and endpoint.
- The driver logs a warning at start when `-insecure-skip-tls-verify` is set, which turns off TLS verification for the Qumulo API.

## 3. See how the token is kept out

- The driver sets the token only as an `Authorization: Bearer` header on the request to the Qumulo cluster.
- The driver reads the token for each request, and does not capture it once.
- An error from the Qumulo API is built from the request path, the HTTP status, the error class and the description.
- The error type has four fields: the status code, the path, the message and the class.
- When a Secret has no usable token, the error names the keys the Secret has and never a value.
- The code comment says this is deliberate, and it says it of that one error.
- The label that names a Qumulo cluster in metrics keeps the host and port and drops any user information.
- The node pods hold no Qumulo credentials, because the node service never calls the REST API.
- With Kerberos, the chart says the driver never handles a credential, because the node uses the keytab of the host.

- **Check:** Search a debug-level log from a real provisioning run on the Kubernetes cluster for the token value, and confirm it is absent.
- **Check:** Confirm that no error text the driver builds from a Secret includes a value, because the code shows this only for the missing-key error.

## 4. Change the verbosity

- The chart sets the controller level with `controller.logLevel`, which defaults to `info`.
- The chart sets the node level with `node.logLevel`, which defaults to `info`.
- The chart's schema accepts only `debug`, `info`, `warn` and `error` for these values.

```bash
helm upgrade qumulo-csi ./qumulo-csi-driver-0.1.6.tgz -n acme-apps --reuse-values \
  --set controller.logLevel=debug --set node.logLevel=debug
```

- **Check:** Confirm the pods restart after the upgrade and that `rpc served` lines then appear in the logs.

The chart passes `--v=2` to the sidecars.
The chart appends the `extraArgs` of a sidecar after its own flags, verbatim.
The liveness probe sidecar does not take `extraArgs`.

- **Check:** Confirm that a `--v` value in a sidecar's `extraArgs` overrides the `--v=2` the chart sets, and what each sidecar then logs, because sidecar logging is not driver code.
