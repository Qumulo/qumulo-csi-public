// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package driver

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"qumulo-csi-driver/pkg/qumulo"
)

func arrayClass(name string, params map[string]string) StorageClassInfo {
	full := map[string]string{
		"storeRealPath":   "/csi-volumes",
		"storeExportPath": "/csi-volumes",
	}
	for k, v := range params {
		full[k] = v
	}
	return StorageClassInfo{Name: name, Parameters: full}
}

func TestConfiguredArrays(t *testing.T) {
	cases := []struct {
		name    string
		classes []StorageClassInfo
		want    []string
	}{
		{
			name:    "no classes",
			classes: nil,
			want:    []string{},
		},
		{
			name:    "server only dials the default API port",
			classes: []StorageClassInfo{arrayClass("a", map[string]string{"server": "array-a.example.com"})},
			want:    []string{"array-a.example.com:8000"},
		},
		{
			name: "apiUrl replaces the server's endpoint",
			classes: []StorageClassInfo{arrayClass("a", map[string]string{
				"server": "array-a.example.com", "apiUrl": "https://qumulo.example.com:8443/",
			})},
			want: []string{"qumulo.example.com:8443"},
		},
		{
			name: "parameter names match in any case, as CreateVolume reads them",
			classes: []StorageClassInfo{arrayClass("a", map[string]string{
				"Server": "array-a.example.com", "APIURL": "https://q.example.com:9000",
			})},
			want: []string{"q.example.com:9000"},
		},
		{
			name: "two classes on one array list it once, sorted",
			classes: []StorageClassInfo{
				arrayClass("nfs41", map[string]string{"server": "array-b.example.com"}),
				arrayClass("nfs3", map[string]string{"server": "array-a.example.com", "protocol": "nfs3"}),
				arrayClass("nfs41-b", map[string]string{"server": "array-a.example.com"}),
			},
			want: []string{"array-a.example.com:8000", "array-b.example.com:8000"},
		},
		{
			name: "a class CreateVolume would refuse names no array",
			classes: []StorageClassInfo{
				arrayClass("no-server", map[string]string{}),
				arrayClass("http-api", map[string]string{"server": "array-c.example.com", "apiUrl": "http://array-c.example.com:8000"}),
				arrayClass("typo", map[string]string{"server": "array-d.example.com", "storeRealPth": "/x"}),
				{Name: "no-paths", Parameters: map[string]string{"server": "array-e.example.com"}},
				arrayClass("good", map[string]string{"server": "array-a.example.com"}),
			},
			want: []string{"array-a.example.com:8000"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ConfiguredArrays(tc.classes))
		})
	}
}

// The selector filters every per-array panel by this label, so it must be
// the label the request metrics carry for the same class: the host of the
// endpoint clientFor dials.
func TestConfiguredArraysMatchTheRequestMetricsLabel(t *testing.T) {
	for _, params := range []map[string]string{
		{"server": "array-a.example.com"},
		{"server": "qumulo.example.com", "apiUrl": "https://api.example.com:8443"},
	} {
		class := arrayClass("c", params)
		parsed, err := parseVolumeParams(class.Parameters)
		if !assert.NoError(t, err, "%v", params) {
			continue
		}
		want := qumulo.ClusterLabel(dialledEndpoint(parsed.Server, parsed.APIURL))
		assert.Equal(t, []string{want}, ConfiguredArrays([]StorageClassInfo{class}), "%v", params)
	}
}
