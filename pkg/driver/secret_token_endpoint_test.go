package driver

import (
	"context"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"qumulo-csi-driver/pkg/qumulo"
)

// The capacity and inventory paths pick a Secret's token by the rule every
// other RPC uses: the key named after the host the call dials, then "token".
// They used to read "token" alone, so a Secret serving several arrays sent one
// array's token to another (HTTP 401 on a lab array, 2 Dec 2026) and a Secret
// keyed by address only failed outright.

func TestTokenForEndpointPicksTheDialledHostsToken(t *testing.T) {
	ref := secretRef{Namespace: "qumulo-csi", Name: "tokens"}
	multi := map[string][]byte{
		"192.0.2.10":           []byte("token-a"),
		"198.51.100.50":        []byte("token-cnq"),
		"qumulo-b.example.com": []byte("token-b-name"),
		"fd00::7":              []byte("token-v6"),
		secretKeyToken:         []byte("token-a"),
	}

	cases := []struct {
		name    string
		data    map[string][]byte
		server  string
		apiURL  string
		want    string
		wantErr string
	}{
		{name: "only a token key: unchanged behaviour",
			data: map[string][]byte{secretKeyToken: []byte("only")}, server: "192.0.2.10", want: "only"},
		{name: "host key equal to token", data: multi, server: "192.0.2.10", want: "token-a"},
		{name: "host key differs from token: the dialled array's token wins",
			data: multi, server: "198.51.100.50", want: "token-cnq"},
		{name: "host keys only, no token key",
			data: map[string][]byte{"198.51.100.50": []byte("token-cnq")}, server: "198.51.100.50", want: "token-cnq"},
		{name: "apiUrl names another host: its key, never the server's",
			data: multi, server: "198.51.100.50", apiURL: "https://192.0.2.10:8000", want: "token-a"},
		{name: "apiUrl host has no key: token, not the server's key",
			data:   map[string][]byte{"198.51.100.50": []byte("token-cnq"), secretKeyToken: []byte("fallback")},
			server: "198.51.100.50", apiURL: "https://mgmt.example.com:8000/", want: "fallback"},
		{name: "hostname server", data: multi, server: "qumulo-b.example.com", want: "token-b-name"},
		{name: "IPv6 server", data: multi, server: "fd00::7", want: "token-v6"},
		{name: "IPv6 apiUrl with port", data: multi, server: "x", apiURL: "https://[fd00::7]:8000", want: "token-v6"},
		{name: "whitespace around the value is trimmed",
			data: map[string][]byte{"198.51.100.50": []byte("  token-cnq\n")}, server: "198.51.100.50", want: "token-cnq"},
		{name: "blank host key falls through to token",
			data:   map[string][]byte{"198.51.100.50": []byte("  "), secretKeyToken: []byte("fallback")},
			server: "198.51.100.50", want: "fallback"},
		{name: "neither key: names both keys and the Secret's keys, no values",
			data: map[string][]byte{"203.0.113.60": []byte("secret-value")}, server: "198.51.100.50",
			wantErr: `secret qumulo-csi/tokens has neither a key named "198.51.100.50", the host this call dials, nor a "token" key (it has: 203.0.113.60)`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tokenForEndpoint(tc.data, ref, tc.server, tc.apiURL)
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				require.NotContains(t, err.Error(), "secret-value")
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

// TestDialledEndpointMatchesClientFor pins the shared endpoint rule: the host a
// token is looked up under is the host clientFor dials.
func TestDialledEndpointMatchesClientFor(t *testing.T) {
	require.Equal(t, "https://192.0.2.10:8000", dialledEndpoint("192.0.2.10", ""))
	require.Equal(t, "https://[fd00::7]:8000", dialledEndpoint("fd00::7", ""))
	require.Equal(t, "https://mgmt.example.com:8000", dialledEndpoint("192.0.2.10", " https://mgmt.example.com:8000/ "))
}

// recordingDriver builds a ControllerServer whose clients remember the
// endpoint and token they were built with.
type tokenUse struct{ baseURL, token string }

func newRecordingCapacityServer(t *testing.T, reader SecretReader, used *[]tokenUse) *ControllerServer {
	t.Helper()
	client := &MockClient{
		GetCapacityFunc: func(context.Context) (qumulo.FileSystemCapacity, error) {
			return qumulo.FileSystemCapacity{TotalSizeBytes: 100 << 30, FreeSizeBytes: 40 << 30}, nil
		},
		LookupFileByPathFunc: func(_ context.Context, path string) (qumulo.FileInfo, error) {
			return qumulo.FileInfo{ID: "12884901888", Path: path, Type: "FS_FILE_TYPE_DIRECTORY"}, nil
		},
		GetQuotaFunc: func(context.Context, string) (uint64, error) { return 0, newTestNotFoundError() },
	}
	d, err := NewDriver(Config{
		Name:    "csi.qumulo.com",
		Version: "0.1.0",
		NewClient: func(baseURL, token string) qumulo.ClientInterface {
			*used = append(*used, tokenUse{baseURL, token})
			return client
		},
		SecretReader: reader,
	})
	require.NoError(t, err)
	return NewControllerServer(d)
}

// TestGetCapacityUsesTheDialledArraysTokenFromAMultiArraySecret is the
// reproduction: one Secret holds a token per array, its "token" key is array
// A's, and a class on the CNQ array must be read with the CNQ token.
func TestGetCapacityUsesTheDialledArraysTokenFromAMultiArraySecret(t *testing.T) {
	reader := &fakeSecretReader{secrets: map[string]map[string][]byte{
		"qumulo-csi/qumulo-replication-tokens": {
			"192.0.2.10":    []byte("token-a"),
			"192.0.2.20":    []byte("token-b"),
			"198.51.100.50": []byte("token-cnq"),
			secretKeyToken:  []byte("token-a"),
		},
	}}

	for server, want := range map[string]string{"198.51.100.50": "token-cnq", "192.0.2.20": "token-b", "192.0.2.10": "token-a"} {
		t.Run(server, func(t *testing.T) {
			var used []tokenUse
			srv := newRecordingCapacityServer(t, reader, &used)
			_, err := srv.GetCapacity(context.Background(), &csi.GetCapacityRequest{
				Parameters: capacityParams(server, "/csi/vol", "qumulo-csi", "qumulo-replication-tokens"),
			})
			require.NoError(t, err)
			require.NotEmpty(t, used)
			for _, u := range used {
				require.Equal(t, "https://"+server+":8000", u.baseURL)
				require.Equal(t, want, u.token, "GetCapacity for %s must authenticate with that array's token", server)
			}
		})
	}
}

// TestGetCapacityAcceptsASecretKeyedByAddressOnly: the chart README says a
// Secret keyed by address needs no "token" key; capacity used to refuse it.
func TestGetCapacityAcceptsASecretKeyedByAddressOnly(t *testing.T) {
	reader := &fakeSecretReader{secrets: map[string]map[string][]byte{
		"qumulo-csi/by-address": {"198.51.100.50": []byte("token-cnq")},
	}}
	var used []tokenUse
	srv := newRecordingCapacityServer(t, reader, &used)
	_, err := srv.GetCapacity(context.Background(), &csi.GetCapacityRequest{
		Parameters: capacityParams("198.51.100.50", "/csi/vol", "qumulo-csi", "by-address"),
	})
	require.NoError(t, err)
	require.Equal(t, "token-cnq", used[0].token)
}

// TestGetCapacityStillRefusesASecretWithNoUsableKey keeps the failure mode:
// FailedPrecondition, naming what was looked for.
func TestGetCapacityStillRefusesASecretWithNoUsableKey(t *testing.T) {
	reader := &fakeSecretReader{secrets: map[string]map[string][]byte{
		"qumulo-csi/other": {"192.0.2.10": []byte("token-a")},
	}}
	var used []tokenUse
	srv := newRecordingCapacityServer(t, reader, &used)
	_, err := srv.GetCapacity(context.Background(), &csi.GetCapacityRequest{
		Parameters: capacityParams("198.51.100.50", "/csi/vol", "qumulo-csi", "other"),
	})
	require.Error(t, err)
	require.Equal(t, codes.FailedPrecondition, status.Code(err))
	require.Contains(t, err.Error(), `key named "198.51.100.50"`)
	require.NotContains(t, err.Error(), "token-a")
	require.Empty(t, used, "no client may be built without a credential for the dialled array")
}

// TestClientForClassUsesEachClassesArrayToken covers the inventory path
// (ListVolumes, ControllerGetVolume): two classes on two arrays sharing one
// Secret each get their own array's token.
func TestClientForClassUsesEachClassesArrayToken(t *testing.T) {
	reader := &fakeSecretReader{secrets: map[string]map[string][]byte{
		"qumulo-csi/qumulo-replication-tokens": {
			"192.0.2.10":    []byte("token-a"),
			"198.51.100.50": []byte("token-cnq"),
			secretKeyToken:  []byte("token-a"),
		},
	}}
	var used []tokenUse
	srv := newRecordingCapacityServer(t, reader, &used)

	for _, tc := range []struct{ name, server, apiURL, want string }{
		{"qumulo-nfs41", "192.0.2.10", "", "token-a"},
		{"qumulo-cnq-nfs3", "198.51.100.50", "https://198.51.100.50:8000", "token-cnq"},
	} {
		class := managedClass{
			name:   tc.name,
			params: volumeParams{Server: tc.server, APIURL: tc.apiURL},
			raw: StorageClassInfo{Name: tc.name, Parameters: map[string]string{
				coParamProvisionerSecretName:      "qumulo-replication-tokens",
				coParamProvisionerSecretNamespace: "qumulo-csi",
			}},
		}
		used = nil
		_, err := srv.clientForClass(context.Background(), class)
		require.NoError(t, err, tc.name)
		require.Len(t, used, 1)
		require.Equal(t, tc.want, used[0].token, "class %s", tc.name)
	}
}
