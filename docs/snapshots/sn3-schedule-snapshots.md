---
title: 'Schedule snapshots'
description: Choose a snapshotSchedule for a class, know what each form means, and know how scheduled snapshots differ from the ones a VolumeSnapshot asks for.
type: howto
areas: [provisioning, chart]
requires: ['../storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md']
review: draft; agent-checked 2026-12-18; v0.1.5 (258e7b8); 40/53 found; 4 link-only; 9 open
---

# Schedule snapshots

This page is for a platform administrator who wants the volumes of a class snapshotted on a timetable.
It helps you choose the `snapshotSchedule` value and tells you what the driver does with it.
The full procedure to put the value in a class and upgrade the release is in [Take scheduled snapshots of every volume in a class](../storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md), and this page does not repeat it.
For the terms, see the [glossary](../glossary.md).
The examples use the Qumulo cluster `qumulo.acme.example.com` and the class `acme-nightly`.

## What to know first

- A schedule is a parameter of a [StorageClass](../glossary.md#storageclass-kubernetes), and it applies to each volume that the class provisions.
- The driver turns it into one [snapshot policy](../glossary.md#snapshot-policy-qumulo) on the [Qumulo cluster](../glossary.md#cluster-qumulo-kubernetes) for each volume.
- The policy is named `csi-<volume>`, and the `csi-` prefix is how the driver recognises its own policies.
- The policy takes snapshots of the volume's directory.
- The driver deletes the policy when it deletes the volume.
- If the volume's directory is gone but its policy is found, the driver deletes only a policy whose own source is gone too.
- The driver never adopts or deletes a policy that does not carry its name, so a policy that an administrator made on the same directory is left alone.
- The driver does not compare a schedule with an existing policy of the same name, because a class's parameters cannot change.
- A schedule is therefore fixed when the volume is provisioned, and a new schedule needs a new class and new volumes.
- Scheduled snapshots are not `VolumeSnapshot` objects, so Kubernetes does not list them.
- The driver lists no snapshot that a policy took, so a claim cannot be restored from one with a `dataSource`.
- The driver refuses to delete a scheduled snapshot with `FailedPrecondition`.
- To get a copy to restore from, take a [Kubernetes snapshot](sn2-take-a-snapshot.md), which can exist on the same volume.
- For the kinds, see [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md).
- The token needs the snapshot policy privileges, as [Create an API token and a role with the provisioning privileges](../prepare-qumulo/qp1-create-an-api-token-and-a.md) describes.

## The forms of the schedule

| Form | Meaning | Limits |
|---|---|---|
| `every=Nm` | every N minutes, all day, every day | N from 1 to 59 |
| `every=Nh` | every N hours, all day, every day | N from 1 to 23 |
| `daily@HH:MM` | every day at that time | hour 0 to 23, minute 0 to 59 |
| `weekly@DAY,HH:MM` | once a week at that time | `DAY` is `SUN` or `SUNDAY`, and the other days likewise |
| `monthly@D,HH:MM` | once a month at that time | `D` is 1 to 27, or `last` |

- `DAY` is not case-sensitive.
- `monthly@last,HH:MM` takes the snapshot on the last day of the month.
- A day of the month above 27 is refused, so a schedule never skips a short month.
- There is no `hourly` form, and the driver refuses `hourly:MM` with a message that names `every=1h` and `daily@HH:MM`.

## The two modifiers

- Each form may be followed by `,keep=<duration>` and `,tz=<zone>`, in either order.
- Each modifier may be given once, and a second one is refused.
- `keep=` sets how long the Qumulo cluster keeps each snapshot, such as `7days`.
- The units are `months`, `weeks`, `days`, `hours` and `minutes`.
- The quantity must be at least 1 and below 100, so write a year as `12months`.
- `keep=never` is accepted.
- A schedule with no `keep=` leaves the retention empty.
- verify: that a schedule with no `keep=` takes snapshots that never expire on the Qumulo cluster.
- `tz=` names the zone in which the Qumulo cluster reads the time, and it must be an IANA zone name.
- Without `tz=`, the zone is `UTC`.
- Zone names are case-sensitive, so `tz=utc` is refused.
- `tz=Local` is refused.

## Steps

1. **Pick the form that matches your recovery need.** A rollback after an error needs a recent snapshot, so use `every=Nh`; a daily safety copy uses `daily@HH:MM`.
   You should now have a schedule string, such as `daily@02:00,keep=7days,tz=UTC`.

2. **Check the retention against capacity.** Each snapshot lives until its `keep=` ends.
   verify: how much capacity your snapshots use on the Qumulo cluster at your change rate.

3. **Put the string in a class and upgrade the release.** Follow [Take scheduled snapshots of every volume in a class](../storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md) for the values file and the upgrade.

   ```yaml
   storageClasses:
     - name: acme-nightly
       server: qumulo.acme.example.com
       secretName: qumulo-api-token
       basePath: /acme/volumes
       snapshotSchedule: "daily@02:00,keep=7days,tz=UTC"
   ```

   You should now have a class with the schedule.

4. **Provision a volume and look for the policy on the Qumulo cluster.** Ask your Qumulo storage administrator to list the snapshot policies.
   You should now see a policy `csi-<volume>` with the schedule you chose.
   verify: that the policy shows the frequency, time and zone you set, and that its snapshots appear when it fires.

## What the driver does not say

- The driver does not set a name for the snapshots of a policy; the Qumulo cluster gives them its default name.
- The driver tells a scheduled snapshot from any other by its policy ID and never by its name.
- verify: the name the Qumulo cluster gives a scheduled snapshot, and whether a volume's `.snapshot` folder lists it.
- verify: what the Qumulo cluster does with the snapshots of a policy after the driver deletes the policy.

## If the schedule is refused

- The message names what is wrong and lists the accepted forms.
- The chart refuses a schedule that does not parse at install or upgrade, so a bad value never reaches a claim.
- A class made outside the chart with a schedule that does not parse leaves the claim `Pending` with that message in its events.
- A message that the policy could not be attached means the token lacks the policy privileges, or the Qumulo cluster refused the schedule.

## Where to go next

- [Take scheduled snapshots of every volume in a class](../storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md)
- [Tell the kinds of snapshot apart](sn1-tell-the-kinds-of-snapshot-apart.md)
- [StorageClass parameters](../reference/storageclass-parameters.md)
