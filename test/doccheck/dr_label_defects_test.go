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
// question. It is now "Supported, opt-in" everywhere a user reads it, and
// qumulo-csi-repoint carries no maturity label: it is part of a supported
// feature, but no release publishes it, so every page that describes it says
// so and shows how to run it from a checkout. These tests keep all of that
// from drifting apart again.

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
	"docs/features/index.md",
	"docs/features/disaster-recovery.md",
	"docs/protect/replicate.md",
	"docs/protect/recover.md",
	"docs/reference/faq.md",
	"docs/reference/supported-features.md",
}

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

func TestDefect_DRLabelIsTheSameEverywhere(t *testing.T) {
	const label = "Supported, opt-in"

	index := dfxRead(t, "docs/features/index.md")
	var drLine string
	for _, line := range strings.Split(index, "\n") {
		if strings.Contains(line, "disaster-recovery.md") {
			drLine = line
		}
	}
	if drLine == "" {
		t.Fatalf("docs/features/index.md has no disaster-recovery entry")
	}
	if !strings.Contains(drLine, label) || strings.Contains(drLine, "Preview") {
		t.Errorf("docs/features/index.md DR entry should say %q and not Preview: %q", label, drLine)
	}

	recover := dfxRead(t, "docs/protect/recover.md")
	var replRow string
	for _, line := range strings.Split(recover, "\n") {
		if strings.HasPrefix(line, "| Qumulo replication") {
			replRow = line
		}
	}
	if replRow == "" {
		t.Fatalf("docs/protect/recover.md has no Qumulo replication row")
	}
	if !strings.Contains(replRow, label) || strings.Contains(replRow, "| GA |") {
		t.Errorf("docs/protect/recover.md replication maturity should be %q: %q", label, replRow)
	}

	faq := dfxFlat(dfxRead(t, "docs/reference/faq.md"))
	if strings.Contains(faq, "production-ready") {
		t.Errorf("docs/reference/faq.md still asks whether replication is production-ready; it should say %q", label)
	}
	if !strings.Contains(faq, "supported, opt-in") {
		t.Errorf("docs/reference/faq.md never says replication is supported, opt-in")
	}

	features := dfxFlat(dfxRead(t, "docs/reference/supported-features.md"))
	if !strings.Contains(features, label) {
		t.Errorf("docs/reference/supported-features.md section 5 never says %q", label)
	}
	if !strings.Contains(features, "Known limits") {
		t.Errorf("docs/reference/supported-features.md section 5 lost its Known limits list")
	}
}

// dfxRepointNotPublished is the availability statement every page that
// describes qumulo-csi-repoint must carry, matched across line breaks.
var dfxRepointNotPublished = regexp.MustCompile(`(?i)no\s+release\s+publishes\s+it\s+as\s+a\s+binary\s+or\s+an\s+image`)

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
	for _, rel := range []string{
		"docs/reference/supported-features.md",
		"docs/features/disaster-recovery.md",
		"docs/protect/replicate.md",
	} {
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
