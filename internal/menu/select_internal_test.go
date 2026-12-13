package menu

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

const (
	tidyName        = "tidy"
	deployVelezName = "deploy-velez"
)

func Test_OrderedGroups_Scenarios(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name          string
		headlessLinux bool
		want          []string
	}{
		{"headless linux leads with velez", true, []string{GroupVelez, GroupProject, GroupDeployment, GroupSettings}},
		{"otherwise leads with project", false, []string{GroupProject, GroupDeployment, GroupVelez, GroupSettings}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := orderedGroups(tc.headlessLinux)

			require.Equal(t, tc.want, got)
		})
	}
}

func Test_GroupedOptions_InsertsHeaderPerNonEmptySection(t *testing.T) {
	t.Parallel()

	tidyCmd := &cobra.Command{Use: tidyName}
	deployCmd := &cobra.Command{Use: deployVelezName}

	entries := []Entry{
		{Name: tidyName, Cmd: tidyCmd, Group: GroupProject},
		{Name: deployVelezName, Cmd: deployCmd, Group: GroupVelez},
	}

	options := groupedOptions(entries, []string{GroupProject, GroupVelez}, Header{})

	require.Len(t, options, 4)
	require.Nil(t, options[0].Value)
	require.Same(t, tidyCmd, options[1].Value)
	require.Nil(t, options[2].Value)
	require.Same(t, deployCmd, options[3].Value)
}

func Test_GroupedOptions_SkipsEmptySection(t *testing.T) {
	t.Parallel()

	tidyCmd := &cobra.Command{Use: tidyName}
	entries := []Entry{{Name: tidyName, Cmd: tidyCmd, Group: GroupProject}}

	options := groupedOptions(entries, []string{GroupVelez, GroupProject}, Header{})

	require.Len(t, options, 2)
	require.Nil(t, options[0].Value)
	require.Same(t, tidyCmd, options[1].Value)
}

func Test_FirstSelectable_SkipsHeaders(t *testing.T) {
	t.Parallel()

	tidyCmd := &cobra.Command{Use: tidyName}
	options := []huh.Option[*cobra.Command]{
		huh.NewOption("Project", (*cobra.Command)(nil)),
		huh.NewOption(tidyName, tidyCmd),
	}

	got := firstSelectable(options)

	require.Same(t, tidyCmd, got)
}

func Test_GroupedOptions_HeaderPlainAndOptionsIndented(t *testing.T) {
	t.Parallel()

	tidyCmd := &cobra.Command{Use: tidyName, Short: "🧹 tidy"}
	entries := []Entry{{Name: tidyName, Emoji: "🧹", Cmd: tidyCmd, Group: GroupProject}}

	options := groupedOptions(entries, []string{GroupProject}, Header{})

	require.Len(t, options, 2)
	require.NotContains(t, options[0].Key, "─")
	require.True(t, strings.HasPrefix(options[1].Key, optionIndent))
}

func Test_IsSelectNavKey_Scenarios(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		msg  tea.Msg
		want bool
	}{
		{"up arrow", tea.KeyMsg{Type: tea.KeyUp}, true},
		{"down arrow", tea.KeyMsg{Type: tea.KeyDown}, true},
		{"vim j", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}, true},
		{"vim k", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")}, true},
		{"enter is not nav", tea.KeyMsg{Type: tea.KeyEnter}, false},
		{"non-key message", tea.WindowSizeMsg{}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := isSelectNavKey(tc.msg)

			require.Equal(t, tc.want, got)
		})
	}
}

func Test_NavModel_SkipsHeaderOnDown(t *testing.T) {
	t.Parallel()

	optA := &cobra.Command{Use: "optA"}
	optB := &cobra.Command{Use: "optB"}

	// Mirrors production Select(): chosen is preset to a real command before
	// Value() binds it, so the field's initial cursor lands on optA — never
	// on the header — exactly like firstSelectable does for the real picker.
	chosen := optA

	sel := huh.NewSelect[*cobra.Command]().
		Options(
			huh.NewOption("optA", optA),
			huh.NewOption("Section", (*cobra.Command)(nil)),
			huh.NewOption("optB", optB),
		).
		Value(&chosen)

	form := huh.NewForm(huh.NewGroup(sel))

	form.SubmitCmd = tea.Quit
	form.CancelCmd = tea.Interrupt

	require.Same(t, optA, chosen)

	model := navModel{
		form:           form,
		chosen:         &chosen,
		descriptionFor: func() string { return "" },
		maxSkip:        3,
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})

	navUpdated, ok := updated.(navModel)
	require.True(t, ok)
	require.Same(t, optB, *navUpdated.chosen)
}

func Test_NavModel_UpdatesDescriptionOnEveryNavStep(t *testing.T) {
	t.Parallel()

	optA := &cobra.Command{Use: "optA"}
	optB := &cobra.Command{Use: "optB"}

	descByCmd := map[*cobra.Command]string{
		optA: "description A",
		optB: "description B",
	}

	chosen := optA

	sel := huh.NewSelect[*cobra.Command]().
		Options(huh.NewOption("optA", optA), huh.NewOption("optB", optB)).
		Value(&chosen)

	form := huh.NewForm(huh.NewGroup(sel))

	form.SubmitCmd = tea.Quit
	form.CancelCmd = tea.Interrupt

	model := navModel{
		form:           form,
		chosen:         &chosen,
		descriptionFor: func() string { return descByCmd[chosen] },
		maxSkip:        2,
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})

	navUpdated, ok := updated.(navModel)
	require.True(t, ok)
	require.Contains(t, navUpdated.View(), "description B")
	require.NotContains(t, navUpdated.View(), "description A")
}

func Test_RenderHeader_ShowsUpdateNotice(t *testing.T) {
	t.Parallel()

	got := renderHeader(Header{Path: "~/x", UpdateVersion: "v9.9.9"})

	require.Contains(t, got, "Update available: v9.9.9")
	require.Contains(t, got, "~/x")
}

func Test_RenderHeader_OmitsUpdateNoticeWhenUpToDate(t *testing.T) {
	t.Parallel()

	got := renderHeader(Header{Path: "~/x"})

	require.NotContains(t, got, "Update available")
}

func Test_GroupedOptions_PlacesSettingsLast(t *testing.T) {
	t.Parallel()

	tidyCmd := &cobra.Command{Use: tidyName}
	upgradeCmd := &cobra.Command{Use: "upgrade"}
	entries := []Entry{
		{Name: "upgrade", Cmd: upgradeCmd, Group: GroupSettings},
		{Name: tidyName, Cmd: tidyCmd, Group: GroupProject},
	}

	options := groupedOptions(entries, orderedGroups(false), Header{})

	require.Len(t, options, 4)
	require.Same(t, upgradeCmd, options[3].Value)
}

func Test_ValidateChoice_DockerRequiredWithoutDocker(t *testing.T) {
	t.Parallel()

	deployCmd := &cobra.Command{Use: deployVelezName}
	entries := []Entry{{Name: deployVelezName, Cmd: deployCmd, RequiresDocker: true}}

	err := validateChoice(entries, Header{IsDockerInstalled: false})(deployCmd)

	require.ErrorIs(t, err, errDockerRequired)
}

func Test_ValidateChoice_DockerRequiredWithDocker(t *testing.T) {
	t.Parallel()

	deployCmd := &cobra.Command{Use: deployVelezName}
	entries := []Entry{{Name: deployVelezName, Cmd: deployCmd, RequiresDocker: true}}

	err := validateChoice(entries, Header{IsDockerInstalled: true})(deployCmd)

	require.NoError(t, err)
}

func Test_GroupedOptions_MarksDockerEntryWithoutDocker(t *testing.T) {
	t.Parallel()

	deployCmd := &cobra.Command{Use: deployVelezName}
	entries := []Entry{{Name: deployVelezName, Cmd: deployCmd, Group: GroupVelez, RequiresDocker: true}}

	options := groupedOptions(entries, []string{GroupVelez}, Header{})

	require.True(t, strings.HasSuffix(options[1].Key, dockerDisabledSuffix))
}

func Test_GroupedOptions_SetupProgressSuffix(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		done       int
		total      int
		wantSuffix string
	}{
		{"incomplete shows progress", 2, 7, " [2/7 setup steps complete]"},
		{"complete shows nothing", 7, 7, ""},
		{"unknown total shows nothing", 0, 0, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			setupCmd := &cobra.Command{Use: "setup-server"}
			entries := []Entry{{Name: "setup-server", Cmd: setupCmd, Group: GroupVelez, ShowsSetupProgress: true}}
			header := Header{SetupDone: tc.done, SetupTotal: tc.total}

			options := groupedOptions(entries, []string{GroupVelez}, header)

			require.Len(t, options, 2)
			require.True(t, strings.HasSuffix(options[1].Key, "setup-server"+tc.wantSuffix))
		})
	}
}

func Test_GroupedOptions_SetupProgressSuffixOnlyForMarkedEntry(t *testing.T) {
	t.Parallel()

	tidyCmd := &cobra.Command{Use: tidyName}
	entries := []Entry{{Name: tidyName, Cmd: tidyCmd, Group: GroupProject}}

	options := groupedOptions(entries, []string{GroupProject}, Header{SetupDone: 1, SetupTotal: 7})

	require.NotContains(t, options[1].Key, "setup steps complete")
}

func Test_NavModel_ViewShowsLogoAndDescriptionAfterOptions(t *testing.T) {
	t.Parallel()

	command := &cobra.Command{Use: "example"}
	chosen := command
	option := huh.NewOption("example", command)
	sel := huh.NewSelect[*cobra.Command]().Options(option).Value(&chosen)
	form := huh.NewForm(huh.NewGroup(sel))
	model := navModel{form: form, chosen: &chosen, header: renderHeader(Header{Path: "project"}),
		descriptionFor: func() string { return "example description" }}

	sizes := []tea.WindowSizeMsg{{Width: 80, Height: 30}, {Width: 20, Height: 22}, {Width: 60, Height: 15}}
	for _, size := range sizes {
		updated, _ := model.Update(size)

		var ok bool

		model, ok = updated.(navModel)
		require.True(t, ok)

		view := model.View()
		require.LessOrEqual(t, lipgloss.Height(view), size.Height)

		if size.Width >= narrowWidth && size.Height >= 28 {
			require.Contains(t, view, "╭")
		}

		if size.Height >= 24 {
			require.Contains(t, view, "██╗")
		} else {
			require.NotContains(t, view, "██╗")
		}

		require.NotContains(t, view, "╭─ VERV")
		require.Contains(t, view, "example description")

		if size.Height >= 24 {
			optionIndex := strings.Index(view, "example")
			require.NotEqual(t, -1, optionIndex)
			require.Less(t, optionIndex, strings.Index(view, "example description"))
		}
	}
}

func Test_NavModel_ViewFitsTerminalAfterNavigation(t *testing.T) {
	t.Parallel()

	command := &cobra.Command{Use: "example"}
	chosen := command
	options := make([]huh.Option[*cobra.Command], 20)

	for i := range options {
		options[i] = huh.NewOption("example", command)
	}

	selectField := huh.NewSelect[*cobra.Command]().Options(options...).Value(&chosen)
	form := huh.NewForm(huh.NewGroup(selectField))
	model := navModel{form: form, chosen: &chosen, maxSkip: 1, header: "status",
		descriptionFor: func() string { return strings.Repeat("description ", 20) + "\nsecond line" }}

	for _, height := range []int{1, 5, 15, 22, 30} {
		size := tea.WindowSizeMsg{Width: 40, Height: height}
		updated, _ := model.Update(size)
		model, ok := updated.(navModel)
		require.True(t, ok)

		for range 20 {
			updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
			model, ok = updated.(navModel)
			require.True(t, ok)
			require.LessOrEqual(t, lipgloss.Height(model.View()), height)
		}
	}
}
