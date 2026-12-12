package menu

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/require"
)

func TestBannerResizeAndAnimation(t *testing.T) {
	t.Parallel()

	b := NewBanner()
	require.Empty(t, b.View())

	size := tea.WindowSizeMsg{Width: 80, Height: 24}
	b.Update(size)
	require.Equal(t, bannerHeight, lipgloss.Height(b.View()))

	for line := range strings.SplitSeq(b.View(), "\n") {
		require.Equal(t, 80, lipgloss.Width(line))
	}

	for line := range strings.SplitSeq(wordmark, "\n") {
		require.Contains(t, b.View(), strings.TrimSpace(line))
	}

	tick := bannerTick(time.Now())
	b.Update(tick)

	first := b.View()
	b.Update(tick)
	require.NotEqual(t, first, b.View())

	size.Width = 100
	b.Update(size)
	require.Equal(t, 100, lipgloss.Width(b.View()))
}

func TestBannerNarrowIsStatic(t *testing.T) {
	t.Parallel()

	b := NewBanner()
	size := tea.WindowSizeMsg{Width: 40}
	b.Update(size)

	view := b.View()
	require.Contains(t, view, "╭")
	require.Contains(t, view, "╰")
	require.Contains(t, view, "██╗")

	tick := bannerTick(time.Now())
	b.Update(tick)
	require.Equal(t, view, b.View())
}
