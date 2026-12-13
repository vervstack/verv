package menu

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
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

func TestFormModelViewFitsTerminal(t *testing.T) {
	t.Parallel()

	for _, height := range []int{1, 5, 12, 20, 30} {
		form := huh.NewForm(huh.NewGroup(huh.NewInput().Title("Name")))
		model := formModel{form: form, banner: NewBanner(0, 0)}
		size := tea.WindowSizeMsg{Width: 40, Height: height}
		updated, _ := model.Update(size)
		model, ok := updated.(formModel)
		require.True(t, ok)
		require.LessOrEqual(t, lipgloss.Height(model.View()), height)
	}
}

func TestBannerFit(t *testing.T) {
	t.Parallel()

	b := NewBanner(0, 0)
	size := tea.WindowSizeMsg{Width: 80}
	b.Update(size)

	framed := b.View()

	for _, budget := range []int{1, 9, 10, 15, 16, 30} {
		b.Fit(budget)

		view := b.View()
		if budget < logoMinHeight {
			require.Empty(t, view)
		} else {
			require.LessOrEqual(t, lipgloss.Height(view), budget)

			if budget < bannerHeight {
				require.Equal(t, b.logo, view)
			} else {
				require.Equal(t, framed, view)
			}
		}
	}

	b.Fit(0)
	require.Equal(t, framed, b.View())

	size.Width = 40
	b.Update(size)
	require.Equal(t, b.logo, b.View())
	b.Fit(9)
	require.Empty(t, b.View())
}

func TestModelsFitBannerOnResize(t *testing.T) {
	t.Parallel()

	for _, height := range []int{12, 20, 25, 30} {
		size := tea.WindowSizeMsg{Width: 80, Height: height}
		form := huh.NewForm(huh.NewGroup(huh.NewInput().Title("Name")))
		model := formModel{form: form, banner: NewBanner(0, 0)}
		model.Update(size)

		bannerRows := 0
		if view := model.banner.View(); view != "" {
			bannerRows = lipgloss.Height(view) + 1
		}

		require.GreaterOrEqual(t, height-bannerRows, minFormRows)

		navForm := huh.NewForm(huh.NewGroup(huh.NewInput().Title("Name")))
		nav := navModel{form: navForm, banner: NewBanner(0, 0), header: "status"}
		nav.Update(size)

		bannerRows = 0
		if view := nav.banner.View(); view != "" {
			bannerRows = lipgloss.Height(view)
		}

		require.GreaterOrEqual(t, height-bannerRows-lipgloss.Height(nav.header)-formSpacing, minFormRows)
	}
}

func TestBannerDeterministicAndStops(t *testing.T) {
	t.Parallel()

	a := newBannerWithSeed(0, 0, 42)
	b := newBannerWithSeed(0, 0, 42)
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
	}{
		{0, 10, 0}, {4, 8, 5}, {8, 10, 8}, {0, 0, 10},
	} {
		b := newBannerWithSeed(tc.done, tc.total, 42)
		b.Update(tea.WindowSizeMsg{Width: 160})
		require.Nil(t, finishBanner(b))
		require.Equal(t, tc.count, b.current)

		for i, object := range b.objects {
			if i < tc.count {
				require.Contains(t, b.View(), object.name)
			} else {
				require.NotContains(t, b.View(), object.name)
			}
		}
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

func TestBannerLayoutAvoidsLogoAndSurvivesResize(t *testing.T) {
	t.Parallel()

	b := newBannerWithSeed(0, 0, 42)
	finishBanner(b)

	objects := b.objects
	for _, width := range []int{60, 80, 160} {
		b.Update(tea.WindowSizeMsg{Width: width})
		require.Equal(t, objects, b.objects)

		interiorWidth := width - borderSize
		logoX := (interiorWidth - b.logoWidth) / 2

		for _, object := range b.objects {
			for y := range bannerHeight - borderSize {
				cells := make([]rune, interiorWidth)
				styles := make([]int, interiorWidth)
				b.paintContainer(cells, styles, object, y, logoX)

				for x := logoX; x < logoX+b.logoWidth; x++ {
					require.Zero(t, cells[x])
				}
			}
		}
	}
}
