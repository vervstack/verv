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
	logoMinHeight = 10
	frameInterval = 100 * time.Millisecond
	narrowWidth   = 60
	borderSize    = 2
	objectCount   = 10
)

type bannerTick time.Time

type container struct {
	column, level, style int
	name                 string
}

type Banner struct {
	width                 int
	maxHeight             int
	objects               [objectCount]container
	count, current        int
	logo                  string
	logoLines             []string
	logoWidth, logoHeight int
	styles                [5]lipgloss.Style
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
		count: objectCount,
		logo:  logo, logoLines: strings.Split(logo, "\n"),
		logoWidth: lipgloss.Width(logo), logoHeight: lipgloss.Height(logo),
		frame: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()),
	}

	if setupTotal > 0 {
		b.count = min(max(setupDone, 0), setupTotal) * objectCount / setupTotal
	}

	colors := [5]string{"30", "32", "245", "36", "130"}
	for i, color := range colors {
		b.styles[i] = lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	}

	b.makeYard(rand.New(rand.NewSource(int64(seed))))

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

		b.current++

		if b.current < b.count {
			return b, bannerClock()
		}
	}

	return b, nil
}

func (b *Banner) Fit(height int) {
	b.maxHeight = height
}

//nolint:mnd // Centering uses two frame edges.
func (b *Banner) View() string {
	if b.width <= 0 {
		return ""
	}

	if b.maxHeight != 0 && b.maxHeight < logoMinHeight {
		return ""
	}

	if b.width < narrowWidth || (b.maxHeight != 0 && b.maxHeight < bannerHeight) {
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

		for i := range b.current {
			b.paintContainer(cells, styles, b.objects[i], y, logoX)
		}

		rows[y] = b.renderSegments(cells, styles, y, logoX, logoY)
	}

	return b.frame.Render(strings.Join(rows, "\n"))
}

//nolint:mnd // The fixed stack pattern fills the fourteen-row frame interior.
func (b *Banner) makeYard(r *rand.Rand) {
	names := []string{
		"verv", "velez", "api", "postgres", "redis", "nginx", "grafana", "worker",
		"bot", "migrator", "cache", "queue", "webhook", "scheduler", "backup",
	}
	r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })

	columns := r.Perm(4)
	index := 0

	for level := range 3 {
		for _, column := range columns {
			if level == 2 && column >= 2 {
				continue
			}

			b.objects[index] = container{column: column, level: level, style: r.Intn(len(b.styles)), name: names[index]}
			index++
		}
	}
}

//nolint:mnd,cyclop // Stack coordinates are expressed in thousandths of each side of the logo.
func (b *Banner) paintContainer(cells []rune, styles []int, object container, y, logoX int) {
	top := 11 - object.level*3
	if y < top || y > top+2 {
		return
	}

	start, end := 0, logoX
	column := object.column

	if column >= 2 {
		start, end = logoX+b.logoWidth, len(cells)

		column -= 2
	}

	width := end - start
	left := start + width*(column*500)/1000
	right := start + width*((column+1)*500)/1000 - 1

	if right-left < 2 {
		return
	}

	for x := left; x <= right; x++ {
		char := '─'
		if y == top+1 {
			char = ' '
		}

		switch x {
		case left:
			char = []rune{'┌', '│', '└'}[y-top]
		case right:
			char = []rune{'┐', '│', '┘'}[y-top]
		}

		cells[x], styles[x] = char, object.style
	}

	if y == top+1 {
		for i, char := range []rune(object.name) {
			if left+1+i >= right {
				break
			}

			cells[left+1+i] = char
		}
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
