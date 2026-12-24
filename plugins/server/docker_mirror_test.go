package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_NormalizeDockerMirror(t *testing.T) {
	cases := []struct {
		input, want string
		invalid     bool
	}{
		{"example.com/", "https://example.com", false}, {"http://example.com/", "http://example.com", false},
		{"ftp://example.com", "", true}, {"https://", "", true}, {"https://u@example.com", "", true},
		{"https://example.com?q=x", "", true}, {"https://example.com#x", "", true}, {"", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got, err := NormalizeDockerMirror(tc.input)
			if tc.invalid {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func Test_DockerHubProbe(t *testing.T) {
	old := dockerHubProbeURL

	t.Cleanup(func() { dockerHubProbeURL = old })

	for _, tc := range []struct {
		name   string
		status int
		want   bool
	}{{"unauthorized", 401, true}, {"ok", 200, true}, {"unavailable", 503, false}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status) }))
			defer srv.Close()

			dockerHubProbeURL = srv.URL + "/v2/"

			require.Equal(t, tc.want, IsDockerHubReachable())
		})
	}

	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	dockerHubProbeURL = srv.URL + "/v2/"
	srv.Close()
	require.False(t, IsDockerHubReachable())
}

func Test_ConfigureDockerMirror(t *testing.T) {
	oldPath, oldReload := dockerDaemonJSONPath, reloadDockerDaemonFn

	t.Cleanup(func() { dockerDaemonJSONPath, reloadDockerDaemonFn = oldPath, oldReload })

	dockerDaemonJSONPath = filepath.Join(t.TempDir(), "docker", "daemon.json")

	calls := 0

	reloadDockerDaemonFn = func(context.Context) error {
		calls++
		return nil
	}

	ctx := context.Background()
	opts := Options{DockerMirror: "https://example.com"}
	require.False(t, isDockerMirrorSetUp(ctx, opts))
	require.True(t, isDockerMirrorSetUp(ctx, Options{}))

	_, err := ConfigureDockerMirror(ctx, opts)
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.True(t, isDockerMirrorSetUp(ctx, opts))

	original := []byte(`{"log-driver":"json-file","mtu":1400,"registry-mirrors":["https://old"]}`)

	err = os.WriteFile(dockerDaemonJSONPath, original, 0o644)
	require.NoError(t, err)

	_, err = ConfigureDockerMirror(ctx, opts)
	require.NoError(t, err)

	backup, err := os.ReadFile(dockerDaemonJSONPath + ".bak")
	require.NoError(t, err)
	require.Equal(t, original, backup)

	data, err := os.ReadFile(dockerDaemonJSONPath)
	require.NoError(t, err)

	var cfg map[string]any

	err = json.Unmarshal(data, &cfg)
	require.NoError(t, err)
	require.Equal(t, "json-file", cfg["log-driver"])
	require.Equal(t, float64(1400), cfg["mtu"])
	require.Equal(t, []any{"https://example.com"}, cfg["registry-mirrors"])

	corrupt := []byte("{bad")

	err = os.WriteFile(dockerDaemonJSONPath, corrupt, 0o644)
	require.NoError(t, err)

	_, err = ConfigureDockerMirror(ctx, opts)
	require.Error(t, err)

	data, err = os.ReadFile(dockerDaemonJSONPath)
	require.NoError(t, err)
	require.Equal(t, corrupt, data)

	err = os.WriteFile(dockerDaemonJSONPath, []byte("{}"), 0o644)
	require.NoError(t, err)

	reloadErr := errors.New("reload failed")

	reloadDockerDaemonFn = func(context.Context) error { return reloadErr }
	_, err = ConfigureDockerMirror(ctx, opts)
	require.ErrorIs(t, err, reloadErr)
}
