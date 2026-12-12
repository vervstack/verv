package menu

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/require"
)

func finishBanner(b *Banner) tea.Cmd {
	var cmd tea.Cmd

	for b.current < b.count {
		_, cmd = b.Update(bannerTick(time.Time{}))
	}

	return cmd
}

func TestBannerDeterministicAndStops(t *testing.T) {
	t.Parallel()

	a := NewBanner(0, 0)
	b := NewBanner(0, 0)
	size := tea.WindowSizeMsg{Width: 100}
	a.Update(size)
	b.Update(size)
	require.NotNil(t, a.Init())

	for a.current < a.count {
		require.Equal(t, a.View(), b.View())
		a.Update(bannerTick(time.Time{}))
		b.Update(bannerTick(time.Time{}))
	}

	require.Equal(t, a.View(), b.View())
	require.Nil(t, a.Init())

	view := a.View()
	_, cmd := a.Update(bannerTick(time.Time{}))
	require.Nil(t, cmd)
	require.Equal(t, view, a.View())

	size.Width = 80
	a.Update(size)
	require.Equal(t, objectCount, a.current)
}

func TestBannerProgress(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		done, total, count int
		hasFence           bool
	}{
		{0, 10, 0, false}, {8, 10, 8, false}, {9, 10, 9, true}, {0, 0, 10, true},
	} {
		b := newBannerWithSeed(tc.done, tc.total, 42)
		b.Update(tea.WindowSizeMsg{Width: 100})
		require.Nil(t, finishBanner(b))
		require.Equal(t, tc.count, b.current)
		require.Equal(t, tc.hasFence, strings.Contains(strings.Split(b.View(), "\n")[1], "═"))
	}
}

func TestBannerFrameAndLogo(t *testing.T) {
	t.Parallel()

	b := NewBanner(0, 0)
	b.Update(tea.WindowSizeMsg{Width: 80})

	lines := strings.Split(b.View(), "\n")
	require.Len(t, lines, bannerHeight)

	for _, line := range lines {
		require.Equal(t, 80, lipgloss.Width(line))
	}

	require.True(t, strings.HasPrefix(lines[0], "╭"))
	require.True(t, strings.HasSuffix(lines[0], "╮"))
	require.Equal(t, wordmarkStyle.Render(wordmark), b.logo)
	require.NotContains(t, b.logo, "╭")

	logoY := 1 + (bannerHeight-2-b.logoHeight)/2
	logoX := 1 + (80-2-b.logoWidth)/2

	for i, line := range b.logoLines {
		index := strings.Index(lines[logoY+i], line)
		require.NotEqual(t, -1, index)
		require.Equal(t, logoX, lipgloss.Width(lines[logoY+i][:index]))
	}

	b.Update(tea.WindowSizeMsg{Width: 40})
	require.Equal(t, b.logo, b.View())
}
