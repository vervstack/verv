package setup

import (
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"go.redsock.ru/rerrors"

	"go.vervstack.ru/verv/internal/io/colors"
	"go.vervstack.ru/verv/internal/menu"
	"go.vervstack.ru/verv/plugins/server"
)

type mirrorDecision struct {
	mirror string
	prompt bool
}

func decideDockerMirror(explicit bool, value string, reachable, terminal, assumeYes bool) (mirrorDecision, error) {
	if explicit {
		if strings.TrimSpace(value) == "" || strings.EqualFold(strings.TrimSpace(value), "none") {
			return mirrorDecision{}, nil
		}

		normalized, err := server.NormalizeDockerMirror(value)
		if err != nil {
			return mirrorDecision{}, rerrors.Wrap(err)
		}

		return mirrorDecision{mirror: normalized}, nil
	}

	if reachable {
		return mirrorDecision{}, nil
	}

	if terminal && !assumeYes {
		return mirrorDecision{prompt: true}, nil
	}

	return mirrorDecision{mirror: server.DefaultDockerMirror}, nil
}

//nolint:cyclop
func (p *serverSetup) resolveDockerMirror(cmd *cobra.Command, opts server.Options) (server.Options, bool, error) {
	flag, err := cmd.Flags().GetString(DockerMirrorFlag)
	if err != nil {
		return opts, false, rerrors.Wrap(err, "error reading docker-mirror flag")
	}

	env := os.Getenv(dockerMirrorEnv)
	explicit := cmd.Flags().Changed(DockerMirrorFlag) || env != ""
	value := resolveValue(cmd.Flags().Changed(DockerMirrorFlag), flag, env)
	reachable := true

	if !explicit {
		reachable = server.IsDockerHubReachable()
	}

	decision, err := decideDockerMirror(explicit, value, reachable, isStdinTerminal(), os.Getenv(assumeYesEnv) == "1")
	if err != nil {
		return opts, false, rerrors.Wrap(err)
	}

	if !explicit && !reachable {
		p.io.PrintlnColored(colors.ColorYellow, "⚠ Docker Hub is unreachable")

		if !decision.prompt {
			p.io.PrintlnColored(colors.ColorYellow, "Using "+server.DefaultDockerMirror+
				" because Docker Hub is unreachable; override with --docker-mirror or DOCKER_MIRROR (none to opt out)")
		}
	}

	if decision.prompt {
		var promptAborted bool
		decision.mirror, promptAborted, err = promptDockerMirror()
		if err != nil {
			return opts, false, rerrors.Wrap(err)
		}

		if promptAborted {
			return opts, true, nil
		}
	}

	opts.DockerMirror = decision.mirror

	return opts, false, nil
}

func promptDockerMirror() (string, bool, error) {
	mirror := server.DefaultDockerMirror
	input := huh.NewInput().Title("Docker Hub unreachable — registry mirror URL").
		Description("Press Enter to use default mirror, or type your own CR mirror URL (or 'none' to skip)").
		Value(&mirror).Validate(validateDockerMirrorInput)
	form := huh.NewForm(huh.NewGroup(input)).WithShowHelp(false)
	err := menu.RunForm(form, 0, 0)

	if form.State == huh.StateAborted {
		return "", true, nil
	}

	if err != nil {
		return "", false, rerrors.Wrap(err, "error running docker mirror prompt")
	}

	if strings.TrimSpace(mirror) == "" {
		mirror = server.DefaultDockerMirror
	}

	decision, err := decideDockerMirror(true, mirror, false, true, false)
	if err != nil {
		return "", false, rerrors.Wrap(err)
	}

	return decision.mirror, false, nil
}

func validateDockerMirrorInput(value string) error {
	if strings.TrimSpace(value) == "" || strings.EqualFold(strings.TrimSpace(value), "none") {
		return nil
	}

	_, err := server.NormalizeDockerMirror(value)
	if err != nil {
		return rerrors.Wrap(err)
	}

	return nil
}
