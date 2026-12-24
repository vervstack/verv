package version

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.redsock.ru/rerrors"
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

type timeoutTagTransport struct {
	calls        int
	secondCtxErr error
}

func (t *timeoutTagTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.calls++
	if t.calls == 1 {
		<-req.Context().Done()

		return nil, rerrors.Wrap(req.Context().Err())
	}

	t.secondCtxErr = req.Context().Err()

	response := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader("v0.0.71\n")),
		Header:     make(http.Header),
	}

	return response, nil
}

func Test_LatestTag_TimeoutFallback(t *testing.T) {
	t.Parallel()

	transport := &timeoutTagTransport{}
	client := &http.Client{Transport: transport, Timeout: 50 * time.Millisecond}
	tag := latestTag(context.Background(), client)

	require.Equal(t, "v0.0.71", tag)
	require.NoError(t, transport.secondCtxErr)
	require.Equal(t, 2, transport.calls)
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
