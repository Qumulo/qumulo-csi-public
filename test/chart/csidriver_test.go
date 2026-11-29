//go:build chart

// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package chart

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// The CSIDriver states seLinuxMount: false itself rather than leaving it to the
// API server's default. A compliance review asks for the explicit setting, and
// false is the only safe value for a shared NFS volume: with true the kubelet
// mounts it with one pod's SELinux context, so pods with different contexts
// could not share it. Checked on the plain and the OpenShift render.
func TestCSIDriverStatesSELinuxMountFalse(t *testing.T) {
	for name, sets := range map[string][]string{
		"default":   nil,
		"openshift": {"openshift.enabled=true"},
	} {
		t.Run(name, func(t *testing.T) {
			args := []string{"template", "qumulo-csi", chartPath, "--namespace", "qumulo-csi"}
			for _, s := range sets {
				args = append(args, "--set", s)
			}
			out, err := exec.Command("helm", args...).CombinedOutput()
			require.NoError(t, err, "helm template failed: %s", out)
			found := 0
			for _, doc := range strings.Split(string(out), "\n---\n") {
				var obj struct {
					Kind string         `yaml:"kind"`
					Spec map[string]any `yaml:"spec"`
				}
				if yaml.Unmarshal([]byte(doc), &obj) != nil || obj.Kind != "CSIDriver" {
					continue
				}
				found++
				v, ok := obj.Spec["seLinuxMount"]
				require.True(t, ok, "CSIDriver spec has no seLinuxMount; it must be stated, not left to the default")
				require.Equal(t, false, v, "CSIDriver seLinuxMount must be false for shared NFS volumes")
			}
			require.Equal(t, 1, found, "expected exactly one CSIDriver in the render")
		})
	}
}
