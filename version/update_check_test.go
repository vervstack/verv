package version

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	mirrorTag = "v2.0.0"
	testTag   = "v4.5.6"
)

type tagTransport struct {
	githubStatus int
	githubBody   string
	mirrorBody   string
	urls         []string
}

func (t *tagTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.urls = append(t.urls, req.URL.String())

	status, body := t.githubStatus, t.githubBody

	if len(t.urls) > 1 {
		status, body = http.StatusOK, t.mirrorBody
	}

	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}

//nolint:paralleltest // This test sets the mirror environment variable.
func Test_LatestTag_GithubAndMirror(t *testing.T) {
	t.Setenv("VERV_MIRROR_URL", "https://example.com/mirror///")

	cases := []struct {
		name       string
		status     int
		body       string
		want       string
		wantMirror bool
	}{
		{"github success", http.StatusOK, `{"tag_name":"` + testTag + `"}`, testTag, false},
		{"github failure", http.StatusBadGateway, "", mirrorTag, true},
		{"invalid json", http.StatusOK, "{", mirrorTag, true},
		{"missing tag", http.StatusOK, `{}`, mirrorTag, true},
		{"wrong tag type", http.StatusOK, `{"tag_name":42}`, mirrorTag, true},
		{"empty tag", http.StatusOK, `{"tag_name":"  "}`, mirrorTag, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			transport := &tagTransport{githubStatus: tc.status, githubBody: tc.body, mirrorBody: " v2.0.0\n"}
			client := &http.Client{Transport: transport}
			tag := latestTag(context.Background(), client)
			require.Equal(t, tc.want, tag)

			if tc.wantMirror {
				require.Equal(t, []string{githubLatestReleaseUrl, "https://example.com/mirror/tag.txt"}, transport.urls)
			} else {
				require.Equal(t, []string{githubLatestReleaseUrl}, transport.urls)
			}
		})
	}
}

func Test_MirrorBaseURL_Default(t *testing.T) {
	t.Setenv("VERV_MIRROR_URL", "")
	require.Equal(t, "https://vervstack.ru/mirror", mirrorBaseURL())
}

func Test_CompareTag_Scenarios(t *testing.T) {
	t.Parallel()

	cases := []struct {
		tag, local, want string
		update           bool
	}{
		{testTag, "v1.2.2", testTag, true},
		{testTag, testTag, testTag, false},
		{testTag, "v5.0.0", testTag, false},
		{"invalid", "v1.0.0", "", false},
		{"v1.0.0", "dev", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.tag+"/"+tc.local, func(t *testing.T) {
			t.Parallel()

			tag, update := compareTag(tc.tag, tc.local)
			require.Equal(t, tc.want, tag)
			require.Equal(t, tc.update, update)
		})
	}
}
