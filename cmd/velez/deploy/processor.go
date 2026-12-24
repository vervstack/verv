package deploy

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.redsock.ru/rerrors"

	"go.vervstack.ru/verv/internal/io"
	"go.vervstack.ru/verv/internal/menu"
	"go.vervstack.ru/verv/internal/processor"
	"go.vervstack.ru/verv/plugins/velez"
)

const (
	PortFlag    = "port"
	KeyPathFlag = "key-path"
	VersionFlag = "version"
	DebugFlag   = "debug"

	defaultPort = 53890
)

var (
	errUnsupportedPlatform = rerrors.New("deploy-velez requires linux (use --debug to override)")
	errVersionRequired     = rerrors.New("no Velez version specified and tag list is empty; pass --version <tag>")
)

type velezDeploy struct {
	io io.IO
}

// NewCommand builds the `verv deploy-velez` command. It is hidden from the
// interactive command picker on non-Linux platforms (Hidden only affects
// listing — `verv deploy-velez --debug` still works directly by name), and
// RunE re-checks the platform at runtime since Hidden is fixed at
// construction time and can't see the --debug flag yet.
func NewCommand(basicProc processor.Processor) *cobra.Command {
	proc := velezDeploy{
		io: basicProc.IO,
	}

	c := &cobra.Command{
		Use:   "deploy-velez",
		Short: "Deploys a Velez node on this machine",
		Long:  "Pulls a chosen vervstack/velez image tag and (re)starts it as a Docker container on this machine",

		RunE: proc.run,

		Annotations: map[string]string{
			"verv:emoji":          "🛰️",
			"verv:group":          menu.GroupVelez,
			"verv:requiresDocker": "true",
		},

		Hidden: runtime.GOOS != "linux",

		SilenceErrors: true,
		SilenceUsage:  true,
	}

	c.Flags().String(VersionFlag, "", "specific Velez image tag to deploy (skips Docker Hub tag list and prompt)")
	c.Flags().IntP(PortFlag, "p", defaultPort, "host port to bind the Velez node to")
	c.Flags().String(
		KeyPathFlag,
		velez.DefaultKeyPath,
		"path on this machine to store Velez's keys (default /opt/velez, symlinked from ~/velez)",
	)
	c.Flags().Bool(DebugFlag, false, "allow running outside Linux, for local dev/testing")
	c.Flags().Bool(velez.MountDaemonJSONFlag, false, "bind host /etc/docker/daemon.json into the Velez container")

	return c
}

func (p *velezDeploy) run(cmd *cobra.Command, _ []string) error {
	debug, err := cmd.Flags().GetBool(DebugFlag)
	if err != nil {
		return rerrors.Wrap(err, "error reading debug flag")
	}

	if !platformAllowed(runtime.GOOS, debug) {
		return rerrors.Wrap(errUnsupportedPlatform)
	}

	versionFlag, err := cmd.Flags().GetString(VersionFlag)
	if err != nil {
		return rerrors.Wrap(err, "error reading version flag")
	}

	version, aborted, err := p.resolveVersion(cmd, strings.TrimSpace(versionFlag))
	if err != nil {
		return rerrors.Wrap(err, "error resolving velez version")
	}

	if aborted {
		return nil
	}

	port, aborted, err := p.resolvePort(cmd)
	if err != nil {
		return rerrors.Wrap(err, "error resolving port")
	}

	if aborted {
		return nil
	}

	keyPath, aborted, err := p.resolveKeyPath(cmd)
	if err != nil {
		return rerrors.Wrap(err, "error resolving key path")
	}

	if aborted {
		return nil
	}

	err = velez.PrepareKeyDir(keyPath)
	if err != nil {
		return rerrors.Wrap(err, "error preparing key dir")
	}

	mountDaemonJSON, err := cmd.Flags().GetBool(velez.MountDaemonJSONFlag)
	if err != nil {
		return rerrors.Wrap(err, "error reading mount-daemon-json flag")
	}

	err = velez.Deploy(p.io, version, port, keyPath, mountDaemonJSON)
	if err != nil {
		return rerrors.Wrap(err, "error deploying velez")
	}

	err = velez.LinkInHome(keyPath)
	if err != nil {
		return rerrors.Wrap(err, "error linking key dir into home")
	}

	return nil
}

func (p *velezDeploy) resolveVersion(cmd *cobra.Command, versionFlag string) (string, bool, error) {
	if versionFlag != "" {
		return versionFlag, false, nil
	}

	tags, err := p.fetchTags(cmd.Context())
	if err != nil {
		return "", false, rerrors.Wrap(err)
	}

	if !isStdinTerminal() {
		version, err := pickNonInteractiveVersion(tags)
		if err != nil {
			return "", false, rerrors.Wrap(err)
		}

		return version, false, nil
	}

	return selectVersion(p.io, "Which Velez version would you like to deploy?", tags)
}

func pickNonInteractiveVersion(tags []string) (string, error) {
	if len(tags) == 0 {
		return "", rerrors.Wrap(errVersionRequired)
	}

	return tags[0], nil
}

func isStdinTerminal() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}

	return info.Mode()&os.ModeCharDevice != 0
}

func (p *velezDeploy) fetchTags(ctx context.Context) ([]string, error) {
	spinner := io.NewSpinner(p.io)
	spinner.Start("Fetching latest Velez versions from Docker Hub")

	tags, err := velez.FetchLatestTags(ctx)
	if err != nil {
		spinner.Stop(false, "Fetching latest Velez versions — failed")

		return nil, rerrors.Wrap(err)
	}

	spinner.StopInfo(fmt.Sprintf("Found %d Velez version(s)", len(tags)))

	return tags, nil
}

func (p *velezDeploy) resolvePort(cmd *cobra.Command) (port int, aborted bool, err error) {
	port, err = cmd.Flags().GetInt(PortFlag)
	if err != nil {
		return 0, false, rerrors.Wrap(err, "error reading port flag")
	}

	if cmd.Flags().Changed(PortFlag) || !isStdinTerminal() {
		return port, false, nil
	}

	portStr, aborted, err := promptWithDefault(p.io, "Host port for the Velez node", strconv.Itoa(port))
	if err != nil {
		return 0, false, rerrors.Wrap(err, "error prompting for port")
	}

	if aborted {
		return 0, true, nil
	}

	port, err = strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil {
		return 0, false, rerrors.Wrap(err, "error parsing port")
	}

	return port, false, nil
}

func (p *velezDeploy) resolveKeyPath(cmd *cobra.Command) (keyPath string, aborted bool, err error) {
	keyPath, err = cmd.Flags().GetString(KeyPathFlag)
	if err != nil {
		return "", false, rerrors.Wrap(err, "error reading key-path flag")
	}

	if !cmd.Flags().Changed(KeyPathFlag) && isStdinTerminal() {
		keyPath, aborted, err = promptWithDefault(p.io, "Path to store Velez's keys", keyPath)
		if err != nil {
			return "", false, rerrors.Wrap(err, "error prompting for key path")
		}

		if aborted {
			return "", true, nil
		}
	}

	keyPath, err = expandKeyPath(keyPath)
	if err != nil {
		return "", false, rerrors.Wrap(err, "error expanding key path")
	}

	return keyPath, false, nil
}
