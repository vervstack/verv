package setup

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.vervstack.ru/verv/plugins/server"
)

func Test_DecideDockerMirror(t *testing.T) {
	cases := []struct {
		name, value, want                                         string
		explicit, reachable, terminal, assumeYes, prompt, invalid bool
	}{
		{name: "explicit url", value: "mirror.example/", want: "https://mirror.example", explicit: true, reachable: true},
		{name: "explicit none", value: "NoNe", explicit: true},
		{name: "explicit empty flag", explicit: true},
		{name: "reachable", reachable: true},
		{name: "unreachable noninteractive", want: server.DefaultDockerMirror},
		{name: "unreachable assume yes", terminal: true, assumeYes: true, want: server.DefaultDockerMirror},
		{name: "unreachable interactive", terminal: true, prompt: true},
		{name: "invalid", value: "ftp://example.com", explicit: true, invalid: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decideDockerMirror(tc.explicit, tc.value, tc.reachable, tc.terminal, tc.assumeYes)
			if tc.invalid {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got.mirror)
			require.Equal(t, tc.prompt, got.prompt)
		})
	}
}
