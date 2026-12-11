//go:build chart

// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package chart

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type configMap struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		Name        string            `yaml:"name"`
		Namespace   string            `yaml:"namespace"`
		Labels      map[string]string `yaml:"labels"`
		Annotations map[string]string `yaml:"annotations"`
	} `yaml:"metadata"`
	Data map[string]string `yaml:"data"`
}

func renderDashboards(t *testing.T, sets ...string) []configMap {
	t.Helper()
	args := []string{"template", "qumulo-csi", chartPath, "--namespace", "qumulo-csi"}
	for _, s := range sets {
		// "string:" sends the value as a string (a label "true" stays a string).
		if v, ok := strings.CutPrefix(s, "string:"); ok {
			args = append(args, "--set-string", v)
		} else {
			args = append(args, "--set", s)
		}
	}
	out, err := exec.Command("helm", args...).CombinedOutput()
	require.NoError(t, err, "helm template failed: %s", out)
	var found []configMap
	for _, doc := range strings.Split(string(out), "\n---\n") {
		var cm configMap
		if yaml.Unmarshal([]byte(doc), &cm) == nil && cm.Kind == "ConfigMap" && strings.HasSuffix(cm.Metadata.Name, "-dashboard") {
			found = append(found, cm)
		}
	}
	return found
}

// The dashboard ships in the chart, off by default, and only alongside the
// metrics it charts: a dashboard with metrics off would be all empty panels.
func TestDashboardRendersOnlyWhenAskedForWithMetrics(t *testing.T) {
	assert.Empty(t, renderDashboards(t), "the dashboard must be off by default")
	assert.Empty(t, renderDashboards(t, "metrics.dashboard.enabled=true"), "no dashboard without metrics.enabled")
	assert.Empty(t, renderDashboards(t, "metrics.enabled=true"), "metrics alone must not add the dashboard")
}

// What an importer receives: the chart's JSON byte for byte but for its uid
// and title, which name the install, under the label the
// kube-prometheus-stack Grafana sidecar watches by default, in the release
// namespace unless told otherwise.
func TestDashboardConfigMapCarriesTheShippedJSON(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(chartPath, "dashboards", "qumulo-csi.json"))
	require.NoError(t, err)
	want := strings.TrimRight(string(raw), "\n")
	want = strings.Replace(want, `  "uid": "qumulo-csi-driver",`, `  "uid": "qcsi-qumulo-csi-qumulo-csi",`, 1)
	want = strings.Replace(want, `  "title": "Qumulo CSI driver",`, `  "title": "Qumulo CSI driver (qumulo-csi/qumulo-csi)",`, 1)

	cms := renderDashboards(t, "metrics.enabled=true", "metrics.dashboard.enabled=true")
	require.Len(t, cms, 1)
	cm := cms[0]
	assert.Equal(t, "qumulo-csi", cm.Metadata.Namespace)
	assert.Equal(t, "1", cm.Metadata.Labels["grafana_dashboard"])
	assert.Equal(t, want, cm.Data["qumulo-csi.json"], "the ConfigMap must carry dashboards/qumulo-csi.json with only uid and title changed")
}

// dashboardIdentity renders the dashboard as release in namespace and returns
// its uid and title.
func dashboardIdentity(t *testing.T, release, namespace string, sets ...string) (uid, title string) {
	t.Helper()
	args := []string{"template", release, chartPath, "--namespace", namespace,
		"--set", "metrics.enabled=true", "--set", "metrics.dashboard.enabled=true", "--show-only", "templates/dashboard.yaml"}
	for _, s := range sets {
		args = append(args, "--set", s)
	}
	out, err := exec.Command("helm", args...).CombinedOutput()
	require.NoError(t, err, "helm template failed: %s", out)
	var cm configMap
	require.NoError(t, yaml.Unmarshal(out, &cm))
	var d struct {
		UID   string `json:"uid"`
		Title string `json:"title"`
	}
	require.NoError(t, json.Unmarshal([]byte(cm.Data["qumulo-csi.json"]), &d))
	return d.UID, d.Title
}

// A fixed uid made every install the same dashboard to Grafana, so a second
// release, or a second cluster importing into one Grafana, overwrote the
// first. Each install now has its own uid and title, within Grafana's 40
// characters, and both can be set.
func TestDashboardIdentityIsPerInstall(t *testing.T) {
	a, titleA := dashboardIdentity(t, "qumulo-csi", "qumulo-csi")
	b, titleB := dashboardIdentity(t, "qumulo-csi", "storage")
	assert.NotEqual(t, a, b, "two installs must not share a dashboard uid")
	assert.NotEqual(t, titleA, titleB, "two installs must not share a dashboard title")
	assert.Equal(t, "Qumulo CSI driver (storage/qumulo-csi)", titleB)

	long1, _ := dashboardIdentity(t, "release-name-that-is-rather-long-one", "storage-team-production-namespace")
	long2, _ := dashboardIdentity(t, "release-name-that-is-rather-long-two", "storage-team-production-namespace")
	assert.LessOrEqual(t, len(long1), 40, "Grafana refuses a uid longer than 40 characters")
	assert.NotEqual(t, long1, long2, "a long name is hashed, not cut, so two installs stay apart")
	assert.Regexp(t, `^[A-Za-z0-9_-]+$`, long1)

	uid, title := dashboardIdentity(t, "qumulo-csi", "qumulo-csi", "metrics.dashboard.uid=prod-east", "metrics.dashboard.title=Storage east")
	assert.Equal(t, "prod-east", uid)
	assert.Equal(t, "Storage east", title)

	out, err := exec.Command("helm", "template", "qumulo-csi", chartPath, "--namespace", "qumulo-csi",
		"--set", "metrics.enabled=true", "--set", "metrics.dashboard.enabled=true", "--set", "metrics.dashboard.uid=not a uid").CombinedOutput()
	assert.Error(t, err, "a uid Grafana would refuse must stop the render: %s", out)
}

// Unfiltered, a panel added up every install a Prometheus scrapes -- every
// release in a cluster, every cluster in a shared Prometheus -- so a failure
// could not be traced to its install. Every series a panel reads is filtered
// by the install variable, which picks the install by its namespace.
func TestDashboardQueriesAreScopedToTheInstall(t *testing.T) {
	series := regexp.MustCompile(`\b(csi_[a-z0-9_]+|process_[a-z_]+|go_[a-z_]+)\b(\{[^}]*\})?`)
	for _, p := range shippedPanels(t) {
		for _, tg := range p.Targets {
			for _, m := range series.FindAllStringSubmatch(tg.Expr, -1) {
				assert.Contains(t, m[2], `namespace=~"$install"`,
					"panel %d %q reads %s without the install filter: %s", p.ID, p.Title, m[1], tg.Expr)
			}
		}
	}
}

// The OpenShift console ties a dashboard variable named "namespace" to its
// own Project picker and, with "All Projects", fills it with nothing, so
// every panel filtered by it showed "No datapoints found" (OCP 4.22,
// 2026-12-11). The install filter must go by another name.
func TestDashboardHasNoVariableTheConsoleOverrides(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(chartPath, "dashboards", "qumulo-csi.json"))
	require.NoError(t, err)
	var d struct {
		Templating struct {
			List []struct {
				Name string `json:"name"`
			} `json:"list"`
		} `json:"templating"`
	}
	require.NoError(t, json.Unmarshal(raw, &d))
	names := map[string]bool{}
	for _, v := range d.Templating.List {
		names[v.Name] = true
	}
	assert.False(t, names["namespace"], "the OpenShift console overrides a variable named namespace")
	assert.True(t, names["install"], "the install filter is missing")
}

// `helm upgrade --reuse-values` from a chart older than the dashboard (0.1.0)
// renders these templates with the OLD chart's defaults, so metrics.dashboard
// is missing altogether. The template must read that as "no dashboard", not
// stop the upgrade with "nil pointer evaluating interface {}.enabled"
// (seen upgrading from 0.1.0 on OpenShift). Simulated here by a copy of
// the chart whose values.yaml has no metrics.dashboard block.
func TestDashboardMissingFromReusedOldValues(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "chart")
	require.NoError(t, os.CopyFS(dir, os.DirFS(chartPath)))
	valuesPath := filepath.Join(dir, "values.yaml")
	raw, err := os.ReadFile(valuesPath)
	require.NoError(t, err)
	var values map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &values))
	metrics, ok := values["metrics"].(map[string]any)
	require.True(t, ok, "values.yaml has no metrics block")
	delete(metrics, "dashboard")
	trimmed, err := yaml.Marshal(values)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(valuesPath, trimmed, 0o644))

	for _, metricsOn := range []string{"true", "false"} {
		out, err := exec.Command("helm", "template", "qumulo-csi", dir, "--namespace", "qumulo-csi",
			"--set", "metrics.enabled="+metricsOn).CombinedOutput()
		require.NoError(t, err, "metrics.enabled=%s: helm template failed: %s", metricsOn, out)
		assert.NotContains(t, string(out), "-dashboard\n", "metrics.enabled=%s: no dashboard without its settings", metricsOn)
		assert.Contains(t, string(out), "kind: Deployment", "metrics.enabled=%s: the rest of the chart must still render", metricsOn)
	}
}

// The OpenShift console imports ConfigMaps from openshift-config-managed that
// carry its own label; both are settable without editing the template.
func TestDashboardFollowsTheOpenShiftConsoleSettings(t *testing.T) {
	cms := renderDashboards(t, "metrics.enabled=true", "metrics.dashboard.enabled=true",
		"metrics.dashboard.namespace=openshift-config-managed",
		`string:metrics.dashboard.labels.console\.openshift\.io/dashboard=true`,
		`metrics.dashboard.annotations.grafana_folder=Storage`)
	require.Len(t, cms, 1)
	cm := cms[0]
	assert.Equal(t, "openshift-config-managed", cm.Metadata.Namespace)
	assert.Equal(t, "true", cm.Metadata.Labels["console.openshift.io/dashboard"])
	assert.Equal(t, "Storage", cm.Metadata.Annotations["grafana_folder"])
}

// The OpenShift console draws a dashboard ConfigMap with its own legacy
// renderer (monitoring-plugin, LegacyDashboardsPage), which knows only these
// panel types and returns nothing for any other: a Grafana "timeseries" or
// "stat" panel is skipped without an error, so the page looks half empty and
// nothing anywhere says why. Grafana migrates "graph" to "timeseries" and
// "singlestat" to "stat" on load, so these types serve both importers.
var consolePanelTypes = map[string]bool{
	"row": true, "graph": true, "singlestat": true, "gauge": true, "table": true, "grafana-piechart-panel": true,
}

// The console formats a value with these units only (anything else is shown
// as a plain number, which is harmless for reqps but wrong for sizes and
// times named some other way).
var consoleUnits = map[string]bool{
	"short": true, "none": true, "percentunit": true, "bytes": true, "Bytes": true,
	"bps": true, "Bps": true, "pps": true, "ms": true, "s": true, "reqps": true,
}

type dashPanel struct {
	ID      int    `json:"id"`
	Type    string `json:"type"`
	Title   string `json:"title"`
	Format  string `json:"format"`
	Targets []struct {
		Expr string `json:"expr"`
	} `json:"targets"`
	Yaxes []struct {
		Format string `json:"format"`
	} `json:"yaxes"`
	Styles []struct {
		Alias   string `json:"alias"`
		Pattern string `json:"pattern"`
		Type    string `json:"type"`
	} `json:"styles"`
	Panels []dashPanel `json:"panels"`
}

func shippedPanels(t *testing.T) []dashPanel {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(chartPath, "dashboards", "qumulo-csi.json"))
	require.NoError(t, err)
	var d struct {
		Panels []dashPanel `json:"panels"`
	}
	require.NoError(t, json.Unmarshal(raw, &d))
	var all []dashPanel
	for _, p := range d.Panels {
		all = append(all, p)
		all = append(all, p.Panels...) // a collapsed row nests its panels
	}
	require.NotEmpty(t, all)
	return all
}

func TestDashboardPanelsAreTypesTheOpenShiftConsoleDraws(t *testing.T) {
	for _, p := range shippedPanels(t) {
		assert.True(t, consolePanelTypes[p.Type],
			"panel %d %q is type %q, which the OpenShift console skips without an error; use graph, singlestat or table", p.ID, p.Title, p.Type)
		if p.Type == "row" {
			continue
		}
		assert.NotEmpty(t, p.Targets, "panel %d %q has no query: the console skips it", p.ID, p.Title)
		for _, tg := range p.Targets {
			assert.NotEmpty(t, strings.TrimSpace(tg.Expr), "panel %d %q has an empty query", p.ID, p.Title)
		}
		if p.Type == "graph" {
			require.NotEmpty(t, p.Yaxes, "graph %d %q has no yaxes: the console reads its unit from yaxes[0].format", p.ID, p.Title)
			assert.True(t, consoleUnits[p.Yaxes[0].Format], "graph %d %q unit %q is not one the console formats", p.ID, p.Title, p.Yaxes[0].Format)
		}
		if p.Type == "table" {
			// The console draws a table only from the old Grafana "styles"
			// list (monitoring-plugin table.tsx): without it the panel shows
			// "panel.styles attribute not found". It shows a column only when
			// its style has an alias and a pattern not starting with "/".
			require.NotEmpty(t, p.Styles, "table %d %q has no styles: the console shows an error instead of the table", p.ID, p.Title)
			visible := 0
			for _, s := range p.Styles {
				assert.NotEmpty(t, s.Pattern, "table %d %q has a style with no pattern", p.ID, p.Title)
				if s.Type != "hidden" && s.Alias != "" && !strings.HasPrefix(s.Pattern, "/") {
					visible++
				}
			}
			assert.NotZero(t, visible, "table %d %q has no column the console would show", p.ID, p.Title)
		}
		if p.Type == "singlestat" {
			// The console shows only the first series of a singlestat query.
			assert.Len(t, p.Targets, 1, "singlestat %d %q: the console reads one query", p.ID, p.Title)
			assert.Regexp(t, `^\s*(min|max|sum|avg|count)\s*\(`, p.Targets[0].Expr,
				"singlestat %d %q must aggregate to one series: the console shows only the first", p.ID, p.Title)
		}
	}
}

// The console copies a query variable's "query" as it is and runs string
// operations on it (monitoring-plugin useLegacyDashboards.ts and
// evaluateVariableTemplate in variable-utils.ts). Grafana's newer object form,
// {"query": "...", "refId": "A"}, makes that throw a TypeError, and the
// console shows a blank page with no panels. Grafana reads the plain string
// form too, so the string form serves both importers.
func TestDashboardVariableQueriesAreStrings(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(chartPath, "dashboards", "qumulo-csi.json"))
	require.NoError(t, err)
	var d struct {
		Templating struct {
			List []struct {
				Name       string          `json:"name"`
				Type       string          `json:"type"`
				Query      json.RawMessage `json:"query"`
				Definition string          `json:"definition"`
			} `json:"list"`
		} `json:"templating"`
	}
	require.NoError(t, json.Unmarshal(raw, &d))
	require.NotEmpty(t, d.Templating.List)
	for _, v := range d.Templating.List {
		var q string
		require.NoError(t, json.Unmarshal(v.Query, &q),
			"variable %q: query must be a JSON string, not %s; the OpenShift console fails on any other form", v.Name, v.Query)
		assert.NotEmpty(t, strings.TrimSpace(q), "variable %q has an empty query", v.Name)
		if v.Type == "query" && v.Definition != "" {
			assert.Equal(t, v.Definition, q, "variable %q: definition and query differ", v.Name)
		}
	}
}

// docs/reference/metrics.md links a copy of the dashboard for people who
// import it by hand. A fix made to the chart's file alone leaves them the
// broken one.
func TestDashboardDocsCopyIsTheChartsDashboard(t *testing.T) {
	chart, err := os.ReadFile(filepath.Join(chartPath, "dashboards", "qumulo-csi.json"))
	require.NoError(t, err)
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "assets", "qumulo-csi-dashboard.json"))
	require.NoError(t, err)
	assert.Equal(t, string(chart), string(docs),
		"docs/assets/qumulo-csi-dashboard.json differs from the chart's dashboards/qumulo-csi.json: copy it over")
}

// The array selector must list an array before the driver has called it --
// a fresh install, or an idle cluster whose request series have been retired
// -- so it reads csi_qumulo_array_info, which the controller exports from its
// StorageClasses at startup. It reads the request series as well, for an
// array no StorageClass names, such as a replication target.
//
// The console turns label_values(X, label) into count(X) by (label) with a
// greedy regex split at the last ", ", so the selector must hold no ", ".
func TestDashboardArraySelectorListsConfiguredArrays(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(chartPath, "dashboards", "qumulo-csi.json"))
	require.NoError(t, err)
	var d struct {
		Templating struct {
			List []struct {
				Name  string `json:"name"`
				Query string `json:"query"`
			} `json:"list"`
		} `json:"templating"`
	}
	require.NoError(t, json.Unmarshal(raw, &d))
	var query string
	for _, v := range d.Templating.List {
		if v.Name == "array" {
			query = v.Query
		}
	}
	require.NotEmpty(t, query, "the dashboard has no array variable")
	for _, series := range []string{"csi_qumulo_array_info", "csi_qumulo_api_requests_total"} {
		assert.Contains(t, query, series, "the array selector does not read %s", series)
	}
	m := regexp.MustCompile(`^label_values\((.*), (.*)\)$`).FindStringSubmatch(query)
	require.NotNil(t, m, "the console reads only label_values(<selector>, <label>)")
	assert.Equal(t, "cluster", m[2])
	assert.NotContains(t, m[1], ", ", "the console would split the selector at this comma")
}

// process_* and go_* are exported by every Go program the cluster monitoring
// scrapes; unfiltered, a panel charts all of them, not the driver.
func TestDashboardProcessPanelsAreFilteredToTheDriver(t *testing.T) {
	generic := regexp.MustCompile(`\b(process|go)_[a-z_]+`)
	for _, p := range shippedPanels(t) {
		for _, tg := range p.Targets {
			if generic.MatchString(tg.Expr) {
				assert.Contains(t, tg.Expr, "csi_qumulo_build_info",
					"panel %d %q queries a process-wide series without restricting it to the driver's containers", p.ID, p.Title)
			}
		}
	}
}
