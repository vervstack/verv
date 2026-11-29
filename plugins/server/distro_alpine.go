package server

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"go.redsock.ru/rerrors"

	"go.vervstack.ru/verv/internal/cmd"
)

const (
	apkTimeout = 10 * time.Minute
)

var alpineBasePackages = []string{"curl", "sudo", caCertificatesPackage, "gnupg"}

type alpineDistro struct{}

func newAlpineDistro() *alpineDistro {
	return &alpineDistro{}
}

func (a *alpineDistro) SudoGroupName() string {
	return "wheel"
}

func (a *alpineDistro) AreBasePackagesInstalled(_ context.Context, _ Options) bool {
	for _, pkg := range alpineBasePackages {
		if !isApkPackageInstalled(pkg) {
			return false
		}
	}

	return true
}

func (a *alpineDistro) InstallBasePackages(_ context.Context, _ Options) (string, error) {
	err := apk("update")
	if err != nil {
		return "", rerrors.Wrap(err, "error updating package index")
	}

	args := append([]string{"add"}, alpineBasePackages...)

	err = apk(args...)
	if err != nil {
		return "", rerrors.Wrap(err, "error installing base packages")
	}

	return "Base packages installed", nil
}

func (a *alpineDistro) IsVimSetUp(_ context.Context, _ Options) bool {
	if !isApkPackageInstalled(vimPackage) {
		return false
	}

	content, err := os.ReadFile(alpineVimrcPath)
	if err != nil || string(content) != vimrcLocalContent {
		return false
	}

	return true
}

func (a *alpineDistro) InstallVim(_ context.Context, _ Options) (string, error) {
	err := apk("update")
	if err != nil {
		return "", rerrors.Wrap(err, "error updating package index")
	}

	err = apk("add", vimPackage)
	if err != nil {
		return "", rerrors.Wrap(err, "error installing vim")
	}

	err = os.MkdirAll(filepath.Dir(alpineVimrcPath), vimrcDirMode)
	if err != nil {
		return "", rerrors.Wrap(err, "error creating vim config directory")
	}

	err = os.WriteFile(alpineVimrcPath, []byte(vimrcLocalContent), vimrcLocalMode)
	if err != nil {
		return "", rerrors.Wrap(err, "error writing system vimrc")
	}

	return "vim installed", nil
}

func (a *alpineDistro) IsDockerInstalled(_ context.Context, _ Options) bool {
	return cmd.IsInstalled("docker")
}

func (a *alpineDistro) InstallDocker(_ context.Context, _ Options) (string, error) {
	if cmd.IsInstalled("docker") {
		return dockerAlreadyInstalled, nil
	}

	err := apk("update")
	if err != nil {
		return "", rerrors.Wrap(err, "error updating package index")
	}

	err = apk("add", "docker", "docker-cli-compose")
	if err != nil {
		return "", rerrors.Wrap(err, "error installing docker packages")
	}

	err = run("rc-update", "add", "docker", "default")
	if err != nil {
		return "", rerrors.Wrap(err, "error adding docker to default runlevel")
	}

	err = run("rc-service", "docker", "start")
	if err != nil {
		return "", rerrors.Wrap(err, "error starting docker service")
	}

	return "Docker installed", nil
}

func (a *alpineDistro) EnsureUser(_ context.Context, opts Options) (string, error) {
	doneMessage := "User " + opts.UserName + " already existed, password kept"

	if !UserExists(opts.UserName) {
		err := run("adduser", "-D", "-s", "/bin/sh",
			"-h", homeDir(opts.UserName), "-g", opts.UserName, opts.UserName)
		if err != nil {
			return "", rerrors.Wrap(err, "error creating user")
		}

		doneMessage = "User " + opts.UserName + " created"
	}

	if opts.Password == "" {
		return doneMessage, nil
	}

	req := cmd.Request{
		Tool:  "chpasswd",
		Stdin: opts.UserName + ":" + opts.Password + "\n",
	}

	_, err := cmd.Execute(req)
	if err != nil {
		return "", rerrors.Wrap(err, "error setting password")
	}

	return doneMessage, nil
}

func (a *alpineDistro) AddUserToGroups(_ context.Context, opts Options) (string, error) {
	userName := opts.UserName

	err := run("addgroup", userName, dockerGroup)
	if err != nil {
		return "", rerrors.Wrap(err, "error adding user to docker group")
	}

	err = run("addgroup", userName, a.SudoGroupName())
	if err != nil {
		return "", rerrors.Wrap(err, "error adding user to "+a.SudoGroupName()+" group")
	}

	return userName + " added to docker and " + a.SudoGroupName() + " groups", nil
}

func (a *alpineDistro) RestartSsh(_ context.Context) error {
	// On Alpine, OpenSSH service is named sshd in OpenRC
	return run("rc-service", "sshd", "restart")
}

func (a *alpineDistro) InstallSysbox(_ context.Context, _ Options) (string, error) {
	return "", newSkipError("sysbox unsupported on alpine")
}

func isApkPackageInstalled(pkg string) bool {
	req := cmd.Request{Tool: "apk", Args: []string{"info", "-e", pkg}}

	_, err := cmd.Execute(req)

	return err == nil
}

func apk(args ...string) error {
	req := cmd.Request{
		Tool:    "apk",
		Args:    args,
		Timeout: apkTimeout,
	}

	_, err := cmd.Execute(req)
	if err != nil {
		return rerrors.Wrap(err)
	}

	return nil
}
