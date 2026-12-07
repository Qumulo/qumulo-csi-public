// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package metrics

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// ArrayInventoryEvery is how often the controller re-reads its StorageClasses
// for csi_qumulo_array_info. A StorageClass added or deleted shows in the
// dashboard's array selector within this long.
const ArrayInventoryEvery = 5 * time.Minute

// arrayInventoryTimeout bounds one StorageClass listing, so a slow API
// server delays the next refresh rather than stacking calls up.
const arrayInventoryTimeout = time.Minute

// configuredArrays is csi_qumulo_array_info and the set it currently exports.
//
// Every other series with a cluster label is "last observed": it exists only
// once the driver has called that array, and is retired after an hour with no
// call. So on a freshly installed or idle cluster there was nothing for the
// dashboard's array selector to list. This series comes from the
// StorageClasses instead, so it exists from the moment the controller starts
// and lasts as long as a class names the array. It says the array is
// configured, never that it answers: reachability is api_reachable.
type configuredArrays struct {
	info *prometheus.GaugeVec

	mu      sync.Mutex
	current map[string]bool
}

func newConfiguredArrays() *configuredArrays {
	return &configuredArrays{
		info: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "array_info",
			Help: "Always 1, one series per Qumulo array a StorageClass of this " +
				"driver provisions against; cluster is the host and port the " +
				"driver dials, as on every other per-array series. Read from the " +
				"StorageClasses at startup and every 5 minutes, with no call to " +
				"the array and no credential, so it exists before any volume is " +
				"created. Says the array is configured, not that it is reachable: " +
				"see api_reachable. Exported by the controller only.",
		}, []string{"cluster"}),
		current: map[string]bool{},
	}
}

// SetConfiguredArrays makes csi_qumulo_array_info export exactly these
// arrays. Arrays no longer listed are removed and new ones added; arrays in
// both are left alone, so a scrape never sees the set half-replaced.
func (r *Registry) SetConfiguredArrays(clusters []string) {
	a := r.arrays
	a.mu.Lock()
	defer a.mu.Unlock()

	next := make(map[string]bool, len(clusters))
	for _, c := range clusters {
		if c == "" {
			continue
		}
		next[c] = true
		if !a.current[c] {
			a.info.WithLabelValues(c).Set(1)
		}
	}
	for c := range a.current {
		if !next[c] {
			a.info.DeleteLabelValues(c)
		}
	}
	a.current = next
}

// RunArrayInventory sets csi_qumulo_array_info from list at once, and
// then every ArrayInventoryEvery until ctx is done. main starts it in the
// controller with a list that reads this driver's StorageClasses: a paged
// List, never a watch (Rule 4 in ARCHITECTURE.md).
//
// A failed list keeps the arrays already exported. A brief API server
// outage says nothing about which arrays are configured, and emptying the
// selector for it would hide every array from the dashboard.
func (r *Registry) RunArrayInventory(ctx context.Context, list func(context.Context) ([]string, error)) {
	r.runArrayInventory(ctx, ArrayInventoryEvery, list)
}

func (r *Registry) runArrayInventory(
	ctx context.Context,
	every time.Duration,
	list func(context.Context) ([]string, error),
) {
	refresh := func() {
		listCtx, cancel := context.WithTimeout(ctx, arrayInventoryTimeout)
		defer cancel()
		clusters, err := list(listCtx)
		if err != nil {
			if ctx.Err() == nil {
				slog.WarnContext(ctx, "metrics: could not list StorageClasses for csi_qumulo_array_info; "+
					"keeping the arrays already exported and retrying later", "error", err)
			}
			return
		}
		r.SetConfiguredArrays(clusters)
	}

	refresh()
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh()
		}
	}
}
