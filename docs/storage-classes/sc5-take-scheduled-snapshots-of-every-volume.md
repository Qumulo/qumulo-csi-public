---
title: 'Take scheduled snapshots of every volume in a class'
description: Set snapshotSchedule on a StorageClass so that each volume gets a Qumulo snapshot policy, upgrade the release, and confirm the policy exists on the Qumulo cluster.
type: howto
areas: [chart, provisioning]
requires: ['../install/in2-install-with-helm.md']
review: draft; agent-checked 2026-12-17; v0.1.5 (258e7b8); 16/28 found; 3 link-only; 5 open; 4 unchecked
---

# Take scheduled snapshots of every volume in a class

This page is for a platform administrator who wants every volume of a class to be snapshotted on a schedule, with no [snapshot](../glossary.md#snapshot-qumulo-kubernetes) object for each claim.
It sets `snapshotSchedule` on a [StorageClass](../glossary.md#storageclass-kubernetes), so that the driver attaches a [snapshot policy](../glossary.md#snapshot-policy-qumulo) to each volume on the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes).
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com`, the folder `/acme/volumes`, and the Secret `qumulo-api-token`.

## What to know first

- The driver creates one snapshot policy for each volume when it provisions the volume.
- The policy is named `csi-<volume>`, where `<volume>` is the name of the volume.
- The policy takes snapshots of the volume's directory on the Qumulo cluster.
- The driver deletes the policy when it deletes the volume.
- These scheduled snapshots are invisible to Kubernetes: no `VolumeSnapshot` object represents one.
- A claim cannot restore from a scheduled snapshot with a `dataSource`.
- `DeleteSnapshot` refuses a scheduled snapshot with `FailedPrecondition`, so it cannot be deleted through the driver.
- Scheduled snapshots and `VolumeSnapshot` objects both work on the same volume.
- A policy that an administrator created on the same directory is never adopted or deleted by the driver.
- A StorageClass's parameters cannot be changed once the class exists, so a different schedule needs a new class.
- The token needs the snapshot policy read and write privileges; see [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md).
- For the setup of `VolumeSnapshot` objects, see [Turn on Kubernetes snapshots](../install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md).

## Steps

1. **Choose the schedule.** The forms, the `keep=` and `tz=` modifiers and their limits are in [Schedule snapshots](../snapshots/sn3-schedule-snapshots.md).

   You should now have one schedule string, such as `daily@02:00,keep=7days,tz=UTC`.

2. **Add the schedule to a class in your values file.**

   ```yaml
   storageClasses:
     - name: acme-nightly
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/volumes
       snapshotSchedule: "daily@02:00,keep=7days,tz=UTC"
   ```

   The chart refuses a schedule the driver cannot parse, so a typo fails the upgrade rather than the first claim.
   You should now have a values file with a class that carries a schedule.

3. **Upgrade the release.** Use the same chart version and values file as the install.

   ```sh
   helm upgrade qumulo-csi oci://ghcr.io/qumulo/qumulo-csi-public/charts/qumulo-csi-driver \
     --version 0.1.5 \
     --namespace qumulo-csi \
     --values values.yaml
   ```

   You should now see Helm print `STATUS: deployed`.

4. **Provision a test volume.** Follow [Create a first test volume](../install/in9-create-a-first-test-volume.md) with `acme-nightly` in place of the class named there.
   Then list the snapshot policies of the Qumulo cluster.
   You should now see a policy named `csi-` followed by the volume name, with the schedule you set.
   verify: that the policy exists on the Qumulo cluster with the schedule and time zone you set, and that it disappears when you delete the claim.
   verify: that a schedule with no `keep=` leaves its snapshots without an expiry.

## If a claim stays `Pending`

- Read the events of the claim.

  ```sh
  kubectl -n qumulo-csi describe pvc <claim>
  ```

- A message about the snapshot schedule appears only for a class made outside the chart, because the chart refuses a bad schedule at install or upgrade.
- That message names what is wrong and lists the accepted forms.
- A message that `hourly` is not supported means the class still carries the old `hourly:MM` form; re-create the class with `every=1h` or `daily@HH:MM`.
- A message that the policy could not be attached means the token lacks the snapshot policy privileges, or the Qumulo cluster refused the schedule.

## Where to go next

- [Create a shared-subdirectory class](sc1-create-a-shared-subdirectory-class-the.md)
- [Create a dedicated-export class](sc2-create-a-dedicated-export-class.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
