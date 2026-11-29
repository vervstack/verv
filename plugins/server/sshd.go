package server

import (
	"context"
	"os"
	"strings"

	"go.redsock.ru/rerrors"
)

const (
	sshdConfigPath = "/etc/ssh/sshd_config"
	sshdConfigMode = 0o644
)

func isSshdSetUp(_ context.Context, _ Options) bool {
	content, err := os.ReadFile(sshdConfigPath)
	if err != nil {
		return false
	}

	return isPubkeyAuthEnabled(string(content))
}

func isPubkeyAuthEnabled(content string) bool {
	return !strings.Contains(content, "#PubkeyAuthentication yes")
}

func enablePubkeyAuthInSshd(ctx context.Context, opts Options) (string, error) {
	content, err := os.ReadFile(sshdConfigPath)
	if err != nil {
		return "", rerrors.Wrap(err, "error reading sshd config")
	}

	updated := enablePubkeyAuth(string(content))

	err = os.WriteFile(sshdConfigPath, []byte(updated), sshdConfigMode)
	if err != nil {
		return "", rerrors.Wrap(err, "error writing sshd config")
	}

	err = defaultDistro(opts).RestartSsh(ctx)
	if err != nil {
		return "", rerrors.Wrap(err, "error restarting ssh")
	}

	return "SSH set up", nil
}

func enablePubkeyAuth(content string) string {
	return strings.ReplaceAll(content, "#PubkeyAuthentication yes", "PubkeyAuthentication yes")
}
