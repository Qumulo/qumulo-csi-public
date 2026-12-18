//go:build defects

// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package doccheck

import (
	"strings"
	"testing"
)

// Snapshot kinds: a customer found the split between "Kubernetes" and
// "Qumulo" snapshots confusing. Every snapshot is a Qumulo snapshot; the docs
// name the kinds -- Kubernetes, scheduled, imported, and the replication
// snapshots that are for no restore -- with one table on the "Tell the kinds
// of snapshot apart" page, and a page of its own says how a scheduled
// snapshot is restored (copy from .snapshot, or the storage administrator
// once the volume is gone). Before, one page pointed "to restore from one" at a
// section that said nothing about restoring, and the recovery runbook said to
// restore "from the Qumulo policy snapshot on the array" with no steps.

const (
	dfxSnapKinds            = "docs/snapshots/sn1-tell-the-kinds-of-snapshot-apart.md"
	dfxSnapScheduledRestore = "docs/snapshots/sn8-restore-from-a-scheduled-snapshot.md"
	dfxSnapScheduleClass    = "docs/storage-classes/sc5-take-scheduled-snapshots-of-every-volume.md"
	dfxSnapRecoveryChoice   = "docs/snapshots/sn10-pick-the-right-recovery-for-a.md"
)

// snapshotKindsCustomerDocs are the customer-facing pages that talk about
// snapshots.
var snapshotKindsCustomerDocs = []string{
	dfxSnapKinds,
	"docs/snapshots/sn2-take-a-snapshot.md",
	"docs/snapshots/sn5-restore-into-a-new-volume-and.md",
	dfxSnapScheduledRestore,
	dfxSnapRecoveryChoice,
	dfxSnapScheduleClass,
	"docs/faq.md",
	"docs/reference/supported-features-and-limits.md",
	"deploy/use-cases/04-snapshot-restore/04-snapshot-restore.md",
	dfxChartREADME,
}

// TestDefect_SnapshotKinds_TableNamesAllFour: the comparison table has a
// column for each kind a restore can use, the rows a reader needs to tell
// them apart, and the page names the fourth kind, the replication snapshots.
func TestDefect_SnapshotKinds_TableNamesAllFour(t *testing.T) {
	header := dfxRow(t, dfxSnapKinds, "| Kubernetes snapshot |")
	for _, kind := range []string{"Kubernetes snapshot", "Scheduled snapshot", "Imported snapshot"} {
		if !strings.Contains(header, kind) {
			t.Errorf("%s kinds table has no %q column: %q", dfxSnapKinds, kind, dfxClip(header))
		}
	}
	if !dfxMatch(`fourth kind.{0,120}revert-snapshot`, dfxReadFlat(t, dfxSnapKinds)) {
		t.Errorf("%s does not name the replication snapshots as a fourth kind", dfxSnapKinds)
	}
	for _, row := range []string{"| Taken by |", "| Name on the array |", "| Listed by the driver, so Kubernetes can see it |", "| Restored by a claim's `dataSource` |", "| Deleted by the driver |"} {
		if dfxRow(t, dfxSnapKinds, row) == "" {
			t.Errorf("%s kinds table has no %s row", dfxSnapKinds, row)
		}
	}
	if name := dfxRow(t, dfxSnapKinds, "| Name on the array |"); !strings.Contains(name, "_csi-<pv-name>_<pv-name>") {
		t.Errorf("%s does not give a scheduled snapshot's array name, <id>_csi-<pv-name>_<pv-name>: %q", dfxSnapKinds, dfxClip(name))
	}
}

// TestDefect_SnapshotKinds_ScheduledRestoreIsDocumented: a page says how to
// get data back from a scheduled snapshot in both cases, and the pages that
// used to point nowhere point at it.
func TestDefect_SnapshotKinds_ScheduledRestoreIsDocumented(t *testing.T) {
	page := dfxReadFlat(t, dfxSnapScheduledRestore)
	for _, want := range []string{`\.snapshot`, `claim still exists`, `volume is deleted`, `one chunk for each call`, `keep=`} {
		if !dfxMatch(want, page) {
			t.Errorf("%s does not mention %s", dfxSnapScheduledRestore, want)
		}
	}
	const link = "sn8-restore-from-a-scheduled-snapshot.md"
	for _, rel := range []string{dfxSnapKinds, dfxSnapScheduleClass, dfxSnapRecoveryChoice, dfxChartREADME} {
		if !strings.Contains(dfxRead(t, rel), link) {
			t.Errorf("%s does not link to %s", rel, link)
		}
	}
}

// TestDefect_SnapshotKinds_NoOldWording: the phrases that made the kinds hard
// to tell apart stay out of the customer docs. The config keys
// allowForeignSnapshotDelete/Restore keep their names, so only the prose
// forms are refused. The task-based pages use "foreign" as a defined word
// (a snapshot whose name is not the driver's form), so the kinds page must
// define it rather than the word being refused.
func TestDefect_SnapshotKinds_NoOldWording(t *testing.T) {
	banned := []string{
		`foreign-named`,
		`Qumulo policy snapshot on the array`,
		`policy-created snapshot`,
		`Scheduled Qumulo snapshot policies`,
		`A Qumulo snapshot is fast`,
	}
	for _, rel := range snapshotKindsCustomerDocs {
		text := dfxReadFlat(t, rel)
		for _, phrase := range banned {
			if dfxMatch(phrase, text) {
				t.Errorf("%s still says %q; name the snapshot kind instead (%s)", rel, phrase, dfxSnapKinds)
			}
		}
	}
	if !dfxMatch(`does not have that form is foreign to the driver`, dfxReadFlat(t, dfxSnapKinds)) {
		t.Errorf("%s no longer defines a foreign snapshot", dfxSnapKinds)
	}
	// The broken pointer: "To restore from one ... see" a section that said
	// nothing about restoring.
	if dfxMatch(`To restore from one, or to take`, dfxReadFlat(t, dfxSnapScheduleClass)) {
		t.Errorf("%s still has the old restore pointer", dfxSnapScheduleClass)
	}
}

// TestDefect_SnapshotKinds_ExampleClassCarriesItsSecret: the example
// VolumeSnapshotClass names the snapshotter Secret. The driver keeps no
// fallback token, so a class without it has every snapshot refused.
func TestDefect_SnapshotKinds_ExampleClassCarriesItsSecret(t *testing.T) {
	ex := dfxRead(t, "deploy/example/08-snapshot.md")
	for _, key := range []string{
		"csi.storage.k8s.io/snapshotter-secret-name:",
		"csi.storage.k8s.io/snapshotter-secret-namespace:",
		"csi.storage.k8s.io/snapshotter-list-secret-name:",
		"csi.storage.k8s.io/snapshotter-list-secret-namespace:",
	} {
		if !strings.Contains(ex, key) {
			t.Errorf("deploy/example/08-snapshot.md VolumeSnapshotClass has no %s", key)
		}
	}
}
