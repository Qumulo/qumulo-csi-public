---
title: 'Know what is not encrypted, and encrypt NFS with Kerberos'
description: List what the driver leaves unencrypted or unauthenticated, the NFS data without krb5p, the REST calls when certificate verification is off, and the metrics port, then turn on krb5p for a dedicated-export class.
type: howto
areas: [chart, provisioning]
requires: ['../prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 27/50 found; 3 link-only; 20 open
---

# Know what is not encrypted, and encrypt NFS with Kerberos

This page is for a security reviewer who must say which traffic of the driver is encrypted and which is not.
It then shows how to turn on `krb5p` for the NFS data of a [dedicated export](../glossary.md#dedicated-export-driver) class.
For the preparation of the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) and the nodes, see [Prepare Kerberos on the Qumulo side](../prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md).
For Kerberos mounts that fail, see [Kerberos mounts fail](../fix/fx7-kerberos-mounts-fail.md).
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the namespace `qumulo-csi` and the workload namespace `acme-apps`.
For how Kerberos works on Qumulo, see [[Q38]](https://docs.qumulo.com/administrator-guide/kerberos/kerberos-with-qumulo-core.html "Qumulo: Kerberos with qumulo core").

## What is not encrypted

- The NFS data of a class with `securityFlavor` `sys`, or with none, is not Kerberos-protected; the export of a dedicated-export class then requires `AUTHENTICATION_MODE_NONE`.
- For `sys` and for an unset flavour the driver adds no `sec=` mount option.
- The README says `krb5` authenticates, `krb5i` adds integrity, and `krb5p` adds wire encryption.
- So the NFS data of `krb5` and `krb5i` classes is not described as encrypted on the wire.
- verify: with a packet capture on a node, that the data of a `krb5i` mount is readable and the data of a `krb5p` mount is not.
- The driver does not encrypt anything itself.
- A dedicated-export class with no `allowedClients` and no Kerberos `securityFlavor`, where you set `allowAnyClient: true`, admits any NFS client that can reach the Qumulo cluster, as root, with no authentication.
- The chart refuses such a class unless it sets `allowAnyClient: true` or a Kerberos `securityFlavor`, and `requireAllowedClients` is `true` by default.
- The README says that TLS covers the REST API only, and that the NFS data is unencrypted either way.
- The REST calls use TLS, and the driver verifies the certificate unless `qumulo.insecureSkipTlsVerify` is `true`; see [Turn on TLS to the Qumulo API and trust a private CA](se2-turn-on-tls-to-the-qumulo.md).
- With the skip on, the driver sets `InsecureSkipVerify`, so the certificate is not verified.
- The driver refuses an `apiUrl` that is not `https://`.
- The metrics port serves plain HTTP: the driver starts it with `ListenAndServe` and no TLS settings.
- The metrics server starts only when `-metrics-address` is set.
- The driver and its sidecars talk over a Unix socket in the pod.
- The driver comment says that encryption at rest is the Qumulo cluster's.
- verify: the encryption at rest of your Qumulo cluster, in the Qumulo documentation for your version.
- verify: whether the traffic that Qumulo replication sends between two Qumulo clusters is encrypted, in the Qumulo documentation for your version.

## What Kerberos needs

- A Kerberos flavour needs `provisioningModel: dedicated-export`, because a shared-subdirectory volume sits under an export that somebody else owns.
- A Kerberos flavour needs the NFS protocol `nfs4.1`, and the chart refuses `nfs3` with it.
- The driver and the chart refuse a flavour that a class cannot deliver, and do not ignore it.
- The chart refuses a Kerberos class unless `node.kerberos.enabled` is set.
- The value `node.kerberos.enabled` is `false` by default.
- The chart mounts the host's keytab from `node.kerberos.keytabPath`, which is `/etc/krb5.keytab` by default.
- It mounts the host's `krb5.conf` from `node.kerberos.krb5ConfPath`, which is `/etc/krb5.conf` by default.
- The path type is `node.kerberos.hostPathType`, which is `FileOrCreate` by default.
- The host's `rpc.gssd` answers the GSS call of a `sec=krb5p` mount, and the chart neither runs nor installs it.
- The controller refuses the class when the Qumulo cluster reports `krb5_enabled` as false.
- The controller refuses the class when the Qumulo cluster has no `idmap_domain`.
- The controller reads the NFS settings again every `5` minutes.
- A node with no keytab, or an empty one, refuses a Kerberos volume with `FailedPrecondition`.

## Before you start

- Complete [Prepare Kerberos on the Qumulo side](../prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md) for the Qumulo cluster and for every node that will mount the volume.
- Plan a new class name: the parameters of an existing class change by creating a class, as in [Change a class safely](../storage-classes/sc10-change-a-class-safely-knowing-what.md).

## Steps

1. **Add the class and the node option to the values file.**

   ```yaml
   storageClasses:
     - name: acme-krb5p
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /csi/secure
       exportBasePath: /csi/secure
       provisioningModel: dedicated-export
       protocol: nfs4.1
       securityFlavor: krb5p
   node:
     kerberos:
       enabled: true
   ```

   On a Qumulo cluster with more than one tenant, the class also needs `tenantID`; see [Separate storage and management addresses](../prepare-qumulo/qp5-separate-storage-and-management-addresses-set.md).
   You should now have a class that the chart accepts.

2. **Upgrade the release.** Follow [Upgrade the driver on Kubernetes](../maintain/ma1-upgrade-the-driver-on-kubernetes.md) with this values file.
   You should now see the class `acme-krb5p`.

   ```sh
   kubectl get storageclass acme-krb5p
   ```

3. **Create a claim on the class.**

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: krb5p-test
     namespace: acme-apps
   spec:
     accessModes: [ReadWriteMany]
     storageClassName: acme-krb5p
     resources:
       requests:
         storage: 1Gi
   ```

   You should now see the claim become `Bound`.

   ```sh
   kubectl -n acme-apps get pvc krb5p-test
   ```

4. **Check that the export requires the flavour.** The controller sets the export's required authentication mode to `AUTHENTICATION_MODE_KRB5P` for `krb5p`.
   Read the export on the Qumulo cluster, and check its authentication mode.
   verify: the command or the web UI page that shows the authentication mode of an export on your Qumulo cluster.

5. **Check that the node mounts with the flavour.** The node adds `sec=krb5p` to the mount.
   Run this on the node that runs the pod:

   ```sh
   findmnt -t nfs4 -o TARGET,OPTIONS | grep sec=krb5p
   ```

   You should now see the mount of the volume with `sec=krb5p`.
   verify: that `findmnt` shows `sec=krb5p` for the mount on your node.

6. **Check that a plain client is refused.** The README says that an export requiring `krb5p` rejects a `sec=sys` client.
   verify: that a mount with `sec=sys` of that export fails on your Kubernetes cluster.

## How to confirm it worked

- The claim is `Bound` and a pod on it starts.
- The mount on the node carries `sec=krb5p`.
- A `sec=sys` mount of the export is refused.

## If something goes wrong

- A `sec=` in the class's `mountOptions` that names another flavour than `securityFlavor` is refused: set the flavour in one place.
- For the other refusals, see [Kerberos mounts fail](../fix/fx7-kerberos-mounts-fail.md).

## Where to go next

- [Review the RBAC the driver needs](se4-review-the-rbac-the-driver-needs.md)
- [Choose the NFS version and mount options](../storage-classes/sc6-choose-the-nfs-version-and-mount.md)
