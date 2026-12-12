package menu

import (
	"hash/fnv"
	"math/rand"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	bannerHeight  = 16
	frameInterval = 100 * time.Millisecond
	narrowWidth   = 60
	borderSize    = 2
	objectCount   = 10
)

type bannerTick time.Time

type villageCell struct {
	x, y, style, phase int
	char               rune
}

type villageObject struct {
	cells  []villageCell
	phases int
}

type Banner struct {
	width                 int
	objects               [objectCount]villageObject
	grass                 []villageCell
	count, current, phase int
	logo                  string
	logoLines             []string
	logoWidth, logoHeight int
	styles                [10]lipgloss.Style
	frame                 lipgloss.Style
}

func NewBanner(setupDone, setupTotal int) *Banner {
	var seed uint64

	host, err := os.Hostname()
	if err == nil {
		hash := fnv.New64a()

		_, _ = hash.Write([]byte(strings.TrimSpace(host)))
		seed = hash.Sum64()
	}

	return newBannerWithSeed(setupDone, setupTotal, seed)
}

func newBannerWithSeed(setupDone, setupTotal int, seed uint64) *Banner {
	logo := wordmarkStyle.Render(wordmark)
	b := &Banner{
		count: min(max(setupDone, 0), objectCount),
		logo:  logo, logoLines: strings.Split(logo, "\n"),
		logoWidth: lipgloss.Width(logo), logoHeight: lipgloss.Height(logo),
		frame: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()),
	}

	if setupTotal == 0 {
		b.count = objectCount
	}

	colors := [10]string{"28", "34", "70", "94", "130", "136", "220", "39", "255", "220"}
	for i, color := range colors {
		b.styles[i] = lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	}

	b.makeVillage(rand.New(rand.NewSource(int64(seed))))

	return b
}

func bannerClock() tea.Cmd {
	return tea.Tick(frameInterval, func(t time.Time) tea.Msg { return bannerTick(t) })
}

func (b *Banner) Init() tea.Cmd {
	if b.current >= b.count {
		return nil
	}

	return bannerClock()
}

func (b *Banner) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		b.width = msg.Width
	case bannerTick:
		if b.current >= b.count {
			return b, nil
		}

		b.phase++
		if b.phase >= b.objects[b.current].phases {
			b.current++

			b.phase = 0
		}

		if b.current < b.count {
			return b, bannerClock()
		}
	}

	return b, nil
}

//nolint:mnd // Centering uses two frame edges.
func (b *Banner) View() string {
	if b.width <= 0 {
		return ""
	}

	if b.width < narrowWidth {
		return b.logo
	}

	width := b.width - borderSize
	height := bannerHeight - borderSize
	logoX := (width - b.logoWidth) / 2
	logoY := (height - b.logoHeight) / 2
	rows := make([]string, height)

	for y := range rows {
		cells := make([]rune, width)
		styles := make([]int, width)

		for x := range cells {
			cells[x] = ' '
			styles[x] = -1
		}

		b.paintCells(cells, styles, b.grass, y, width, 1)

		for i := 0; i < b.count && i <= b.current; i++ {
			phase := b.objects[i].phases
			if i == b.current {
				phase = b.phase
			}

			b.paintCells(cells, styles, b.objects[i].cells, y, width, phase)
		}

		rows[y] = b.renderSegments(cells, styles, y, logoX, logoY)
	}

	return b.frame.Render(strings.Join(rows, "\n"))
}

//nolint:mnd,gocognit,cyclop,funlen // Scene coordinates and sprite phases are fixed artwork.
func (b *Banner) makeVillage(r *rand.Rand) {
	for range 85 {
		b.grass = append(b.grass, villageCell{x: 20 + r.Intn(960), y: 1 + r.Intn(12), style: 2, char: '.'})
	}

	// Coordinates are thousandths of the interior width so resize never changes the layout.
	houseX := 90 + r.Intn(30)
	barnX := 760 + r.Intn(30)
	churchX := 610 + r.Intn(30)
	wellX := 320 + r.Intn(30)
	pondX := 850 + r.Intn(40)

	for y := range 3 {
		for x := range 5 {
			style := 4 + r.Intn(2)
			if y == 0 {
				style = 3
			}

			b.addCell(0, houseX+x*14, 3+y, style, 3-y, '▒')
		}
	}

	for y := 6; y < 9; y++ {
		for x := range 7 {
			b.addCell(0, houseX-20+x*14, y, 5, 3, ',')
		}
	}

	for x := houseX + 60; x <= barnX; x += 12 {
		char := '·'
		if x%3 == 0 {
			char = '░'
		}

		b.addCell(1, x, 10, 5, 1+(x-houseX)*4/(barnX-houseX+1), char)
	}

	for _, x := range []int{houseX + 60, wellX, churchX, barnX} {
		for y := 6; y < 10; y++ {
			b.addCell(1, x, y, 5, 4, '·')
		}
	}

	for range 8 {
		x := 180 + r.Intn(90)
		y := 2 + r.Intn(9)
		b.addCell(2, x, y, 3, 1, '│')
		b.addCell(2, x, y-1, 1, 2, '♣')
	}

	b.addCell(3, wellX, 7, 8, 1, '◎')

	for y := range 3 {
		for x := range 7 {
			style := 4
			if y == 0 {
				style = 3
			}

			b.addCell(4, barnX+x*12, 4+y, style, 3-y, '▒')
		}
	}

	for i := range 3 {
		b.addCell(5, 710+i*20, 10, 6, i+1, '▲')
	}

	for y := range 3 {
		for x := range 4 {
			b.addCell(6, churchX+x*14, 4+y, 8, 1+y, '□')
		}
	}

	b.addCell(6, churchX+14, 3, 9, 4, '◠')
	b.addCell(6, churchX+14, 2, 9, 5, '●')

	for y := range 3 {
		for x := range 6 {
			b.addCell(7, pondX+x*12, 7+y, 7, y+1, '≈')
		}
	}

	// Fence coordinates are special: x = -1/-2 denotes the left/right edge.
	for x := range 1001 {
		b.addCell(8, x, 0, 4, 1+x/250, '═')
		b.addCell(8, x, 13, 4, 5+x/250, '═')
	}

	for y := 1; y < 13; y++ {
		b.addCell(8, -1, y, 4, 9, '║')
		b.addCell(8, -2, y, 4, 10, '║')
	}

	for x := 470; x <= 530; x++ {
		b.addCell(9, x, 13, 3, 1, ' ')
	}

	b.addCell(9, 470, 13, 3, 2, '╫')
	b.addCell(9, 530, 13, 3, 2, '╫')
}

func (b *Banner) addCell(object, x, y, style, phase int, char rune) {
	cell := villageCell{x: x, y: y, style: style, phase: phase, char: char}

	b.objects[object].cells = append(b.objects[object].cells, cell)
	b.objects[object].phases = max(b.objects[object].phases, phase)
}

//nolint:mnd // Scene coordinates are expressed in thousandths.
func (b *Banner) paintCells(cells []rune, styles []int, scene []villageCell, y, width, phase int) {
	for _, cell := range scene {
		if cell.y != y || cell.phase > phase {
			continue
		}

		x := 1 + cell.x*(width-3)/1000
		if cell.x == -1 {
			x = 0
		}

		if cell.x == -2 {
			x = width - 1
		}

		cells[x], styles[x] = cell.char, cell.style
	}
}

//nolint:cyclop // Rendering preserves contiguous style segments around the logo.
func (b *Banner) renderSegments(cells []rune, styles []int, y, logoX, logoY int) string {
	var row strings.Builder

	for x := 0; x < len(cells); {
		if x == logoX && y >= logoY && y < logoY+b.logoHeight {
			row.WriteString(b.logoLines[y-logoY])

			x += b.logoWidth

			continue
		}

		end := x + 1
		for end < len(cells) && styles[end] == styles[x] && (end != logoX || y < logoY || y >= logoY+b.logoHeight) {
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
