package version

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	v "github.com/hashicorp/go-version"
)

const (
	githubLatestReleaseUrl = "https://api.github.com/repos/vervstack/verv/releases/latest"
	defaultMirrorUrl       = "https://vervstack.ru/mirror"
	updateCheckTimeout     = 5 * time.Second
	maxTagSize             = 4096
)

func mirrorBaseURL() string {
	base := os.Getenv("VERV_MIRROR_URL")
	if base == "" {
		base = defaultMirrorUrl
	}

	return strings.TrimRight(base, "/")
}

func CanUpdate() (string, bool) {
	client := &http.Client{Timeout: updateCheckTimeout}
	tag := latestTag(context.Background(), client)

	return compareTag(tag, GetVersion())
}

func latestTag(ctx context.Context, client *http.Client) string {
	tag := fetchTag(ctx, client, githubLatestReleaseUrl, true)
	if tag == "" {
		tag = fetchTag(ctx, client, mirrorBaseURL()+"/tag.txt", false)
	}

	return tag
}

func fetchTag(ctx context.Context, client *http.Client, url string, github bool) string {
	reqCtx, cancel := context.WithTimeout(ctx, updateCheckTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return ""
	}

	resp, err := client.Do(req)
	if err != nil {
		return ""
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	if github {
		var release struct {
			TagName string `json:"tag_name"`
		}

		err = json.NewDecoder(resp.Body).Decode(&release)
		if err != nil {
			return ""
		}

		return strings.TrimSpace(release.TagName)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxTagSize))
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(body))
}

func compareTag(tag, local string) (string, bool) {
	originVersion, err := v.NewVersion(tag)
	if err != nil {
		return "", false
	}

	localVersion, err := v.NewVersion(local)
	if err != nil {
		return "", false
	}

	return tag, originVersion.GreaterThan(localVersion)
}
