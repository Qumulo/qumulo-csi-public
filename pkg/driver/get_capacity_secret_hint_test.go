// Copyright (c) 2026 Qumulo, Inc. All rights reserved.
// Use of this software is governed by the Qumulo CSI Driver License
// found in the LICENSE file at the root of this repository.
// SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

package driver

import (
	"context"
	"testing"
	"time"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"qumulo-csi-driver/pkg/qumulo"
)

// GetCapacity reuses a successful Secret read for secretHintTTL. Every call
// used to read its Secret from the Kubernetes API, under the controller's
// 20-a-second client limit, so the capacity loop could never run faster than
// 20 calls a second and csi-provisioner's queue took minutes to drain after a
// burst of provisioning.

// newHintCapacityServer builds a ControllerServer whose clients record the
// token they were built with, on a frozen capacity clock the test moves.
func newHintCapacityServer(t *testing.T, reader SecretReader, tokens *[]string) (*ControllerServer, *time.Time) {
	t.Helper()
	now := time.Unix(3_000_000, 0)
	capacityNow = func() time.Time { return now }
	t.Cleanup(func() { capacityNow = time.Now; noQuotaHints.Clear(); freeSpaceHints.Clear() })

	client := &MockClient{
		GetCapacityFunc: func(context.Context) (qumulo.FileSystemCapacity, error) {
			return qumulo.FileSystemCapacity{TotalSizeBytes: 100 << 30, FreeSizeBytes: 40 << 30}, nil
		},
		LookupFileByPathFunc: func(_ context.Context, path string) (qumulo.FileInfo, error) {
			return qumulo.FileInfo{}, &qumulo.APIError{StatusCode: 404}
		},
	}
	d, err := NewDriver(Config{
		Name:    "csi.qumulo.com",
		Version: "0.1.0",
		NewClient: func(_, token string) qumulo.ClientInterface {
			*tokens = append(*tokens, token)
			return client
		},
		SecretReader: reader,
	})
	require.NoError(t, err)
	return NewControllerServer(d), &now
}

func getCapacity(t *testing.T, srv *ControllerServer, secret string) error {
	t.Helper()
	_, err := srv.GetCapacity(context.Background(), &csi.GetCapacityRequest{
		Parameters: capacityParams("192.0.2.10", "/csi/vol", "qumulo-csi", secret),
	})
	return err
}

func TestGetCapacityReadsEachSecretOncePerHintWindow(t *testing.T) {
	reader := &fakeSecretReader{secrets: map[string]map[string][]byte{
		"qumulo-csi/a": {secretKeyToken: []byte("ta")},
		"qumulo-csi/b": {secretKeyToken: []byte("tb")},
	}}
	var tokens []string
	srv, now := newHintCapacityServer(t, reader, &tokens)

	// One poll of 30 classes naming two Secrets reads each Secret once.
	for i := range 30 {
		secret := "a"
		if i%3 == 0 {
			secret = "b"
		}
		require.NoError(t, getCapacity(t, srv, secret))
	}
	require.ElementsMatch(t, []string{"qumulo-csi/a", "qumulo-csi/b"}, reader.calls)
	require.Len(t, tokens, 30, "every call still builds its client, with its own Secret's token")
	require.Equal(t, "tb", tokens[0])
	require.Equal(t, "ta", tokens[1])

	// Just inside the window: still no read.
	*now = now.Add(secretHintTTL - time.Millisecond)
	require.NoError(t, getCapacity(t, srv, "a"))
	require.Len(t, reader.calls, 2)
}

func TestGetCapacityPicksUpARotatedSecretAfterTheHintWindow(t *testing.T) {
	reader := &fakeSecretReader{secrets: map[string]map[string][]byte{
		"qumulo-csi/a": {secretKeyToken: []byte("old")},
	}}
	var tokens []string
	srv, now := newHintCapacityServer(t, reader, &tokens)

	require.NoError(t, getCapacity(t, srv, "a"))
	reader.secrets["qumulo-csi/a"] = map[string][]byte{secretKeyToken: []byte("new")}

	*now = now.Add(secretHintTTL)
	require.NoError(t, getCapacity(t, srv, "a"))
	require.Equal(t, []string{"old", "new"}, tokens, "an expired hint is read again, so rotation lands within the TTL")
	require.Len(t, reader.calls, 2)
}

func TestGetCapacityNeverRemembersAFailedSecretRead(t *testing.T) {
	reader := &fakeSecretReader{secrets: map[string]map[string][]byte{}}
	var tokens []string
	srv, _ := newHintCapacityServer(t, reader, &tokens)

	// Missing: every call reads, and every call fails with its own error.
	for range 3 {
		err := getCapacity(t, srv, "late")
		require.Equal(t, codes.FailedPrecondition, status.Code(err))
		require.Contains(t, err.Error(), "does not exist")
	}
	require.Len(t, reader.calls, 3)

	// Created later: the very next call sees it, with no wait for a TTL.
	reader.secrets["qumulo-csi/late"] = map[string][]byte{secretKeyToken: []byte("t")}
	require.NoError(t, getCapacity(t, srv, "late"))
	require.Equal(t, []string{"t"}, tokens)
}

func TestGetCapacitySecretHintsAreNotSharedBetweenControllers(t *testing.T) {
	reader := &fakeSecretReader{secrets: map[string]map[string][]byte{
		"qumulo-csi/a": {secretKeyToken: []byte("ta")},
	}}
	var tokens []string
	first, _ := newHintCapacityServer(t, reader, &tokens)
	require.NoError(t, getCapacity(t, first, "a"))

	second := NewControllerServer(first.driver)
	require.NoError(t, getCapacity(t, second, "a"))
	require.Len(t, reader.calls, 2, "a new controller starts with no hints")
}
