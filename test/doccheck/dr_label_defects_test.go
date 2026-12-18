//go:build defects

// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package doccheck

import (
	"regexp"
	"strings"
	"testing"
)

// DR label: replication was called a "prototype" in the chart, the startup
// log and the flag help, "Preview" on the docs features page, "production-
// ready" in the FAQ and "GA" on the recover page -- four answers to one
// question. The chart, the binary and the help say "Supported, opt-in"; the
// task-based docs carry no maturity label for replication at all, and say it
// is opt-in. qumulo-csi-repoint carries no maturity label: it is part of a
// supported feature, but no release publishes it, so the pages that describe
// it say so and show how to run it from a checkout. These tests keep all of
// that from drifting apart again.

// dfxDRUserFacing are the files a user reads that describe replication.
var dfxDRUserFacing = []string{
	"charts/qumulo-csi-driver/values.yaml",
	"charts/qumulo-csi-driver/values.schema.json",
	"charts/qumulo-csi-driver/templates/NOTES.txt",
	"charts/qumulo-csi-driver/templates/controller.yaml",
	"charts/qumulo-csi-driver/templates/rbac.yaml",
	"charts/qumulo-csi-driver/templates/volumereplicationclass.yaml",
	"cmd/qumulo-csi-driver/main.go",
	"pkg/driver/replication_server.go",
	dfxDocFeatures,
	dfxDocDRTopology,
	dfxDocProtectVolumes,
	dfxDocRecoveryChoice,
	dfxDocFAQ,
	dfxDocSupportedFeatures,
	dfxDocRepoint,
}

// The task-based pages that took over from features/index.md,
// features/disaster-recovery.md, protect/replicate.md, protect/recover.md,
// reference/faq.md and reference/supported-features.md (removed).
const (
	dfxDocFeatures          = "docs/evaluate/ev2-check-features-and-limits.md"
	dfxDocDRTopology        = "docs/evaluate/ev7-choose-the-dr-topology-one-or.md"
	dfxDocProtectVolumes    = "docs/site-failure/dr4-protect-selected-volumes.md"
	dfxDocRecoveryChoice    = "docs/snapshots/sn10-pick-the-right-recovery-for-a.md"
	dfxDocFAQ               = "docs/faq.md"
	dfxDocSupportedFeatures = "docs/reference/supported-features-and-limits.md"
	dfxDocRepoint           = "docs/reference/qumulo-csi-repoint.md"
)

var dfxPrototypeWord = regexp.MustCompile(`(?i)\bprototype\b`)

func TestDefect_DRLabelNoPrototypeInUserFacingFiles(t *testing.T) {
	for _, rel := range dfxDRUserFacing {
		for i, line := range strings.Split(dfxRead(t, rel), "\n") {
			if dfxPrototypeWord.MatchString(line) {
				t.Errorf("%s:%d calls replication a prototype; the label is \"Supported, opt-in\": %q",
					rel, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// dfxDRConflictingLabel is any of the maturity labels replication used to be
// given besides "Supported, opt-in".
var dfxDRConflictingLabel = regexp.MustCompile(`(?i)\bpreview\b|\| GA \||production-ready`)

func TestDefect_DRLabelIsTheSameEverywhere(t *testing.T) {
	for _, rel := range dfxDRUserFacing {
		if !strings.HasPrefix(rel, "docs/") {
			continue
		}
		for i, line := range strings.Split(dfxRead(t, rel), "\n") {
			if dfxDRConflictingLabel.MatchString(line) {
				t.Errorf("%s:%d gives replication a maturity label other than \"Supported, opt-in\": %q",
					rel, i+1, strings.TrimSpace(line))
			}
		}
	}
	if !dfxMatch(`Replication is opt-in`, dfxRead(t, dfxDocProtectVolumes)) {
		t.Errorf("%s no longer says replication is opt-in", dfxDocProtectVolumes)
	}
}

// dfxRepointNotPublished is the availability statement every page that
// describes qumulo-csi-repoint must carry, matched across line breaks.
var dfxRepointNotPublished = regexp.MustCompile(`(?i)not\s+published\s+in\s+a\s+release`)

// dfxRepointShipsClaim catches wording that would tell a customer the tool
// ships: a release image, binary or package of qumulo-csi-repoint.
var dfxRepointShipsClaim = regexp.MustCompile(`(?i)qumulo-csi-repoint[^.\n]{0,80}\b(is|are) (published|released|shipped)\b|qumulo-csi-repoint:[0-9v]`)

// TestDefect_DRRepointAvailabilityIsStated: qumulo-csi-repoint used to be
// labelled Preview, which contradicted a supported feature, but the label was
// also carrying a fact customers need -- no workflow builds or publishes the
// tool. The label is gone; the fact must stay on every page that describes
// the tool, with the command to run it from source, and the tool's own help
// must say the same.
func TestDefect_DRRepointAvailabilityIsStated(t *testing.T) {
	for _, rel := range []string{dfxDocRepoint, dfxDocDRTopology} {
		page := dfxRead(t, rel)
		if !dfxRepointNotPublished.MatchString(page) {
			t.Errorf("%s does not say that no release publishes qumulo-csi-repoint", rel)
		}
		if !strings.Contains(page, "go run ./cmd/qumulo-csi-repoint") {
			t.Errorf("%s does not show how to run qumulo-csi-repoint from a checkout", rel)
		}
		if m := dfxRepointShipsClaim.FindString(page); m != "" {
			t.Errorf("%s implies qumulo-csi-repoint ships in a release: %q", rel, m)
		}
	}
	if !dfxMatch(`not published in a release, as a binary or an image`, dfxReadFlat(t, dfxDocRepoint)) {
		t.Errorf("%s does not say that the tool is published neither as a binary nor as an image", dfxDocRepoint)
	}
	if !dfxMatch(`not published in a release`, dfxRead(t, dfxDocFAQ)) {
		t.Errorf("%s does not say that qumulo-csi-repoint is not published in a release", dfxDocFAQ)
	}
	help := dfxRead(t, "cmd/qumulo-csi-repoint/main.go")
	if !strings.Contains(help, "not published in a release; run from a source checkout") {
		t.Errorf("qumulo-csi-repoint help does not say it is not published and runs from a source checkout")
	}
	for _, label := range []string{"(Preview)", "(PROTOTYPE)", "PREVIEW:"} {
		if strings.Contains(help, label) {
			t.Errorf("qumulo-csi-repoint help still carries the %s label", label)
		}
	}
}
