---
title: 'Fail over: IP addresses (`switch`)'
description: Move the claims of one namespace onto the promoted copy with the repoint tool's switch subcommand, when the StorageClass server is an IP address and no DNS record can be flipped.
type: howto
areas: [repoint, replication]
requires: ['dr5-pre-create-the-dr-objects-with.md', 'dr6-confirm-protection-is-working.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 48/61 found; 2 link-only; 10 open; 1 unchecked
---

# Fail over: IP addresses (`switch`)

verify: this page is written from the code and has not been confirmed on a real Qumulo cluster pair; run the whole sequence end to end before you rely on it.

!!! warning "Always run `switch` with `-f`"
    Without `-f`, `switch` reads every PV of the driver in the whole Kubernetes cluster, in every namespace, and has no flag that limits it to one namespace.
    Without `-f`, it also plans the mirrored PVs that `mirror` wrote, so a real run deletes the mirrored claims as well as the original ones.
    On this page, always run `switch` with `-f` and a file that holds only the original PVs of your namespace, as steps 6 and 7 show.

This page is for a platform administrator or on-call SRE who must move the workloads of one namespace to the [peer](../glossary.md#peer-driver) Qumulo cluster, when the StorageClass `server` is an [IP address](../decisions/which-failover-applies.md#ip-address-rebind-each-claim-with-pods-stopped).
If `server` is a [DNS name](../glossary.md#dns-name-dns), see [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md) instead.
To check which case is yours, see [Which failover applies to you](../decisions/which-failover-applies.md).
Both subcommands belong to the [repoint tool](../glossary.md#repoint-tool-driver); for every flag, see [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md).

## What an IP address in `server` means

- The tool treats a `server` value as an IP address when it parses as one, and as a DNS name otherwise.
- With an IP address there is no record to flip, so the plan lists no DNS change for that volume.
- Instead, each claim is rebound: the tool plans a second PV, the [mirrored PV](../glossary.md#mirrored-pv-driver), and a claim bound to it.
- The tool does not edit the original PV; it deletes the original claim and creates the replacement.
- The replacement claim is the mirrored claim, named from the original claim's name plus the `-claim-suffix` you gave `mirror`.
- On one Kubernetes cluster that suffix must not be empty, because `failover` refuses a pair whose two claims share one `VolumeReplication`.
- So the replacement claim has a different name, and a pod that names the original claim does not find it; step 8 points the workloads at it.
- Once the original claim is deleted, the original PV keeps the data only if its reclaim policy is `Retain`.
- Every pod that mounts a claim must be recreated afterwards, because a running mount does not follow the move.

## What `failover` and `switch` each do

| Command | For an IP-named volume |
|---|---|
| `failover` | Promotes the mirrored side, demotes the old side, and lists the claims that `switch` must rebind. It does not move a claim. |
| `switch` | Deletes the original claim once nothing mounts it, then creates the replacement claim on the mirrored PV. |

- The `switch` code reads the original PVs, the peer's replica directory and the pods, and it reads no replication object, so it cannot check that the promote has happened.
- Run `failover` first and `switch` after it, because `switch` moves the claims onto the promoted copy and does not promote it.
- `switch` deletes a claim only when it has read the pods and found none that mounts it.
- With the pods read from a file, `switch` deletes nothing.
- A pod list that could not be read stops `switch` before any claim is deleted.
- Without `-f`, `switch` reads every PV of the driver in the Kubernetes cluster.
- `switch` has no `-namespace` flag; only `failover` and `failback` take one.
- With `-f`, `switch` plans only the PVs in the file.
- `switch` does not skip a PV that carries the [mirrored-from](../glossary.md#mirrored-from-driver) annotation, unlike `failover`, which pairs on it.
- Such a mirrored PV gets a plan line of its own, with a new PV name that carries the PV suffix twice, such as `orders-db-pv-dr-dr`.
- A PV in the plan whose replica directory is missing on the peer stops the whole run with `the replica directory ... is not present on the peer`.

## Steps

1. **Confirm the path.** Read the `server` of each StorageClass the namespace uses, and of each PV.

   ```sh
   kubectl get pv -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.csi.volumeAttributes.server}{"\n"}{end}'
   ```

   You should now see an IP address, such as `203.0.113.60`, for each volume this page moves.
   If you see a DNS name, follow [Which failover applies to you](../decisions/which-failover-applies.md) instead.

2. **Set each original PV to `Retain`, before the incident.** For Acme, patch each PV the namespace uses [[K17]](https://v1-35.docs.kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/ "Kubernetes: Change pv reclaim policy").

   ```sh
   kubectl patch pv <pv-name> -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'
   ```

   You should now see `Retain` in the `RECLAIM POLICY` column of `kubectl get pv`.
   A real `switch` run refuses while its plan carries any warning.
   An IP-named PV in the plan that is not `Retain` adds such a warning, because deleting its claim would delete the volume on the old Qumulo cluster.

3. **Have the mirrored objects ready, before the incident.** Write them with `mirror`, as in [Pre-create the DR objects](dr5-pre-create-the-dr-objects-with.md).
   `switch` creates a mirrored PV and claim that are missing, and reports `exists` for one that is already there.
   Run `switch` with the same peer flags, the same `-pv-suffix` and the same `-claim-suffix` that you gave `mirror`, because it derives the replacement again from them.

4. **Stop the writers yourself.** Scale the owner of every pod that mounts the namespace's claims to zero, and note each replica count.
   Wait until those pods are gone, because a claim with a pod on it stays Terminating and `switch` refuses to delete it.
   You should now see no pod of the namespace that mounts one of the claims.
   Stop them before the promote as well, because a promote freezes the source and a frozen source drops appends it has already acknowledged, without an error.

5. **Fail over, without letting the tool restart the pods.** Run `failover` as in [Fail over: one Kubernetes cluster, DNS name](dr8-fail-over-one-kubernetes-cluster-dns.md), and add `-restart-pods=false`, as that page's third step shows.
   Without it the tool scales the owners back at its last step, before any claim has been rebound.
   You should now see the promote and demote lines that page describes, and no DNS change for an IP-named volume.
   The plan carries a warning that the pairs have an IP literal for `server` and that this command does not move a claim.
   That warning does not stop a real run.
   verify: that the original claims are not remounted by any pod, with the restart flag set to false and the owners scaled to zero by hand.

6. **Plan the switch from a file of your original PVs.** List each PV with its claim's namespace and its mirrored-from annotation:

   ```sh
   kubectl get pv -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.claimRef.namespace}{"\t"}{.metadata.annotations.csi\.qumulo\.com/mirrored-from}{"\n"}{end}'
   kubectl get pv orders-db-pv orders-files-pv -o yaml > acme-apps-pvs.yaml
   ```

   Put in the file only the PVs whose claim is in `acme-apps` and whose third column is empty; a PV with a value there is a mirrored PV.
   The tool reads a file that holds a `kubectl` list.
   Then plan; a dry run is the default and changes nothing.

   ```sh
   go run ./cmd/qumulo-csi-repoint switch -f acme-apps-pvs.yaml \
     -peer-server 203.0.113.60 \
     -peer-api-url https://qumulo-west.acme.example.com:8000 \
     -peer-token-file ./qumulo-west.token \
     -pv-suffix=-dr -claim-suffix=-dr > acme-apps-switch.yaml
   ```

   You should now see, in `acme-apps-switch.yaml`, the line `# topology: ip` and a list headed `PVCs to re-bind`, with one line for each claim.
   Each line reads `namespace/claim: original PV -> mirrored PV  (claim replacement)`, such as `acme-apps/orders-db: orders-db-pv -> orders-db-pv-dr  (claim orders-db-dr)`.
   Confirm that every line starts with `acme-apps/` and that no PV name carries the suffix twice; if one does, fix the file and plan again.
   You should then see the manifest of each replacement claim, and the line `# dry run: nothing was changed` on the error stream.
   A line starting `# WARNING: PV` means an original PV is not `Retain`; fix it as in step 2.
   verify: that the peer server value you give is the address the mirrored PV should carry on your Qumulo clusters.

7. **Get the commands and run them by hand.** Run the command from step 6 again with `-dry-run=false`; with `-f` it deletes nothing.
   You should now see a block that starts `# -f: the claims are not deleted by this command.`, then four `kubectl` commands for each claim.
   The run then ends with an error that starts `refusing to delete claims with -f`; with `-f` this is expected, and nothing was deleted.
   For each claim, run the commands in order: `describe` must show `Used By:` as `<none>`, `delete` removes the claim, and `get` must answer NotFound.
   Then apply the replacement claims with `kubectl apply -f acme-apps-switch.yaml`, as the last printed line says.
   verify: whether the original claim's `VolumeReplication` keeps the claim Terminating after the delete.

8. **Point the workloads at the replacement claims and bring them back.** In each owner's pod template, change every volume that names an original claim, such as `orders-db`, to the replacement claim, such as `orders-db-dr`.
   Then scale each owner to the replica count you noted in step 4.
   You should now see each pod mount its claim on the peer Qumulo cluster.
   verify: how to point a StatefulSet whose claims come from `volumeClaimTemplates` at the replacement claims.
   verify: that a recreated pod mounts the peer Qumulo cluster through the replacement claim and reads the data it had at the recovery point.
   verify: that the replacement claim reaches `Bound` on the mirrored PV.

## What the tool refuses

- A real `switch` refuses with `refusing to switch` while the plan carries a warning.
- It refuses while a pod still mounts a claim it would delete, and names the pod.
- That pod check counts every pod in the claim's namespace whose spec names the claim, whatever its phase, so delete a finished Job pod that names one.
- It refuses when the pods could not be read, and deletes nothing.
- With `-f` and a real run it deletes nothing and prints the `kubectl` commands to run by hand.
- A plan that mixes DNS-named and IP-named volumes gives a warning, so a real run refuses; see [Which failover applies to you](../decisions/which-failover-applies.md#if-you-have-both).
- A DNS-named volume in the set needs no claim change.

## Reading a real run without `-f`

- The run first deletes every planned claim, waiting up to 30 seconds for each, and only then creates the replacements in a second pass.
- Each claim that goes prints `# deleted PVC acme-apps/orders-db (its PV is Retain; the data is untouched)`.
- Each replacement prints `# created PVC`, or `# exists PVC` when the claim is already there, followed by the claim and the mirrored PV it is bound to.
- A claim that does not go in time is reported as `NOT DONE`, its replacement is not created, and the other claims carry on.
- Such a run ends with an error that starts `switch not done for`.
- A failed delete call, or a failed create of a mirrored PV, stops the run at once, and claims already deleted are left without their replacement.
- A delete of a claim that is already gone counts as done, and a PV or claim already there is reported `exists`.
- A run that ends well prints `# now recreate the pods listed above`.
- verify: what state a mirrored claim and its PV end in after a run without `-f` deleted that claim, and how to bring it back.
- For a failover that stopped part way, see [Recover from a half-done failover](dr14-recover-from-a-half-done-failover.md).

## After the switch

- The mirrored PV's `server` is the peer server value you gave, and the handle names the same peer, so a later move is another rebind if that value is an IP address.
- The original PV and the data on the old Qumulo cluster stay, because the PV is `Retain`.
- verify: how to move back to the original Qumulo cluster with an IP address, since `failback` does not move a claim and `switch` plans from the original PVs.
- To read how the old side catches up, see [Failover versus failback](../concepts/failover-versus-failback.md#on-the-old-source-after-a-failover).

## Where to go next

- [qumulo-csi-repoint command](../reference/qumulo-csi-repoint.md) lists every flag and refusal.
- [Choose addressing before provisioning](../evaluate/ev8-choose-addressing-before-provisioning-dns-name.md) explains why a DNS name avoids the rebind.
- [Understand what replication, recovery points and failover mean here](dr1-replication-recovery-points-failover.md)
