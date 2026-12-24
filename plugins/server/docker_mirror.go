package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.redsock.ru/rerrors"
)

const DefaultDockerMirror = "https://cr-mirror.vervstack.ru"
const dockerHubProbeTimeout = 5 * time.Second

var dockerDaemonJSONPath = "/etc/docker/daemon.json"
var dockerHubProbeURL = "https://registry-1.docker.io/v2/"
var reloadDockerDaemonFn = reloadDockerDaemon

// NormalizeDockerMirror validates and normalizes a Docker registry mirror URL.
//
//nolint:cyclop
func NormalizeDockerMirror(value string) (string, error) {
	value = strings.TrimSpace(value)
	if !strings.Contains(value, "://") && value != "" {
		value = "https://" + value
	}

	u, err := url.Parse(value)
	if err != nil {
		return "", rerrors.Wrap(errInvalidDockerMirror)
	}

	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(value, "#") {
		return "", rerrors.Wrap(errInvalidDockerMirror)
	}

	return strings.TrimRight(u.String(), "/"), nil
}

// IsDockerHubReachable probes the registry using a fresh, bounded context.
func IsDockerHubReachable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), dockerHubProbeTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dockerHubProbeURL, nil)
	if err != nil {
		return false
	}

	client := &http.Client{CheckRedirect: stopDockerHubRedirect}

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()

	return resp.StatusCode >= 200 && resp.StatusCode < 400 || resp.StatusCode == http.StatusUnauthorized
}

func stopDockerHubRedirect(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }

func isDockerMirrorSetUp(_ context.Context, opts Options) bool {
	if opts.DockerMirror == "" {
		return true
	}

	data, err := os.ReadFile(dockerDaemonJSONPath)
	if err != nil {
		return false
	}

	var cfg struct {
		Mirrors []string `json:"registry-mirrors"` //nolint:tagliatelle // docker key
	}

	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return false
	}

	for _, mirror := range cfg.Mirrors {
		if mirror == opts.DockerMirror {
			return true
		}
	}

	return false
}

// ConfigureDockerMirror merges the mirror into Docker's configuration and reloads Docker.
//
//nolint:cyclop
func ConfigureDockerMirror(ctx context.Context, opts Options) (string, error) {
	if opts.DockerMirror == "" {
		return "Docker registry mirror skipped", nil
	}

	mirror, err := NormalizeDockerMirror(opts.DockerMirror)
	if err != nil {
		return "", rerrors.Wrap(err)
	}

	err = os.MkdirAll(filepath.Dir(dockerDaemonJSONPath), 0o755)
	if err != nil {
		return "", rerrors.Wrap(err, "error creating docker config directory")
	}

	original, err := os.ReadFile(dockerDaemonJSONPath)
	exists := err == nil

	if err != nil && !os.IsNotExist(err) {
		return "", rerrors.Wrap(err, "error reading docker configuration")
	}

	cfg := map[string]any{}
	if len(strings.TrimSpace(string(original))) > 0 {
		err = json.Unmarshal(original, &cfg)
		if err != nil || cfg == nil {
			if err == nil {
				err = errInvalidDockerMirror
			}

			return "", rerrors.Wrap(err, "error parsing docker configuration")
		}
	}

	cfg["registry-mirrors"] = []string{mirror}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", rerrors.Wrap(err, "error encoding docker configuration")
	}

	if exists {
		err = os.WriteFile(dockerDaemonJSONPath+".bak", original, 0o644)
		if err != nil {
			return "", rerrors.Wrap(err, "error backing up docker configuration")
		}
	}

	err = writeDockerConfig(append(data, '\n'))
	if err != nil {
		return "", rerrors.Wrap(err, "error writing docker configuration")
	}

	err = reloadDockerDaemonFn(ctx)
	if err != nil {
		return "", rerrors.Wrap(err, "error reloading docker")
	}

	return "Docker registry mirror configured: " + mirror, nil
}

func writeDockerConfig(data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(dockerDaemonJSONPath), ".daemon-*.tmp")
	if err != nil {
		return rerrors.Wrap(err)
	}
	defer func() { _ = os.Remove(file.Name()) }()
	defer func() { _ = file.Close() }()

	err = file.Chmod(0o644)
	if err != nil {
		return rerrors.Wrap(err)
	}

	_, err = file.Write(data)
	if err != nil {
		return rerrors.Wrap(err)
	}

	err = file.Sync()
	if err != nil {
		return rerrors.Wrap(err)
	}

	err = file.Close()
	if err != nil {
		return rerrors.Wrap(err)
	}

	err = os.Rename(file.Name(), dockerDaemonJSONPath)
	if err != nil {
		return rerrors.Wrap(err)
	}

	return nil
}

func reloadDockerDaemon(_ context.Context) error {
	err := run("systemctl", "reload", "docker")
	if err != nil {
		err = run("systemctl", "restart", "docker")
		if err != nil {
			return rerrors.Wrap(err)
		}
	}

	return nil
}
