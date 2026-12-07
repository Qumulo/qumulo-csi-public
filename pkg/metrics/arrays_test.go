// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package metrics

import (
	"context"
	"errors"
	"sort"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qumulo-csi-driver/pkg/version"
)

// exportedArrays is every cluster label csi_qumulo_array_info carries, as a
// scrape of the registry would see it.
func exportedArrays(t *testing.T, r *Registry) []string {
	t.Helper()
	families, err := r.registry.Gather()
	require.NoError(t, err)
	var out []string
	for _, f := range families {
		if f.GetName() != "csi_qumulo_array_info" {
			continue
		}
		for _, m := range f.GetMetric() {
			assert.Equal(t, 1.0, m.GetGauge().GetValue())
			for _, l := range m.GetLabel() {
				if l.GetName() == "cluster" {
					out = append(out, l.GetValue())
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

func TestSetConfiguredArraysExportsExactlyTheListedArrays(t *testing.T) {
	r := New(version.Info{})
	assert.Empty(t, exportedArrays(t, r), "nothing before the first list")

	r.SetConfiguredArrays([]string{"a.example.com:8000", "b.example.com:8000", ""})
	assert.Equal(t, []string{"a.example.com:8000", "b.example.com:8000"}, exportedArrays(t, r),
		"an empty label is never exported")

	// A class deleted and another added.
	r.SetConfiguredArrays([]string{"b.example.com:8000", "c.example.com:8443"})
	assert.Equal(t, []string{"b.example.com:8000", "c.example.com:8443"}, exportedArrays(t, r))

	// The last class gone: the selector has nothing to offer.
	r.SetConfiguredArrays(nil)
	assert.Empty(t, exportedArrays(t, r))
}

func TestArrayInfoHelpSaysWhatItIsNot(t *testing.T) {
	r := New(version.Info{})
	ch := make(chan *prometheus.Desc, 1)
	r.arrays.info.Describe(ch)
	desc := (<-ch).String()
	for _, must := range []string{"no call to", "not that it is reachable", "controller only"} {
		assert.Contains(t, desc, must)
	}
}

// The loop: a list at once rather than after the first tick (the selector
// must fill at startup), a list every ArrayInventoryEvery after that, a failed
// list keeps what is exported, and the context stops it. synctest's fake clock
// runs the 5-minute ticker without waiting for it.
func TestRunArrayInventoryListsAtOnceThenOnItsTicker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := New(version.Info{})
		var lists atomic.Int64
		list := func(ctx context.Context) ([]string, error) {
			_, hasDeadline := ctx.Deadline()
			assert.True(t, hasDeadline, "every list is bounded")
			switch lists.Add(1) {
			case 1:
				return []string{"a.example.com:8000"}, nil
			case 2:
				return nil, errors.New("the API server is restarting")
			default:
				return []string{"a.example.com:8000", "b.example.com:8000"}, nil
			}
		}

		ctx, cancel := context.WithCancel(context.Background())
		stopped := make(chan struct{})
		go func() { r.RunArrayInventory(ctx, list); close(stopped) }()

		synctest.Wait()
		assert.Equal(t, int64(1), lists.Load(), "the first list runs at startup, not after a tick")
		assert.Equal(t, []string{"a.example.com:8000"}, exportedArrays(t, r))

		time.Sleep(ArrayInventoryEvery)
		synctest.Wait()
		assert.Equal(t, int64(2), lists.Load())
		assert.Equal(t, []string{"a.example.com:8000"}, exportedArrays(t, r),
			"a failed list keeps the arrays already exported")

		time.Sleep(ArrayInventoryEvery)
		synctest.Wait()
		assert.Equal(t, int64(3), lists.Load())
		assert.Equal(t, []string{"a.example.com:8000", "b.example.com:8000"}, exportedArrays(t, r))

		cancel()
		synctest.Wait()
		select {
		case <-stopped:
		default:
			t.Fatal("RunArrayInventory did not return when its context ended")
		}
	})
}
