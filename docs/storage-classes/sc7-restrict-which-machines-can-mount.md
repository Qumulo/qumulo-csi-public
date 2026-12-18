---
title: 'Restrict which machines can mount'
description: Limit the machines that can mount a class's volumes by listing node addresses in allowedClients on a dedicated-export class, understand the open-class refusal, and confirm the restriction on the Qumulo cluster.
type: howto
areas: [chart, provisioning]
requires: ['sc2-create-a-dedicated-export-class.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 24/35 found; 3 link-only; 8 unchecked
---

# Restrict which machines can mount

This page is for a platform administrator who wants only the Kubernetes nodes to mount the volumes of a class.
It sets `allowedClients` on a [dedicated-export](../glossary.md#dedicated-export-driver) class, so that each volume's [export](../glossary.md#export-qumulo) admits only the addresses you list.
For the terms, see the [glossary](../glossary.md).
The examples use the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) `qumulo.acme.example.com`, the folder `/acme/dedicated`, the Secret `qumulo-api-token` and the node network `10.0.0.0/24`.

## What to know first

- The restriction is per volume: the driver writes the list into the export it creates for that volume.
- Only a class with `provisioningModel: dedicated-export` accepts `allowedClients`.
- On a shared-subdirectory class, the chart refuses `allowedClients`, and so does the driver.
- The refusal exists because a shared-subdirectory volume is a directory under an export that an administrator made, so there is no per-volume export to restrict.
- To limit who mounts a shared-subdirectory class, restrict the administrator's export on the Qumulo cluster itself.
- `allowedClients` is a list of IP addresses and CIDR blocks.
- A host name is refused, because a name resolves at mount time and a typo would fail intermittently instead of at provisioning.
- The list may hold at most 256 entries.
- An empty entry in the list is refused.
- Without `allowedClients`, an export admits any NFS client that can reach the Qumulo cluster, as root, from any port, with no authentication.
- A class that sets a Kerberos `securityFlavor` is not counted as open; see [Prepare Kerberos on the Qumulo side](../prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md).
- The chart refuses to install or upgrade a dedicated-export class that sets none of `allowedClients`, a Kerberos `securityFlavor` and `allowAnyClient`.
- That refusal is on unless the chart value `requireAllowedClients` is set to false.
- The same value also makes the controller refuse an open class that was created outside the chart.
- A StorageClass's parameters cannot be changed once the class exists, so a different list needs a new class; see [Change a class safely](sc10-change-a-class-safely-knowing-what.md).
- An existing export is not rewritten to match a changed class.

## Steps

1. **Find the addresses to allow.** List the IP addresses or the CIDR blocks that your Kubernetes nodes mount from.
   The Qumulo cluster sees the node's address, so use the address the node reaches the Qumulo cluster with.
   You should now have a list such as `10.0.0.0/24`.
   verify: that the address the Qumulo cluster sees for a node is the one on the node's storage interface, not a NAT or proxy address.

2. **Add `allowedClients` to the class.**

   ```yaml
   storageClasses:
     - name: acme-dedicated
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/dedicated
       provisioningModel: dedicated-export
       allowedClients: [10.0.0.0/24]
   ```

   The chart joins the list with commas into one StorageClass parameter.
   Prepare the Qumulo cluster and choose the other values as in [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md).
   You should now have a values file whose class lists who may mount.

3. **Or state that the class is open on purpose.** Set `allowAnyClient: true` instead of `allowedClients`.
   The chart renders it as the class parameter `allowAnyClient: "true"`.
   The chart ignores `allowAnyClient` when `allowedClients` is also set.
   For a class that sets `allowedClients`, the driver's log records the list it committed for each volume.

4. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.
   The install notes warn about each dedicated-export class that sets no `allowedClients` and no Kerberos flavour.

5. **Provision a test volume and check the export.** Follow [Create a first test volume](../install/in9-create-a-first-test-volume.md) with `acme-dedicated` in place of the class named there.
   Then read the volume on the Kubernetes cluster.

   ```sh
   kubectl get pv <volume> -o yaml
   ```

   You should now see your list under `allowedClients` in `volumeAttributes`.
   verify: that the export for the volume on the Qumulo cluster lists the same hosts, and that a machine outside the list cannot mount it.

## If a claim stays `Pending` or a mount is refused

- Read the events of the claim.

  ```sh
  kubectl -n qumulo-csi describe pvc <claim>
  ```

- A message that `allowedClients` requires `provisioningModel=dedicated-export` means the class uses the shared-subdirectory layout.
- A message that an entry is neither an IP address nor a CIDR block means the list holds a host name or a typo.
- A message that the class gives every volume an export any NFS client can mount means the class sets no list, no Kerberos flavour and no `allowAnyClient`.
- A message that the volume already exists with different export restrictions means the class changed between two attempts; delete the volume and provision it again.
- A mount refused with `access denied by server` means the node's address is outside the list.
  verify: the exact mount error a node prints when its address is outside the list.
- A Kubernetes `NetworkPolicy` does not decide who mounts, because the node's kernel mounts the export and not the pod.
  Use `allowedClients` for that.

## Where to go next

- [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md)
- [Use a Qumulo network tenant](sc4-use-a-qumulo-network-tenant.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
