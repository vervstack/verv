package menu

import (
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	bannerHeight       = 16
	frameInterval      = 100 * time.Millisecond
	narrowWidth        = 60
	holdTicks          = 10
	borderSize         = 2
	buildingMinWidth   = 4
	buildingWidthRange = 5
	bodyStyleCount     = 2
	buildingMinHeight  = 3
)

type bannerTick time.Time

type building struct {
	start, width, height, target int
	style                        int
}

type Banner struct {
	width      int
	buildings  []building
	hold       int
	logo       string
	logoLines  []string
	logoWidth  int
	logoHeight int
	styles     [3]lipgloss.Style
	frame      lipgloss.Style
}

func NewBanner() *Banner {
	logoStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder())
	logo := logoStyle.Render(wordmarkStyle.Render(wordmark))

	return &Banner{
		logo:       logo,
		logoLines:  strings.Split(logo, "\n"),
		logoWidth:  lipgloss.Width(logo),
		logoHeight: lipgloss.Height(logo),
		styles: [3]lipgloss.Style{
			lipgloss.NewStyle().Foreground(lipgloss.Color("60")),
			lipgloss.NewStyle().Foreground(lipgloss.Color("62")),
			lipgloss.NewStyle().Foreground(lipgloss.Color("221")),
		},
		frame: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()),
	}
}

func bannerClock() tea.Cmd {
	return tea.Tick(frameInterval, func(t time.Time) tea.Msg { return bannerTick(t) })
}

func (b *Banner) Init() tea.Cmd { return bannerClock() }

func (b *Banner) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if b.width != msg.Width {
			b.width = msg.Width
			b.resetCity()
		}
	case bannerTick:
		b.advanceCity()

		return b, bannerClock()
	}

	return b, nil
}

func (b *Banner) View() string {
	if b.width <= 0 {
		return ""
	}

	if b.width < narrowWidth {
		return b.logo
	}

	width := b.width - borderSize
	height := bannerHeight - borderSize
	logoX := (width - b.logoWidth) / borderSize
	logoY := (height - b.logoHeight) / borderSize
	rows := make([]string, height)

	for y := range rows {
		rows[y] = b.renderRow(y, width, height, logoX, logoY)
	}

	return b.frame.Render(strings.Join(rows, "\n"))
}

func (b *Banner) resetCity() {
	b.buildings = nil
	b.hold = 0

	for x := 0; x < b.width-2; {
		width := min(buildingMinWidth+rand.Intn(buildingWidthRange), b.width-2-x)
		house := building{
			start: x, width: width, target: buildingMinHeight + rand.Intn(bannerHeight-buildingMinWidth),
			style: rand.Intn(bodyStyleCount),
		}

		b.buildings = append(b.buildings, house)

		x += width + 1
	}
}

func (b *Banner) advanceCity() {
	if len(b.buildings) == 0 {
		return
	}

	isComplete := true

	for i := range b.buildings {
		building := &b.buildings[i]
		if building.height < building.target {
			building.height++

			isComplete = false
		}
	}

	if isComplete {
		b.hold++
		if b.hold >= holdTicks {
			b.resetCity()
		}
	}
}

func (b *Banner) renderRow(y, width, height, logoX, logoY int) string {
	cells := make([]rune, width)
	styles := make([]int, width)

	for x := range cells {
		cells[x] = ' '
		styles[x] = -1
	}

	b.paintRow(cells, styles, y, height, logoX, logoY)

	return b.renderSegments(cells, styles, y, logoX, logoY)
}

func (b *Banner) paintRow(cells []rune, styles []int, y, height, logoX, logoY int) {
	for _, building := range b.buildings {
		if y < height-building.height {
			continue
		}

		for x := building.start; x < building.start+building.width; x++ {
			if b.isLogoCell(x, y, logoX, logoY) {
				continue
			}

			cells[x] = '▓'
			styles[x] = building.style

			if (x-building.start)%4 == 2 && (height-y)%3 == 2 {
				cells[x] = '░'
				styles[x] = 2
			}
		}
	}
}

func (b *Banner) renderSegments(cells []rune, styles []int, y, logoX, logoY int) string {
	width := len(cells)

	var row strings.Builder

	for x := 0; x < width; {
		if x == logoX && b.isLogoCell(x, y, logoX, logoY) {
			row.WriteString(b.logoLines[y-logoY])

			x += b.logoWidth

			continue
		}

		end := x + 1
		for end < width && styles[end] == styles[x] && (end != logoX || !b.isLogoCell(end, y, logoX, logoY)) {
			end++
		}

		segment := string(cells[x:end])
		if styles[x] >= 0 {
			segment = b.styles[styles[x]].Render(segment)
		}

		row.WriteString(segment)

		x = end
	}

	return row.String()
}

func (b *Banner) isLogoCell(x, y, logoX, logoY int) bool {
	return y >= logoY && y < logoY+b.logoHeight && x >= logoX && x < logoX+b.logoWidth
}
