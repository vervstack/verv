package go_actions

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTidyProxyEnv(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		goproxy     string
		vervGoproxy string
		initial     []string
		fallback    []string
	}{
		{name: "defaults", fallback: []string{"GOPROXY=https://goproxy.io"}},
		{name: "explicit Go proxy", goproxy: "direct"},
		{name: "Verv proxy", vervGoproxy: "https://mirror.example", initial: []string{"GOPROXY=https://mirror.example"}},
		{name: "Verv proxy overrides Go proxy", goproxy: "direct", vervGoproxy: "https://mirror.example",
			initial: []string{"GOPROXY=https://mirror.example"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.initial, tidyInitialEnv(tc.vervGoproxy))
			require.Equal(t, tc.fallback, tidyFallbackEnv(tc.goproxy, tc.vervGoproxy))
		})
	}
}
