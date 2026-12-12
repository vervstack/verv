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

	lines := strings.Split(b.View(), "\n")
	require.True(t, strings.HasPrefix(lines[0], "╭"))
	require.True(t, strings.HasSuffix(lines[0], "╮"))
	require.True(t, strings.HasPrefix(lines[len(lines)-1], "╰"))
	require.True(t, strings.HasSuffix(lines[len(lines)-1], "╯"))

	for _, line := range lines {
		require.Equal(t, 80, lipgloss.Width(line))
	}

	logoY := 1 + (bannerHeight-2-b.logoHeight)/2
	logoX := 1 + (80-2-b.logoWidth)/2

	for i, line := range b.logoLines {
		index := strings.Index(lines[logoY+i], line)
		require.NotEqual(t, -1, index)
		require.Equal(t, logoX, lipgloss.Width(lines[logoY+i][:index]))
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

func TestBannerBuildsAndHoldsBeforeReset(t *testing.T) {
	t.Parallel()

	b := NewBanner()
	size := tea.WindowSizeMsg{Width: 80}
	b.Update(size)

	tick := bannerTick(time.Now())

	for range bannerHeight {
		previous := make([]int, len(b.buildings))
		for i, building := range b.buildings {
			previous[i] = building.height
		}

		b.Update(tick)

		for i, building := range b.buildings {
			require.GreaterOrEqual(t, building.height, previous[i])
			require.LessOrEqual(t, building.height, building.target)
		}
	}

	view := b.View()
	for range holdTicks - b.hold - 1 {
		b.Update(tick)
		require.Equal(t, view, b.View())
	}

	b.Update(tick)

	for _, building := range b.buildings {
		require.Zero(t, building.height)
	}
}
