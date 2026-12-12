package menu

import (
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	bannerHeight    = 16
	travelerSpacing = 15

	logoTop         = 4
	roadSeedRange   = 1000
	roadMinLength   = 8
	roadLengthRange = 30
	frameInterval   = 100 * time.Millisecond
	narrowWidth     = 60
)

type bannerTick time.Time

type road struct {
	start, length, limit int
	isGrowing            bool
}
type traveler struct {
	row, x, direction int
	color             string
}
type Banner struct {
	width     int
	roads     [4]road
	travelers [3]traveler
}

func NewBanner() *Banner {
	b := &Banner{}
	for i := range b.roads {
		b.roads[i] = road{start: rand.Intn(roadSeedRange), limit: roadMinLength + rand.Intn(roadLengthRange), isGrowing: true}
	}

	for i := range b.travelers {
		b.travelers[i] = traveler{row: i, x: -i * travelerSpacing, direction: 1, color: []string{"212", "78", "221"}[i]}
	}

	return b
}

func bannerClock() tea.Cmd {
	return tea.Tick(frameInterval, func(t time.Time) tea.Msg { return bannerTick(t) })
}
func (b *Banner) Init() tea.Cmd { return bannerClock() }
func (b *Banner) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		b.width = msg.Width
	case bannerTick:
		b.advanceRoads()
		b.advanceTravelers()

		return b, bannerClock()
	}

	return b, nil
}
func (b *Banner) View() string {
	if b.width <= 0 {
		return ""
	}

	logo := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Render(wordmarkStyle.Render(wordmark))
	if b.width < narrowWidth {
		return logo
	}

	lines := strings.Split(logo, "\n")
	rows := make([]string, bannerHeight)

	for y := range rows {
		switch {
		case y >= logoTop && y < logoTop+len(lines):
			rows[y] = lipgloss.PlaceHorizontal(b.width, lipgloss.Center, lines[y-logoTop])
		case y < 2 || y >= bannerHeight-2:
			roadIndex := y
			if y >= bannerHeight-2 {
				roadIndex = y - bannerHeight + len(b.roads)
			}

			rows[y] = b.renderRoad(roadIndex)
		default:
			rows[y] = strings.Repeat(" ", b.width)
		}
	}

	return strings.Join(rows, "\n")
}

func (b *Banner) advanceRoads() {
	for i := range b.roads {
		r := &b.roads[i]
		if r.isGrowing {
			r.length++
			if r.length >= r.limit {
				r.isGrowing = false
			}
		} else {
			r.length--
			if r.length <= 0 {
				r.isGrowing = true
				r.start = rand.Intn(roadSeedRange)
				r.limit = roadMinLength + rand.Intn(roadLengthRange)
			}
		}
	}
}

func (b *Banner) advanceTravelers() {
	for i := range b.travelers {
		t := &b.travelers[i]

		t.x += t.direction

		if b.width > 0 && (t.x >= b.width || (t.direction < 0 && t.x < 0)) {
			t.row = rand.Intn(len(b.roads))
			t.direction = 1
			t.x = 0

			if rand.Intn(len([]bool{true, false})) == 0 {
				t.direction = -1
				t.x = b.width - 1
			}
		}
	}
}

func (b *Banner) renderRoad(roadIndex int) string {
	roadStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("60"))
	cells := make([]rune, b.width)

	for i := range cells {
		cells[i] = ' '
	}

	r := b.roads[roadIndex]
	start := r.start % b.width

	for x := start; x < min(b.width, start+r.length); x++ {
		cells[x] = '─'
	}

	var line strings.Builder

	for x, cell := range cells {
		color := b.travelerColor(roadIndex, x)
		if color != "" {
			line.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render("●"))
		} else {
			line.WriteString(roadStyle.Render(string(cell)))
		}
	}

	return line.String()
}

func (b *Banner) travelerColor(row, x int) string {
	for _, t := range b.travelers {
		if t.row == row && t.x == x {
			return t.color
		}
	}

	return ""
}
