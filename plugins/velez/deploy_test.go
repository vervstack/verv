package velez

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_containerRunArgs_DaemonJSONMount(t *testing.T) {
	without := containerRunArgs("vervstack/velez:v1", 53890, "/opt/velez", false)
	require.NotContains(t, without, daemonJSONMount)
	require.Equal(t, "vervstack/velez:v1", without[len(without)-1])

	withMount := containerRunArgs("vervstack/velez:v1", 53890, "/opt/velez", true)
	require.Contains(t, withMount, daemonJSONMount)
	require.Equal(t, "vervstack/velez:v1", withMount[len(withMount)-1])
}

func Test_parseInspect_DetectsDaemonJSONMount(t *testing.T) {
	withMount := `[{
  "Config": {"Image": "vervstack/velez:v1"},
  "HostConfig": {"PortBindings": {"53890/tcp": [{"HostPort": "8080"}]}},
  "Mounts": [
    {"Source": "/home/user/velez", "Destination": "/tmp/velez"},
    {"Source": "/etc/docker/daemon.json", "Destination": "/etc/docker/daemon.json"}
  ]
}]`

	got, err := parseInspect(withMount)
	require.NoError(t, err)
	require.True(t, got.MountDaemonJSON)

	base, err := parseInspect(inspectOutput)
	require.NoError(t, err)
	require.False(t, base.MountDaemonJSON)
}
