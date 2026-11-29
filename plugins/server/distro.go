package server

import (
	"context"
	"os"
	"strings"

	"go.redsock.ru/rerrors"
)

const (
	ubuntuId = "ubuntu"
	alpineId = "alpine"
)

// PackageDistro handles package management operations for server setup.
type PackageDistro interface {
	AreBasePackagesInstalled(ctx context.Context, opts Options) bool
	InstallBasePackages(ctx context.Context, opts Options) (string, error)
}

// Distro defines per-distribution operations for server setup.
type Distro interface {
	PackageDistro

	SudoGroupName() string

	IsVimSetUp(ctx context.Context, opts Options) bool
	InstallVim(ctx context.Context, opts Options) (string, error)

	IsDockerInstalled(ctx context.Context, opts Options) bool
	InstallDocker(ctx context.Context, opts Options) (string, error)

	EnsureUser(ctx context.Context, opts Options) (string, error)
	AddUserToGroups(ctx context.Context, opts Options) (string, error)

	RestartSsh(ctx context.Context) error

	InstallSysbox(ctx context.Context, opts Options) (string, error)
}

// detectDistro detects the Linux distribution from /etc/os-release.
func detectDistro() (Distro, error) {
	content, err := os.ReadFile(osReleasePath)
	if err != nil {
		return nil, rerrors.Wrap(err, "error reading os-release")
	}

	return parseDistro(string(content))
}

// parseDistro extracts the distro ID from os-release content and instantiates the matching Distro.
func parseDistro(content string) (Distro, error) {
	id, _ := parseOsRelease(content)

	switch strings.ToLower(id) {
	case ubuntuId:
		return newUbuntuDistro(), nil
	case alpineId:
		return newAlpineDistro(), nil
	default:
		return nil, rerrors.Wrap(errUnsupportedOs)
	}
}

// defaultDistro returns the fallback distro when options.Distro is nil (e.g. In unit tests or Progress).
func defaultDistro(opts Options) Distro {
	if opts.Distro != nil {
		return opts.Distro
	}

	d, err := detectDistro()
	if err != nil {
		return newUbuntuDistro()
	}

	return d
}
