package server

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_SshKeysMirror_DefaultAndCustom(t *testing.T) {
	const customUrl = "https://example.test/custom.keys"

	t.Setenv("VERV_MIRROR_URL", "https://example.test/mirror/")

	transport := &mirrorTransport{responses: map[string]mirrorResponse{
		defaultSshKeyUrl: {err: io.ErrUnexpectedEOF},
		"https://example.test/mirror/alexskilled.keys": {status: http.StatusOK, body: "ssh-ed25519 test-key\n"},
		customUrl: {err: io.ErrUnexpectedEOF},
	}}
	old := http.DefaultTransport

	http.DefaultTransport = transport

	t.Cleanup(func() { http.DefaultTransport = old })

	dir := t.TempDir()
	userName, err := filepath.Rel(homeRoot, dir)
	require.NoError(t, err)

	_, err = installSshKeys(context.Background(), Options{UserName: userName, SshKeyUrl: defaultSshKeyUrl})
	require.Error(t, err) // The temporary path is not a system user; ownership lookup fails after writing.

	contents, err := os.ReadFile(filepath.Join(dir, ".ssh", "authorized_keys"))
	require.NoError(t, err)
	require.Equal(t, "ssh-ed25519 test-key\n", string(contents))
	require.Equal(t, []string{defaultSshKeyUrl, "https://example.test/mirror/alexskilled.keys"}, transport.urls)

	transport.urls = nil
	_, err = installSshKeys(context.Background(), Options{UserName: userName, SshKeyUrl: customUrl})
	require.Error(t, err)
	require.Equal(t, []string{customUrl}, transport.urls)
}
