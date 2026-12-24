package server

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	mirrorFixture = `[
  {"tag_name":"v0.6.1","assets":[]},
  {"tag_name":"v0.7.1","draft":false,"prerelease":false,"assets":[{
    "name":"sysbox.linux_amd64.deb",
    "browser_download_url":"https://vervstack.ru/mirror/sysbox/v0.7.1/sysbox.linux_amd64.deb"
  }]},
  {"tag_name":"v9.0.0","draft":true}
 ]`
)

type mirrorTransport struct {
	responses map[string]mirrorResponse
	urls      []string
}

type mirrorResponse struct {
	status int
	body   string
	err    error
}

func (m *mirrorTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	m.urls = append(m.urls, req.URL.String())

	response := m.responses[req.URL.String()]

	if response.err != nil {
		return nil, response.err
	}

	result := &http.Response{
		StatusCode: response.status,
		Body:       io.NopCloser(strings.NewReader(response.body)),
		Header:     make(http.Header),
	}

	return result, nil
}

func Test_SysboxMirror_Fallback(t *testing.T) {
	cases := []struct {
		name   string
		github mirrorResponse
	}{
		{"transport error", mirrorResponse{err: io.ErrUnexpectedEOF}},
		{"status", mirrorResponse{status: http.StatusForbidden}},
		{"invalid json", mirrorResponse{status: http.StatusOK, body: "{"}},
		{"no valid releases", mirrorResponse{status: http.StatusOK, body: `[{"tag_name":"latest"}]`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("VERV_MIRROR_URL", "https://example.test/base///")

			transport := &mirrorTransport{responses: map[string]mirrorResponse{
				sysboxReleasesUrl: tc.github,
				"https://example.test/base/sysbox/releases.json": {status: http.StatusOK, body: mirrorFixture},
			}}
			old := http.DefaultTransport

			http.DefaultTransport = transport

			t.Cleanup(func() { http.DefaultTransport = old })

			releases, err := fetchSysboxReleases(context.Background())
			require.NoError(t, err)
			require.Equal(t, []string{sysboxReleasesUrl, "https://example.test/base/sysbox/releases.json"}, transport.urls)
			require.Len(t, releases, 2)
			require.Equal(t, "0.7.1", releases[0].Version)
			require.Equal(t, "https://vervstack.ru/mirror/sysbox/v0.7.1/sysbox.linux_amd64.deb", releases[0].Assets[0].Url)
		})
	}
}

func Test_SysboxMirror_HappyPathAndEmptyMirror(t *testing.T) {
	t.Setenv("VERV_MIRROR_URL", "")
	require.Equal(t, "https://vervstack.ru/mirror", sysboxMirrorBase())

	transport := &mirrorTransport{responses: map[string]mirrorResponse{
		sysboxReleasesUrl: {status: http.StatusOK, body: mirrorFixture},
		"https://vervstack.ru/mirror/sysbox/releases.json": {status: http.StatusOK, body: `[]`},
	}}
	old := http.DefaultTransport

	http.DefaultTransport = transport

	t.Cleanup(func() { http.DefaultTransport = old })

	_, err := fetchSysboxReleases(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{sysboxReleasesUrl}, transport.urls)

	transport.responses[sysboxReleasesUrl] = mirrorResponse{status: http.StatusBadGateway}
	_, err = fetchSysboxReleases(context.Background())
	require.ErrorIs(t, err, errSysboxNoReleases)
}
