package server

import (
	"context"
)

type ubuntuDistro struct{}

func newUbuntuDistro() *ubuntuDistro {
	return &ubuntuDistro{}
}

func (u *ubuntuDistro) SudoGroupName() string {
	return sudoGroup
}

func (u *ubuntuDistro) AreBasePackagesInstalled(ctx context.Context, opts Options) bool {
	return areBasePackagesInstalledUbuntu(ctx, opts)
}

func (u *ubuntuDistro) InstallBasePackages(ctx context.Context, opts Options) (string, error) {
	return installBasePackagesUbuntu(ctx, opts)
}

func (u *ubuntuDistro) IsVimSetUp(ctx context.Context, opts Options) bool {
	return isVimSetUpUbuntu(ctx, opts)
}

func (u *ubuntuDistro) InstallVim(ctx context.Context, opts Options) (string, error) {
	return installVimUbuntu(ctx, opts)
}

func (u *ubuntuDistro) IsDockerInstalled(ctx context.Context, opts Options) bool {
	return isDockerInstalledUbuntu(ctx, opts)
}

func (u *ubuntuDistro) InstallDocker(ctx context.Context, opts Options) (string, error) {
	return installDockerUbuntu(ctx, opts)
}

func (u *ubuntuDistro) EnsureUser(ctx context.Context, opts Options) (string, error) {
	return ensureUserUbuntu(ctx, opts)
}

func (u *ubuntuDistro) AddUserToGroups(ctx context.Context, opts Options) (string, error) {
	return addUserToGroupsUbuntu(ctx, opts)
}

func (u *ubuntuDistro) RestartSsh(_ context.Context) error {
	return run("systemctl", "restart", "ssh")
}

func (u *ubuntuDistro) InstallSysbox(ctx context.Context, opts Options) (string, error) {
	return installSysboxUbuntu(ctx, opts)
}
