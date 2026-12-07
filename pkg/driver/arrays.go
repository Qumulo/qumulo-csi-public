// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package driver

import (
	"slices"

	"qumulo-csi-driver/pkg/qumulo"
)

// ConfiguredArrays returns the arrays this driver's StorageClasses provision
// against, as the cluster label every per-array metric carries: the host and
// port of the endpoint the driver dials (apiUrl when set, otherwise the
// server on the default API port). Sorted, each array once.
//
// It reads parameters only. It resolves no Secret and contacts no array, so
// unlike volume inventory it needs no opt-in (Rule 0 in ARCHITECTURE.md):
// it is what fills the dashboard's array selector from the moment the
// controller starts, on a cluster that has not provisioned anything yet.
//
// A class CreateVolume would refuse is left out: it names no array the
// driver uses, and reading it any other way could list an address no volume
// will ever reach.
func ConfiguredArrays(classes []StorageClassInfo) []string {
	seen := make(map[string]bool, len(classes))
	arrays := make([]string, 0, len(classes))
	for _, class := range classes {
		parsed, err := parseVolumeParams(class.Parameters)
		if err != nil {
			continue
		}
		label := qumulo.ClusterLabel(dialledEndpoint(parsed.Server, parsed.APIURL))
		if label == "" || seen[label] {
			continue
		}
		seen[label] = true
		arrays = append(arrays, label)
	}
	slices.Sort(arrays)
	return arrays
}
