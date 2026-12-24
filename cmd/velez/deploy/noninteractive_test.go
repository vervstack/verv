package deploy

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.vervstack.ru/verv/internal/processor"
)

func TestPickNonInteractiveVersion(t *testing.T) {
	t.Parallel()

	v, err := pickNonInteractiveVersion([]string{"v1.2.3", "v1.2.2"})
	require.NoError(t, err)
	require.Equal(t, "v1.2.3", v)

	_, err = pickNonInteractiveVersion(nil)
	require.ErrorIs(t, err, errVersionRequired)
}

func TestDeployVelezCommandHasVersionFlag(t *testing.T) {
	t.Parallel()

	cmd := NewCommand(processor.Processor{})
	flag := cmd.Flags().Lookup(VersionFlag)
	require.NotNil(t, flag)
	require.Equal(t, "", flag.DefValue)
}
