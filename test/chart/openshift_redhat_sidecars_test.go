//go:build chart

// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package chart

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// values-openshift-4.22.yaml swaps the five upstream sidecars for Red Hat's
// builds. It is layered over a customer's own values, so it must change the
// images and nothing else: a key that also changed behaviour would make an
// OpenShift install differ from the install every other test covers.
const redHatSidecarValues = "values-openshift-4.22.yaml"

// Each chart sidecar and the Red Hat repository that builds it.
var redHatSidecarRepos = map[string]string{
	"provisioner":         "ose-csi-external-provisioner-rhel9",
	"resizer":             "ose-csi-external-resizer-rhel9",
	"snapshotter":         "ose-csi-external-snapshotter-rhel9",
	"nodeDriverRegistrar": "ose-csi-node-driver-registrar-rhel9",
	"livenessProbe":       "ose-csi-livenessprobe-rhel9",
}

var redHatSidecarImage = regexp.MustCompile(`^registry\.redhat\.io/openshift4/([a-z0-9-]+):v4\.22@sha256:[a-f0-9]{64}$`)

// The OpenShift install with every optional sidecar this file covers turned
// on, so each of the five is rendered.
var redHatSidecarSets = []string{
	"--set", "openshift.enabled=true",
	"--set", "sidecars.snapshotter.enabled=true",
	"--api-versions", sccAPI,
	"--api-versions", "snapshot.storage.k8s.io/v1/VolumeSnapshotClass",
}

func redHatSidecarFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(chartPath, redHatSidecarValues)
	_, err := os.Stat(path)
	require.NoError(t, err, "%s must ship inside the chart", redHatSidecarValues)
	return path
}

// The file holds sidecars.<name>.image for the five sidecars, and no other key.
func TestOpenShiftRedHatSidecarsArePinnedRedHatBuilds(t *testing.T) {
	raw, err := os.ReadFile(redHatSidecarFile(t))
	require.NoError(t, err)

	var values map[string]map[string]map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &values), "only sidecars.<name>.<key> is allowed")
	require.Equal(t, []string{"sidecars"}, keys(values), "top-level keys")

	sidecars := values["sidecars"]
	assert.ElementsMatch(t, keys(redHatSidecarRepos), keys(sidecars), "sidecars replaced")
	for name, settings := range sidecars {
		assert.Equal(t, []string{"image"}, keys(settings), "sidecars.%s: only the image may change", name)
		image, _ := settings["image"].(string)
		m := redHatSidecarImage.FindStringSubmatch(image)
		if assert.NotNil(t, m, "sidecars.%s.image %q: want registry.redhat.io/openshift4/<repo>:v4.22@sha256:<index digest>", name, image) {
			assert.Equal(t, redHatSidecarRepos[name], m[1], "sidecars.%s.image is another sidecar's build", name)
		}
	}
}

// Rendered with and without the file, the manifests differ only in image lines,
// one per sidecar container rendered.
func TestOpenShiftRedHatSidecarsChangeOnlyImages(t *testing.T) {
	file := redHatSidecarFile(t)
	base := strings.Split(renderOpenShift(t, redHatSidecarSets...), "\n")
	withFile := strings.Split(renderOpenShift(t, append(append([]string{}, redHatSidecarSets...), "-f", file)...), "\n")
	require.Equal(t, len(base), len(withFile), "the file added or removed lines, not only images")

	changed := 0
	for i := range base {
		if base[i] == withFile[i] {
			continue
		}
		changed++
		assert.Regexp(t, `^\s+image: registry\.redhat\.io/openshift4/`, withFile[i], "line %d changed and is not a sidecar image", i+1)
		assert.Regexp(t, `^\s+image: registry\.k8s\.io/sig-storage/`, base[i], "line %d: only an upstream sidecar may be replaced", i+1)
	}
	// provisioner, resizer, snapshotter and the liveness probe in the
	// controller; the registrar and the liveness probe in the node plugin.
	assert.Equal(t, 6, changed, "sidecar containers switched to Red Hat builds")
}

// Every sidecar container comes from Red Hat except the two Red Hat ships no
// build of, which keep values.yaml's images.
func TestOpenShiftRedHatSidecarsCoverEveryShippedSidecar(t *testing.T) {
	out := renderOpenShift(t, append(append([]string{}, redHatSidecarSets...),
		"--set", "sidecars.healthMonitor.enabled=true",
		"--set", "controller.inventory.enabled=true",
		"--set", "sidecars.csiAddons.enabled=true",
		"--api-versions", "replication.storage.openshift.io/v1alpha1/VolumeReplicationClass",
		"-f", redHatSidecarFile(t))...)

	notRedHat := map[string]bool{"csi-external-health-monitor-controller": true, "csi-addons": true}
	seen := map[string]bool{}
	for _, doc := range strings.Split(out, "\n---") {
		var obj struct {
			Kind string `yaml:"kind"`
			Spec struct {
				Template struct {
					Spec struct {
						Containers []struct {
							Name  string `yaml:"name"`
							Image string `yaml:"image"`
						} `yaml:"containers"`
					} `yaml:"spec"`
				} `yaml:"template"`
			} `yaml:"spec"`
		}
		require.NoError(t, yaml.Unmarshal([]byte(doc), &obj))
		if obj.Kind != "Deployment" && obj.Kind != "DaemonSet" {
			continue
		}
		for _, c := range obj.Spec.Template.Spec.Containers {
			if strings.Contains(c.Image, "qumulo-csi-driver-") {
				continue // the driver itself
			}
			seen[c.Name] = true
			if notRedHat[c.Name] {
				assert.NotContains(t, c.Image, "registry.redhat.io", "%s/%s: Red Hat ships no build of it", obj.Kind, c.Name)
				continue
			}
			assert.True(t, strings.HasPrefix(c.Image, "registry.redhat.io/openshift4/"), "%s/%s runs %s", obj.Kind, c.Name, c.Image)
		}
	}
	for name := range notRedHat {
		assert.True(t, seen[name], "%s was not rendered; the test no longer covers it", name)
	}
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
