// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package k8s

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
	"k8s.io/client-go/util/flowcontrol"
)

// blockingFetch counts lists, and holds each one until release is called.
// Each list answers with one PV named after its round, so a caller can tell
// which list it got.
type blockingFetch struct {
	calls   atomic.Int32
	started chan int32
	release chan struct{}
	err     error
}

func newBlockingFetch() *blockingFetch {
	return &blockingFetch{started: make(chan int32, 16), release: make(chan struct{})}
}

func (f *blockingFetch) fetch(ctx context.Context, _ string) ([]corev1.PersistentVolume, error) {
	n := f.calls.Add(1)
	f.started <- n
	select {
	case <-f.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if f.err != nil {
		return nil, f.err
	}
	return []corev1.PersistentVolume{{ObjectMeta: metav1.ObjectMeta{Name: "round-" + strconv.Itoa(int(n))}}}, nil
}

func roundOf(t *testing.T, pvs []corev1.PersistentVolume) string {
	t.Helper()
	require.Len(t, pvs, 1)
	return pvs[0].Name
}

// One caller at a time is what a quiet cluster sees: each gets its own,
// fresh list, as before the lists were shared.
func TestSharedPVListCallersOneAfterAnotherEachGetAFreshList(t *testing.T) {
	var s sharedPVList
	f := newBlockingFetch()
	close(f.release)

	for want := 1; want <= 3; want++ {
		pvs, err := s.list(context.Background(), "csi.qumulo.com", f.fetch)
		require.NoError(t, err)
		assert.Equal(t, "round-"+strconv.Itoa(want), roundOf(t, pvs))
	}
	assert.EqualValues(t, 3, f.calls.Load())
}

// The freshness rule: a caller that arrives while a list is running must not
// get that list -- it may have read the PVs before the caller's request
// existed -- but the next one.
func TestSharedPVListACallerArrivingDuringAListGetsTheNextOne(t *testing.T) {
	var s sharedPVList
	f := newBlockingFetch()

	first := make(chan string, 1)
	go func() {
		pvs, err := s.list(context.Background(), "csi.qumulo.com", f.fetch)
		assert.NoError(t, err)
		first <- pvs[0].Name
	}()
	<-f.started // round 1 is running

	second := make(chan string, 1)
	go func() {
		pvs, err := s.list(context.Background(), "csi.qumulo.com", f.fetch)
		assert.NoError(t, err)
		second <- pvs[0].Name
	}()
	waitForNextRound(t, &s, "csi.qumulo.com")

	close(f.release)
	assert.Equal(t, "round-1", <-first)
	assert.Equal(t, "round-2", <-second)
}

// 100 deletes at once share the lists: one running and one for everyone who
// arrived while it ran, not 100.
func TestSharedPVListManyCallersShareTwoLists(t *testing.T) {
	var s sharedPVList
	f := newBlockingFetch()

	var wg sync.WaitGroup
	got := make(chan string, 100)
	call := func() {
		defer wg.Done()
		pvs, err := s.list(context.Background(), "csi.qumulo.com", f.fetch)
		assert.NoError(t, err)
		got <- pvs[0].Name
	}
	wg.Add(1)
	go call()
	<-f.started
	wg.Add(99)
	for range 99 {
		go call()
	}
	waitForNextRound(t, &s, "csi.qumulo.com")
	time.Sleep(50 * time.Millisecond) // let every caller join it

	close(f.release)
	wg.Wait()
	close(got)

	rounds := map[string]int{}
	for name := range got {
		rounds[name]++
	}
	assert.Equal(t, 1, rounds["round-1"])
	assert.LessOrEqual(t, f.calls.Load(), int32(3), "rounds: %v", rounds)
}

// A failed list fails every caller waiting for it, as each would have failed
// alone, and the next caller gets a new list rather than the error.
func TestSharedPVListAnErrorReachesEveryWaiterAndIsNotKept(t *testing.T) {
	var s sharedPVList
	f := newBlockingFetch()
	f.err = errors.New("apiserver unavailable")

	errs := make(chan error, 2)
	go func() { _, err := s.list(context.Background(), "csi.qumulo.com", f.fetch); errs <- err }()
	<-f.started
	go func() { _, err := s.list(context.Background(), "csi.qumulo.com", f.fetch); errs <- err }()
	waitForNextRound(t, &s, "csi.qumulo.com")
	close(f.release)
	require.Error(t, <-errs)
	require.Error(t, <-errs)

	f.err = nil
	pvs, err := s.list(context.Background(), "csi.qumulo.com", f.fetch)
	require.NoError(t, err)
	assert.Equal(t, "round-3", roundOf(t, pvs))
}

// The caller that started a list giving up must not cancel it for the
// callers still waiting.
func TestSharedPVListACancelledCallerDoesNotCancelTheList(t *testing.T) {
	var s sharedPVList
	f := newBlockingFetch()

	ctx, cancel := context.WithCancel(context.Background())
	firstErr := make(chan error, 1)
	go func() { _, err := s.list(ctx, "csi.qumulo.com", f.fetch); firstErr <- err }()
	<-f.started

	second := make(chan string, 1)
	go func() {
		pvs, err := s.list(context.Background(), "csi.qumulo.com", f.fetch)
		assert.NoError(t, err)
		second <- pvs[0].Name
	}()
	waitForNextRound(t, &s, "csi.qumulo.com")

	cancel()
	require.ErrorIs(t, <-firstErr, context.Canceled)
	close(f.release)
	assert.Equal(t, "round-2", <-second)
	assert.EqualValues(t, 2, f.calls.Load(), "round 1 ran to the end and round 2 followed")
}

// SCALE-01: 10,000 PVs (20 pages), 100 deletes at once, a client limited to
// 20 requests a second, and csi-provisioner's 60 s. Each reading its own list
// that is 2,000 requests, about 100 s, and every delete timed out. Shared,
// it is a few lists of 20 pages.
func TestListPersistentVolumesHundredParallelCallersOverTenThousandPVs(t *testing.T) {
	const total = 10000
	all := make([]corev1.PersistentVolume, total)
	for i := range all {
		all[i] = *csiPV(fmt.Sprintf("pvc-%05d", i), "csi.qumulo.com", fmt.Sprintf("a.example##/csi/v/pvc-%05d", i))
	}
	limiter := flowcontrol.NewTokenBucketRateLimiter(clientQPS, clientBurst)
	var requests atomic.Int32
	client := fake.NewClientset()
	client.PrependReactor("list", "persistentvolumes", func(action k8stesting.Action) (bool, runtime.Object, error) {
		requests.Add(1)
		if err := limiter.Wait(context.Background()); err != nil {
			return true, nil, err
		}
		opts := action.(k8stesting.ListActionImpl).ListOptions
		start := 0
		if opts.Continue != "" {
			start, _ = strconv.Atoi(opts.Continue)
		}
		end := min(start+int(opts.Limit), total)
		list := &corev1.PersistentVolumeList{Items: all[start:end]}
		if end < total {
			list.Continue = strconv.Itoa(end)
		}
		return true, list, nil
	})
	pvClient := NewPersistentVolumeClientFor(client)

	var wg sync.WaitGroup
	var failed atomic.Int32
	began := time.Now()
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			pvs, err := pvClient.ListPersistentVolumes(ctx, "csi.qumulo.com")
			if err != nil || len(pvs) != total {
				failed.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.Zero(t, failed.Load(), "every caller gets the whole list in time")
	assert.LessOrEqual(t, requests.Load(), int32(3*total/persistentVolumePageSize),
		"at most three lists of 20 pages, not 100")
	t.Logf("100 callers, %d requests, %s", requests.Load(), time.Since(began))
}

// waitForNextRound waits until a caller has joined the round after the
// running one.
func waitForNextRound(t *testing.T, s *sharedPVList, driverName string) {
	t.Helper()
	require.Eventually(t, func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		gate := s.gates[driverName]
		return gate != nil && gate.next != nil
	}, 5*time.Second, time.Millisecond)
}
