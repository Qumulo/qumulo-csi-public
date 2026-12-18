# Driver documentation

Pages for the Qumulo CSI driver, written against driver release v0.1.5 (commit 258e7b8).

## What do you want to do?

### Decide whether and how to adopt the driver

When I consider Qumulo storage for Kubernetes, I want to know what the driver supports and what I must decide up front, so I can plan without surprises later.

- [Check platform support (Kubernetes, OpenShift, distributions)](evaluate/ev1-check-platform-support-kubernetes-openshift-distributions.md) (EV1)
- [Check features and limits](evaluate/ev2-check-features-and-limits.md) (EV2)
- [Read the known issues and the boundaries that are not defects](evaluate/ev3-read-the-known-issues-and-the.md) (EV3)
- [Understand how the driver works](evaluate/ev4-understand-how-the-driver-works.md) (EV4)
- [Tell this driver apart from Qumulo's older CSI driver (`qumulo.csi.k8s.io`)](evaluate/ev5-tell-this-driver-apart-from-qumulo.md) (EV5)
- [Choose a volume layout (shared subdirectory, dedicated export, per-AD folders)](evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md) (EV6)
- [Choose the DR topology: one or two Kubernetes clusters](evaluate/ev7-choose-the-dr-topology-one-or.md) (EV7)
- [Choose addressing before provisioning: DNS name or IP address](evaluate/ev8-choose-addressing-before-provisioning-dns-name.md) (EV8)
- [Choose a replication mode and the RPO it gives](evaluate/ev9-choose-a-replication-mode-and-the.md) (EV9)
- [Plan capacity and scale](evaluate/ev10-plan-capacity-and-scale.md) (EV10)

### Prepare the Qumulo cluster

When the platform team asks for Qumulo storage, I want to set up the Qumulo side once and correctly, so the driver works with the least privilege it needs.

- [Create an API token and a role with the provisioning privileges](prepare-qumulo/qp1-create-an-api-token-and-a.md) (QP1)
- [Add the five replication privileges on both Qumulo clusters](prepare-qumulo/qp2-add-the-five-replication-privileges-on.md) (QP2)
- [Export the base folder for the driver](prepare-qumulo/qp3-export-the-base-folder-for-the.md) (QP3)
- [Turn on NFSv4 for dedicated exports](prepare-qumulo/qp4-turn-on-nfsv4-for-dedicated-exports.md) (QP4)
- [Separate storage and management addresses; set up network tenants](prepare-qumulo/qp5-separate-storage-and-management-addresses-set.md) (QP5)
- [Prepare Kerberos on the Qumulo side (keytab, allow_any_uid)](prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md) (QP6)
- [Open the replication path between the two Qumulo clusters (TCP 3712, versions)](prepare-qumulo/qp7-open-the-replication-path-between-the.md) (QP7)

### Install and connect the driver

When I add Qumulo storage to a Kubernetes or OpenShift cluster, I want to install the driver and prove it can reach the Qumulo cluster, so I can hand storage to application teams.

- [Check the prerequisites](install/in1-check-the-prerequisites.md) (IN1)
- [Install with Helm](install/in2-install-with-helm.md) (IN2)
- [Install from rendered manifests (GitOps)](install/in3-install-from-rendered-manifests-gitops.md) (IN3)
- [Install in an air-gapped environment](install/in4-install-in-an-air-gapped-environment.md) (IN4)
- [Install on OpenShift](install/in5-install-on-openshift.md) (IN5)
- [Install where a platform team owns SCCs and bindings](install/in6-install-where-a-platform-team-owns.md) (IN6)
- [Install behind a proxy, or with a private CA](install/in7-install-behind-a-proxy-or-with.md) (IN7)
- [Verify the install](install/in8-verify-the-install.md) (IN8)
- [Create a first test volume](install/in9-create-a-first-test-volume.md) (IN9)
- [Turn on Kubernetes snapshots (CRDs, snapshot controller)](install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md) (IN10)
- [Install csi-addons for replication](install/in11-install-csi-addons-for-replication.md) (IN11)
- [Recover an install that admission refused](install/in12-recover-an-install-that-admission-refused.md) (IN12)

### Offer storage to application teams

When application teams need persistent storage, I want to offer the right storage classes, so they get the access, layout and size they need without asking me each time.

- [Create a shared-subdirectory class (the default)](storage-classes/sc1-create-a-shared-subdirectory-class-the.md) (SC1)
- [Create a dedicated-export class](storage-classes/sc2-create-a-dedicated-export-class.md) (SC2)
- [Serve two Qumulo clusters from one release](storage-classes/sc3-serve-two-qumulo-clusters-from-one.md) (SC3)
- [Use a Qumulo network tenant](storage-classes/sc4-use-a-qumulo-network-tenant.md) (SC4)
- [Take scheduled snapshots of every volume in a class](storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md) (SC5)
- [Choose the NFS version and mount options](storage-classes/sc6-choose-the-nfs-version-and-mount.md) (SC6)
- [Restrict which machines can mount](storage-classes/sc7-restrict-which-machines-can-mount.md) (SC7)
- [Allow volume expansion](storage-classes/sc8-allow-volume-expansion.md) (SC8)
- [Adopt an existing Qumulo folder as a volume](storage-classes/sc9-adopt-an-existing-qumulo-folder-as.md) (SC9)
- [Change a class safely, knowing what happens to existing volumes](storage-classes/sc10-change-a-class-safely-knowing-what.md) (SC10)
- [Move workloads to a new class](storage-classes/sc11-move-workloads-to-a-new-class.md) (SC11)
- [Write a complete values file](storage-classes/sc12-write-a-complete-values-file.md) (SC12)

### Use volumes in applications

When my application needs files that outlive its pods, I want to claim, share and grow a volume, so my workload keeps its data.

- [Request a volume](volumes/vo1-request-a-volume.md) (VO1)
- [Share one volume between many pods](volumes/vo2-share-one-volume-between-many-pods.md) (VO2)
- [Use volumes in a StatefulSet](volumes/vo3-use-volumes-in-a-statefulset.md) (VO3)
- [Mount a volume read-only](volumes/vo4-mount-a-volume-read-only.md) (VO4)
- [Run as non-root and get file permissions right](volumes/vo5-run-as-non-root-and-get.md) (VO5)
- [Make a volume bigger](volumes/vo6-make-a-volume-bigger.md) (VO6)
- [Copy a volume](volumes/vo7-copy-a-volume.md) (VO7)
- [Delete a volume and know what is kept](volumes/vo8-delete-a-volume-and-know-what.md) (VO8)
- [Find the Qumulo directory behind a volume](volumes/vo9-find-the-qumulo-directory-behind-a.md) (VO9)

### Protect data with snapshots and restore it

When an application's data matters, I want point-in-time copies I can restore from, so I can undo a bad change or a deletion.

- [Tell the kinds of snapshot apart](snapshots/sn1-tell-the-kinds-of-snapshot-apart.md) (SN1)
- [Take a snapshot](snapshots/sn2-take-a-snapshot.md) (SN2)
- [Schedule snapshots](snapshots/sn3-schedule-snapshots.md) (SN3)
- [Delete a snapshot](snapshots/sn4-delete-a-snapshot.md) (SN4)
- [Restore into a new volume and reconnect the workload](snapshots/sn5-restore-into-a-new-volume-and.md) (SN5)
- [Check the restored data](snapshots/sn6-check-the-restored-data.md) (SN6)
- [Restore after the source volume is gone](snapshots/sn7-restore-after-the-source-volume-is.md) (SN7)
- [Restore from a scheduled snapshot](snapshots/sn8-restore-from-a-scheduled-snapshot.md) (SN8)
- [Use a backup tool such as Velero](snapshots/sn9-use-a-backup-tool-such-as.md) (SN9)
- [Pick the right recovery for a given loss](snapshots/sn10-pick-the-right-recovery-for-a.md) (SN10)

### Recover from a site failure

When the site that holds my primary Qumulo cluster may fail, I want selected volumes copied to a second Qumulo cluster and a tested way to move workloads there and back, so I keep applications running with a known amount of data loss.

- [Understand what replication, recovery points and failover mean here](site-failure/dr1-replication-recovery-points-failover.md) (DR1)
- [Create the replication Secret (one token per Qumulo cluster)](site-failure/dr2-create-the-replication-secret-one-token.md) (DR2)
- [Create one replication class per direction](site-failure/dr3-create-one-replication-class-per-direction.md) (DR3)
- [Protect selected volumes](site-failure/dr4-protect-selected-volumes.md) (DR4)
- [Pre-create the DR objects with `mirror`](site-failure/dr5-pre-create-the-dr-objects-with.md) (DR5)
- [Confirm protection is working](site-failure/dr6-confirm-protection-is-working.md) (DR6)
- [Rehearse a failover (DR drill)](site-failure/dr7-rehearse-a-failover-dr-drill.md) (DR7)
- [Fail over: one Kubernetes cluster, DNS name](site-failure/dr8-fail-over-one-kubernetes-cluster-dns.md) (DR8)
- [Fail over: IP addresses (`switch`)](site-failure/dr9-fail-over-ip-addresses-switch.md) (DR9)
- [Fail over with DNS outside Route53](site-failure/dr10-fail-over-with-dns-outside-route53.md) (DR10)
- [Fail over: two Kubernetes clusters](site-failure/dr11-fail-over-two-kubernetes-clusters.md) (DR11)
- [Know what a forced failover loses](site-failure/dr12-know-what-a-forced-failover-loses.md) (DR12)
- [Check the applications on the DR site](site-failure/dr13-check-the-applications-on-the-dr.md) (DR13)
- [Recover from a half-done failover](site-failure/dr14-recover-from-a-half-done-failover.md) (DR14)
- [Fail back](site-failure/dr15-fail-back.md) (DR15)
- [Confirm everything is back to normal](site-failure/dr16-confirm-everything-is-back-to-normal.md) (DR16)
- [Use snapshots during and after a failover](site-failure/dr17-use-snapshots-during-and-after-a.md) (DR17)
- [Recover writes a resync discarded: the revert snapshot](site-failure/dr18-recover-writes-a-resync-discarded-revert.md) (DR18)
- [Re-protect after a plain Disable](site-failure/dr19-re-protect-after-a-plain-disable.md) (DR19)
- [Turn replication off](site-failure/dr20-turn-replication-off.md) (DR20)

### Watch the driver in production

When the driver is in production, I want to see its health and be alerted before users notice, so I can keep storage reliable.

- [Know what works with no configuration](monitor/mo1-know-what-works-with-no-configuration.md) (MO1)
- [Turn on the driver's metrics](monitor/mo2-turn-on-the-driver-s-metrics.md) (MO2)
- [Install the dashboard](monitor/mo3-install-the-dashboard.md) (MO3)
- [Set up alerts](monitor/mo4-set-up-alerts.md) (MO4)
- [Watch replication health and the RPO](monitor/mo5-watch-replication-health-and-the-rpo.md) (MO5)
- [Watch capacity](monitor/mo6-watch-capacity.md) (MO6)
- [Read the logs and change the log level](monitor/mo7-read-the-logs-and-change-the.md) (MO7)
- [List what the driver created on each Qumulo cluster](monitor/mo8-list-what-the-driver-created-on.md) (MO8)
- [Monitor on OpenShift](monitor/mo9-monitor-on-openshift.md) (MO9)

### Secure and audit the driver

When I approve the driver for production, I want to see how it handles credentials, privileges, encryption and images, so I can sign off with evidence.

- [Check how the API token is stored and scoped](secure/se1-check-how-the-api-token-is.md) (SE1)
- [Turn on TLS to the Qumulo API and trust a private CA](secure/se2-turn-on-tls-to-the-qumulo.md) (SE2)
- [Know what is not encrypted, and encrypt NFS with Kerberos](secure/se3-know-what-is-not-encrypted-and.md) (SE3)
- [Review the RBAC the driver needs](secure/se4-review-the-rbac-the-driver-needs.md) (SE4)
- [Audit what the chart's SCC allows](secure/se5-audit-what-the-chart-s-scc.md) (SE5)
- [Pass policy engines (Gatekeeper, Kyverno)](secure/se6-pass-policy-engines-gatekeeper-kyverno.md) (SE6)
- [Check the images for vulnerabilities](secure/se7-check-the-images-for-vulnerabilities.md) (SE7)
- [Verify where the images came from](secure/se8-verify-where-the-images-came-from.md) (SE8)
- [Know what the driver logs and how it keeps secrets out](secure/se9-know-what-the-driver-logs-and.md) (SE9)

### Upgrade, change and remove

When the driver, the Qumulo cluster or the Kubernetes cluster changes, I want to make the change without losing data or access, so production keeps running.

- [Upgrade the driver on Kubernetes](maintain/ma1-upgrade-the-driver-on-kubernetes.md) (MA1)
- [Upgrade the driver on OpenShift](maintain/ma2-upgrade-the-driver-on-openshift.md) (MA2)
- [Recover an upgrade that failed part-way](maintain/ma3-recover-an-upgrade-that-failed-part-way.md) (MA3)
- [Rotate an API token](maintain/ma4-rotate-an-api-token.md) (MA4)
- [Do planned maintenance on a Qumulo cluster](maintain/ma5-do-planned-maintenance-on-a-qumulo-cluster.md) (MA5)
- [Upgrade Qumulo Core when replication is on](maintain/ma6-upgrade-qumulo-core-when-replication-is-on.md) (MA6)
- [Add a second Qumulo cluster later](maintain/ma7-add-a-second-qumulo-cluster-later.md) (MA7)
- [Move from Qumulo's older CSI driver](maintain/ma8-move-from-qumulo-s-older-csi-driver.md) (MA8)
- [Uninstall the driver](maintain/ma9-uninstall-the-driver.md) (MA9)

### Fix a problem

When something does not work, I want to go from the symptom I see to its cause and fix, so I can restore service quickly.

- [Pod stuck in ContainerCreating](fix/fx1-pod-stuck-in-containercreating.md) (FX1)
- [Mount timeout](fix/fx2-mount-timeout.md) (FX2)
- [Pod will not terminate](fix/fx3-pod-will-not-terminate.md) (FX3)
- [Volume mounted read-write when it should be read-only](fix/fx4-volume-mounted-read-write-when-it.md) (FX4)
- [Permission denied inside the pod](fix/fx5-permission-denied-inside-the-pod.md) (FX5)
- [File locking does not work across nodes](fix/fx6-file-locking-does-not-work-across.md) (FX6)
- [Kerberos mounts fail](fix/fx7-kerberos-mounts-fail.md) (FX7)
- [One node is slow while others are fine](fix/fx8-one-node-is-slow-while-others.md) (FX8)
- [Image pull failures](fix/fx9-image-pull-failures.md) (FX9)
- [`basePath` does not exist](fix/fx10-basepath-does-not-exist.md) (FX10)
- [No covering export](fix/fx11-no-covering-export.md) (FX11)
- [`dedicated-export` refused under NFSv4](fix/fx12-dedicated-export-refused-under-nfsv4.md) (FX12)
- [Unknown StorageClass parameter](fix/fx13-unknown-storageclass-parameter.md) (FX13)
- [The Qumulo cluster did not answer](fix/fx14-the-qumulo-cluster-did-not-answer.md) (FX14)
- [PVC stuck at "already exists"](fix/fx15-pvc-stuck-at-already-exists.md) (FX15)
- [DeleteVolume refused](fix/fx16-deletevolume-refused.md) (FX16)
- [A StorageClass change seems ignored](fix/fx17-a-storageclass-change-seems-ignored.md) (FX17)
- [Expansion fails](fix/fx18-expansion-fails.md) (FX18)
- [A StorageClass names a Secret that does not work](fix/fx19-a-storageclass-names-a-secret-that.md) (FX19)
- [Proxy and CA failures on OpenShift](fix/fx20-proxy-and-ca-failures-on-openshift.md) (FX20)
- [Replication metrics are missing or frozen](fix/fx21-replication-metrics-missing-or-frozen.md) (FX21)
- [Replication setup errors: missing token key, 403 on a privilege, wrong peer](fix/fx22-replication-setup-errors-missing-token-key.md) (FX22)
- [`qumulo-csi-repoint` finds no mirrored pairs](fix/fx23-qumulo-csi-repoint-finds-no-mirrored.md) (FX23)
- [Snapshot and restore errors: missing CRDs, `OutOfRange`, `ResourceExhausted`](fix/fx24-snapshot-and-restore-errors-missing-crds.md) (FX24)
- [Re-enabling replication is refused](fix/fx25-re-enabling-replication-is-refused.md) (FX25)
- [Collect logs for a support case](fix/fx26-collect-logs-for-a-support-case.md) (FX26)

## I am a ...

### Platform administrator

Installs and upgrades the driver, offers storage classes, runs DR with the SRE.

- [Decide whether and how to adopt the driver](#decide-whether-and-how-to-adopt-the-driver): [EV4](evaluate/ev4-understand-how-the-driver-works.md), [EV5](evaluate/ev5-tell-this-driver-apart-from-qumulo.md), [EV6](evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md), [EV8](evaluate/ev8-choose-addressing-before-provisioning-dns-name.md)
- [Install and connect the driver](#install-and-connect-the-driver): [IN1](install/in1-check-the-prerequisites.md), [IN2](install/in2-install-with-helm.md), [IN3](install/in3-install-from-rendered-manifests-gitops.md), [IN4](install/in4-install-in-an-air-gapped-environment.md), [IN5](install/in5-install-on-openshift.md), [IN6](install/in6-install-where-a-platform-team-owns.md), [IN7](install/in7-install-behind-a-proxy-or-with.md), [IN8](install/in8-verify-the-install.md), [IN9](install/in9-create-a-first-test-volume.md), [IN10](install/in10-turn-on-kubernetes-snapshots-crds-snapshot.md), [IN11](install/in11-install-csi-addons-for-replication.md), [IN12](install/in12-recover-an-install-that-admission-refused.md)
- [Offer storage to application teams](#offer-storage-to-application-teams): [SC1](storage-classes/sc1-create-a-shared-subdirectory-class-the.md), [SC2](storage-classes/sc2-create-a-dedicated-export-class.md), [SC3](storage-classes/sc3-serve-two-qumulo-clusters-from-one.md), [SC4](storage-classes/sc4-use-a-qumulo-network-tenant.md), [SC5](storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md), [SC6](storage-classes/sc6-choose-the-nfs-version-and-mount.md), [SC7](storage-classes/sc7-restrict-which-machines-can-mount.md), [SC8](storage-classes/sc8-allow-volume-expansion.md), [SC9](storage-classes/sc9-adopt-an-existing-qumulo-folder-as.md), [SC10](storage-classes/sc10-change-a-class-safely-knowing-what.md), [SC11](storage-classes/sc11-move-workloads-to-a-new-class.md), [SC12](storage-classes/sc12-write-a-complete-values-file.md)
- [Protect data with snapshots and restore it](#protect-data-with-snapshots-and-restore-it): [SN1](snapshots/sn1-tell-the-kinds-of-snapshot-apart.md), [SN3](snapshots/sn3-schedule-snapshots.md), [SN7](snapshots/sn7-restore-after-the-source-volume-is.md), [SN9](snapshots/sn9-use-a-backup-tool-such-as.md), [SN10](snapshots/sn10-pick-the-right-recovery-for-a.md)
- [Recover from a site failure](#recover-from-a-site-failure): [DR1](site-failure/dr1-replication-recovery-points-failover.md), [DR2](site-failure/dr2-create-the-replication-secret-one-token.md), [DR3](site-failure/dr3-create-one-replication-class-per-direction.md), [DR4](site-failure/dr4-protect-selected-volumes.md), [DR5](site-failure/dr5-pre-create-the-dr-objects-with.md), [DR6](site-failure/dr6-confirm-protection-is-working.md), [DR7](site-failure/dr7-rehearse-a-failover-dr-drill.md), [DR8](site-failure/dr8-fail-over-one-kubernetes-cluster-dns.md), [DR9](site-failure/dr9-fail-over-ip-addresses-switch.md), [DR10](site-failure/dr10-fail-over-with-dns-outside-route53.md), [DR11](site-failure/dr11-fail-over-two-kubernetes-clusters.md), [DR15](site-failure/dr15-fail-back.md), [DR16](site-failure/dr16-confirm-everything-is-back-to-normal.md), [DR17](site-failure/dr17-use-snapshots-during-and-after-a.md), [DR19](site-failure/dr19-re-protect-after-a-plain-disable.md), [DR20](site-failure/dr20-turn-replication-off.md)
- [Watch the driver in production](#watch-the-driver-in-production): [MO2](monitor/mo2-turn-on-the-driver-s-metrics.md), [MO6](monitor/mo6-watch-capacity.md)
- [Secure and audit the driver](#secure-and-audit-the-driver): [SE2](secure/se2-turn-on-tls-to-the-qumulo.md)
- [Upgrade, change and remove](#upgrade-change-and-remove): [MA1](maintain/ma1-upgrade-the-driver-on-kubernetes.md), [MA2](maintain/ma2-upgrade-the-driver-on-openshift.md), [MA3](maintain/ma3-recover-an-upgrade-that-failed-part-way.md), [MA4](maintain/ma4-rotate-an-api-token.md), [MA5](maintain/ma5-do-planned-maintenance-on-a-qumulo-cluster.md), [MA7](maintain/ma7-add-a-second-qumulo-cluster-later.md), [MA8](maintain/ma8-move-from-qumulo-s-older-csi-driver.md), [MA9](maintain/ma9-uninstall-the-driver.md)

### OpenShift cluster admin (platform team)

Grants or applies the SCC and bindings the install needs; audits what they allow.

- [Install and connect the driver](#install-and-connect-the-driver): [IN6](install/in6-install-where-a-platform-team-owns.md), [IN12](install/in12-recover-an-install-that-admission-refused.md)
- [Watch the driver in production](#watch-the-driver-in-production): [MO9](monitor/mo9-monitor-on-openshift.md)
- [Secure and audit the driver](#secure-and-audit-the-driver): [SE4](secure/se4-review-the-rbac-the-driver-needs.md), [SE5](secure/se5-audit-what-the-chart-s-scc.md), [SE6](secure/se6-pass-policy-engines-gatekeeper-kyverno.md)
- [Upgrade, change and remove](#upgrade-change-and-remove): [MA2](maintain/ma2-upgrade-the-driver-on-openshift.md)

### Qumulo storage administrator

Creates tokens and roles, exports the base folder, opens the replication path, copies data out on the Qumulo side.

- [Prepare the Qumulo cluster](#prepare-the-qumulo-cluster): [QP1](prepare-qumulo/qp1-create-an-api-token-and-a.md), [QP2](prepare-qumulo/qp2-add-the-five-replication-privileges-on.md), [QP3](prepare-qumulo/qp3-export-the-base-folder-for-the.md), [QP4](prepare-qumulo/qp4-turn-on-nfsv4-for-dedicated-exports.md), [QP5](prepare-qumulo/qp5-separate-storage-and-management-addresses-set.md), [QP6](prepare-qumulo/qp6-prepare-kerberos-on-the-qumulo-side.md), [QP7](prepare-qumulo/qp7-open-the-replication-path-between-the.md)
- [Use volumes in applications](#use-volumes-in-applications): [VO9](volumes/vo9-find-the-qumulo-directory-behind-a.md)
- [Protect data with snapshots and restore it](#protect-data-with-snapshots-and-restore-it): [SN8](snapshots/sn8-restore-from-a-scheduled-snapshot.md)
- [Recover from a site failure](#recover-from-a-site-failure): [DR18](site-failure/dr18-recover-writes-a-resync-discarded-revert.md), [DR19](site-failure/dr19-re-protect-after-a-plain-disable.md)
- [Watch the driver in production](#watch-the-driver-in-production): [MO8](monitor/mo8-list-what-the-driver-created-on.md)
- [Upgrade, change and remove](#upgrade-change-and-remove): [MA4](maintain/ma4-rotate-an-api-token.md), [MA5](maintain/ma5-do-planned-maintenance-on-a-qumulo-cluster.md), [MA6](maintain/ma6-upgrade-qumulo-core-when-replication-is-on.md)

### Application team

Requests, shares, expands and deletes volumes; snapshots and restores their own data.

- [Offer storage to application teams](#offer-storage-to-application-teams): [SC11](storage-classes/sc11-move-workloads-to-a-new-class.md)
- [Use volumes in applications](#use-volumes-in-applications): [VO1](volumes/vo1-request-a-volume.md), [VO2](volumes/vo2-share-one-volume-between-many-pods.md), [VO3](volumes/vo3-use-volumes-in-a-statefulset.md), [VO4](volumes/vo4-mount-a-volume-read-only.md), [VO5](volumes/vo5-run-as-non-root-and-get.md), [VO6](volumes/vo6-make-a-volume-bigger.md), [VO7](volumes/vo7-copy-a-volume.md), [VO8](volumes/vo8-delete-a-volume-and-know-what.md), [VO9](volumes/vo9-find-the-qumulo-directory-behind-a.md)
- [Protect data with snapshots and restore it](#protect-data-with-snapshots-and-restore-it): [SN1](snapshots/sn1-tell-the-kinds-of-snapshot-apart.md), [SN2](snapshots/sn2-take-a-snapshot.md), [SN4](snapshots/sn4-delete-a-snapshot.md), [SN5](snapshots/sn5-restore-into-a-new-volume-and.md), [SN6](snapshots/sn6-check-the-restored-data.md), [SN7](snapshots/sn7-restore-after-the-source-volume-is.md), [SN8](snapshots/sn8-restore-from-a-scheduled-snapshot.md), [SN10](snapshots/sn10-pick-the-right-recovery-for-a.md)
- [Recover from a site failure](#recover-from-a-site-failure): [DR4](site-failure/dr4-protect-selected-volumes.md), [DR13](site-failure/dr13-check-the-applications-on-the-dr.md), [DR17](site-failure/dr17-use-snapshots-during-and-after-a.md)

### SRE / on-call operator

Watches metrics and alerts, reads logs, fixes problems, runs the failover runbook in an incident.

- [Decide whether and how to adopt the driver](#decide-whether-and-how-to-adopt-the-driver): [EV10](evaluate/ev10-plan-capacity-and-scale.md)
- [Recover from a site failure](#recover-from-a-site-failure): [DR1](site-failure/dr1-replication-recovery-points-failover.md), [DR6](site-failure/dr6-confirm-protection-is-working.md), [DR7](site-failure/dr7-rehearse-a-failover-dr-drill.md), [DR8](site-failure/dr8-fail-over-one-kubernetes-cluster-dns.md), [DR9](site-failure/dr9-fail-over-ip-addresses-switch.md), [DR10](site-failure/dr10-fail-over-with-dns-outside-route53.md), [DR11](site-failure/dr11-fail-over-two-kubernetes-clusters.md), [DR12](site-failure/dr12-know-what-a-forced-failover-loses.md), [DR13](site-failure/dr13-check-the-applications-on-the-dr.md), [DR14](site-failure/dr14-recover-from-a-half-done-failover.md), [DR15](site-failure/dr15-fail-back.md), [DR16](site-failure/dr16-confirm-everything-is-back-to-normal.md), [DR18](site-failure/dr18-recover-writes-a-resync-discarded-revert.md)
- [Watch the driver in production](#watch-the-driver-in-production): [MO1](monitor/mo1-know-what-works-with-no-configuration.md), [MO2](monitor/mo2-turn-on-the-driver-s-metrics.md), [MO3](monitor/mo3-install-the-dashboard.md), [MO4](monitor/mo4-set-up-alerts.md), [MO5](monitor/mo5-watch-replication-health-and-the-rpo.md), [MO6](monitor/mo6-watch-capacity.md), [MO7](monitor/mo7-read-the-logs-and-change-the.md), [MO8](monitor/mo8-list-what-the-driver-created-on.md), [MO9](monitor/mo9-monitor-on-openshift.md)
- [Fix a problem](#fix-a-problem): [FX1](fix/fx1-pod-stuck-in-containercreating.md), [FX2](fix/fx2-mount-timeout.md), [FX3](fix/fx3-pod-will-not-terminate.md), [FX4](fix/fx4-volume-mounted-read-write-when-it.md), [FX5](fix/fx5-permission-denied-inside-the-pod.md), [FX6](fix/fx6-file-locking-does-not-work-across.md), [FX7](fix/fx7-kerberos-mounts-fail.md), [FX8](fix/fx8-one-node-is-slow-while-others.md), [FX9](fix/fx9-image-pull-failures.md), [FX10](fix/fx10-basepath-does-not-exist.md), [FX11](fix/fx11-no-covering-export.md), [FX12](fix/fx12-dedicated-export-refused-under-nfsv4.md), [FX13](fix/fx13-unknown-storageclass-parameter.md), [FX14](fix/fx14-the-qumulo-cluster-did-not-answer.md), [FX15](fix/fx15-pvc-stuck-at-already-exists.md), [FX16](fix/fx16-deletevolume-refused.md), [FX17](fix/fx17-a-storageclass-change-seems-ignored.md), [FX18](fix/fx18-expansion-fails.md), [FX19](fix/fx19-a-storageclass-names-a-secret-that.md), [FX20](fix/fx20-proxy-and-ca-failures-on-openshift.md), [FX21](fix/fx21-replication-metrics-missing-or-frozen.md), [FX22](fix/fx22-replication-setup-errors-missing-token-key.md), [FX23](fix/fx23-qumulo-csi-repoint-finds-no-mirrored.md), [FX24](fix/fx24-snapshot-and-restore-errors-missing-crds.md), [FX25](fix/fx25-re-enabling-replication-is-refused.md), [FX26](fix/fx26-collect-logs-for-a-support-case.md)

### Security and compliance reviewer

Checks credentials, encryption, privileges, image provenance and what is logged.

- [Secure and audit the driver](#secure-and-audit-the-driver): [SE1](secure/se1-check-how-the-api-token-is.md), [SE2](secure/se2-turn-on-tls-to-the-qumulo.md), [SE3](secure/se3-know-what-is-not-encrypted-and.md), [SE4](secure/se4-review-the-rbac-the-driver-needs.md), [SE5](secure/se5-audit-what-the-chart-s-scc.md), [SE7](secure/se7-check-the-images-for-vulnerabilities.md), [SE8](secure/se8-verify-where-the-images-came-from.md), [SE9](secure/se9-know-what-the-driver-logs-and.md)

### Architect / evaluator

Checks support and limits, chooses layouts and the DR design, plans capacity.

- [Decide whether and how to adopt the driver](#decide-whether-and-how-to-adopt-the-driver): [EV1](evaluate/ev1-check-platform-support-kubernetes-openshift-distributions.md), [EV2](evaluate/ev2-check-features-and-limits.md), [EV3](evaluate/ev3-read-the-known-issues-and-the.md), [EV4](evaluate/ev4-understand-how-the-driver-works.md), [EV5](evaluate/ev5-tell-this-driver-apart-from-qumulo.md), [EV6](evaluate/ev6-choose-a-volume-layout-shared-subdirectory.md), [EV7](evaluate/ev7-choose-the-dr-topology-one-or.md), [EV8](evaluate/ev8-choose-addressing-before-provisioning-dns-name.md), [EV9](evaluate/ev9-choose-a-replication-mode-and-the.md), [EV10](evaluate/ev10-plan-capacity-and-scale.md)
- [Recover from a site failure](#recover-from-a-site-failure): [DR12](site-failure/dr12-know-what-a-forced-failover-loses.md)

## Shared pages

### Start here

- [Glossary](glossary.md)
- [Frequently asked questions](faq.md)
- [Known issues and boundaries](known-issues.md)

### Concepts

- [Failover versus failback](concepts/failover-versus-failback.md)
- [How the driver works](concepts/how-the-driver-works.md)
- [Mirrored-from and the mirrored PV](concepts/mirrored-from.md)
- [Recovery point](concepts/recovery-point.md)
- [Replication](concepts/replication.md)

### Decisions

- [Which failover applies to you](decisions/which-failover-applies.md)

### Reference

- [Chart values: classes the chart creates](reference/chart-values-classes.md)
- [Chart values: controller and sidecars](reference/chart-values-controller.md)
- [Chart values: metrics](reference/chart-values-metrics.md)
- [Chart values: node, RBAC and tests](reference/chart-values-node.md)
- [Chart values](reference/chart-values.md)
- [Metrics](reference/metrics.md)
- [qumulo-csi-repoint command](reference/qumulo-csi-repoint.md)
- [StorageClass parameters](reference/storageclass-parameters.md)
- [Supported features and limits](reference/supported-features-and-limits.md)
