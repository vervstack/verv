package menu

import (
	"errors"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"go.redsock.ru/rerrors"
)

type formModel struct {
	form   *huh.Form
	banner *Banner
	height int
}

const (
	minFormRows = 8
)

func (m formModel) Init() tea.Cmd { return tea.Batch(m.form.Init(), m.banner.Init()) }
func (m formModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, bannerCmd := m.banner.Update(msg)
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.height = size.Height
		m.banner.Fit(max(1, size.Height-minFormRows-1))

		bannerHeight := 0
		if view := m.banner.View(); view != "" {
			bannerHeight = lipgloss.Height(view) + 1
		}

		m.form.WithWidth(max(1, size.Width)).WithHeight(max(1, size.Height-bannerHeight))
	}

	if _, ok := msg.(bannerTick); ok {
		return m, bannerCmd
	}

	updated, formCmd := m.form.Update(msg)

	m.form = asForm(updated, m.form)

	return m, tea.Batch(bannerCmd, formCmd)
}
func (m formModel) View() string {
	view := m.form.View()
	if m.banner.View() == "" {
		return limitViewHeight(view, m.height)
	}

	return limitViewHeight(m.banner.View()+"\n"+view, m.height)
}

func limitViewHeight(view string, height int) string {
	if height <= 0 {
		return view
	}

	lines := strings.SplitN(view, "\n", height+1)
	if len(lines) > height {
		lines = lines[:height]
	}

	return strings.Join(lines, "\n")
}

// RunForm runs a form beneath the animated banner and quietly handles cancellation.
func RunForm(form *huh.Form, setupDone, setupTotal int) error {
	form.SubmitCmd = tea.Quit
	form.CancelCmd = tea.Interrupt

	model := formModel{form: form, banner: NewBanner(setupDone, setupTotal)}
	_, err := tea.NewProgram(model, tea.WithAltScreen(), tea.WithOutput(os.Stderr)).Run()

	if errors.Is(err, tea.ErrInterrupted) {
		form.State = huh.StateAborted

		return nil
	}

	if err != nil {
		return rerrors.Wrap(err, "error running form")
	}

	return nil
}
