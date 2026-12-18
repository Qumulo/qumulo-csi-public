// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package k8s

import (
	"context"
	"fmt"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
)

// sharedPVListTimeout bounds one shared list. It does not belong to any one
// caller, so a caller that gives up does not cancel it for the others; each
// caller still stops waiting when its own context ends.
const sharedPVListTimeout = 60 * time.Second

// sharedPVList lets callers that want the PV list at the same moment share
// one list, instead of each reading every page.
//
// Every DeleteVolume that has something to remove lists all of this driver's
// PVs, and csi-provisioner runs 100 deletes at once. Each reading its own
// list, 10,000 PVs were 100 x 20 pages = 2,000 requests behind one client
// rate limit, longer than csi-provisioner's 60 s timeout: every delete timed
// out, was retried and timed out again, and 9 of 10,000 volumes were deleted
// in 4 hours.
//
// The rule that keeps the ownership checks exactly as fresh as before: a
// caller only takes a list that *starts after it arrived*. A caller that
// arrives while a list is running waits for the next one, which starts when
// the running one ends and is shared by everyone who arrived meanwhile. So a
// caller never sees a PV state older than its own request, at most one list
// runs at a time per driver name, and a caller waits for at most that list
// and the next.
//
// Nothing is kept: a list is handed to the callers waiting for it and then
// dropped, so this is not a cache and not a watch (Rules 0 and 4 in
// ARCHITECTURE.md). Callers get the same slice and must only read it.
type sharedPVList struct {
	mu    sync.Mutex
	gates map[string]*pvListGate
}

// pvListGate is the state for one driver name: whether a list is running,
// and the round that starts after it, which late arrivals join.
type pvListGate struct {
	running bool
	next    *pvListRound
}

// pvListRound is one list and everyone waiting for it. pvs and err are set
// before done is closed and never changed after.
type pvListRound struct {
	done chan struct{}
	pvs  []corev1.PersistentVolume
	err  error
}

type pvFetch func(ctx context.Context, driverName string) ([]corev1.PersistentVolume, error)

// list returns a list of driverName's PVs that started after this call did.
func (s *sharedPVList) list(ctx context.Context, driverName string, fetch pvFetch) ([]corev1.PersistentVolume, error) {
	s.mu.Lock()
	if s.gates == nil {
		s.gates = map[string]*pvListGate{}
	}
	gate := s.gates[driverName]
	if gate == nil {
		gate = &pvListGate{}
		s.gates[driverName] = gate
	}
	var round *pvListRound
	if !gate.running {
		gate.running = true
		round = &pvListRound{done: make(chan struct{})}
		go s.run(driverName, gate, round, fetch)
	} else {
		if gate.next == nil {
			gate.next = &pvListRound{done: make(chan struct{})}
		}
		round = gate.next
	}
	s.mu.Unlock()

	select {
	case <-round.done:
		return round.pvs, round.err
	case <-ctx.Done():
		return nil, fmt.Errorf("listing PersistentVolumes: waiting for the list: %w", ctx.Err())
	}
}

// run lists for round, then for each round that late callers joined
// meanwhile, until none is waiting.
func (s *sharedPVList) run(driverName string, gate *pvListGate, round *pvListRound, fetch pvFetch) {
	for round != nil {
		ctx, cancel := context.WithTimeout(context.Background(), sharedPVListTimeout)
		round.pvs, round.err = fetch(ctx, driverName)
		cancel()
		close(round.done)

		s.mu.Lock()
		round, gate.next = gate.next, nil
		if round == nil {
			gate.running = false
		}
		s.mu.Unlock()
	}
}
