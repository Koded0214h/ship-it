package ui

import (
	"slices"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// RunForm shows a form in Ship's style. Every prompt goes through here so that
// a running spinner steps aside while the user answers.
func RunForm(groups ...*huh.Group) error {
	resume := pauseSpinner()
	defer resume()
	return huh.NewForm(groups...).WithTheme(formTheme()).Run()
}

// Confirm is a yes or no question. Its buttons sit under the text.
func Confirm() *huh.Confirm { return huh.NewConfirm().WithButtonAlignment(lipgloss.Left) }

// CurrentFirst moves the option holding the current value to the top. huh
// scrolls a menu to its preselected option, which hides everything above it.
func CurrentFirst[T comparable](current T, options []huh.Option[T]) []huh.Option[T] {
	i := slices.IndexFunc(options, func(o huh.Option[T]) bool { return o.Value == current })
	if i <= 0 {
		return options
	}
	return slices.Insert(slices.Delete(slices.Clone(options), i, i+1), 0, options[i])
}

func formTheme() *huh.Theme {
	t := huh.ThemeBase()
	ink := lipgloss.Color("#2a1005")

	f := &t.Focused
	f.Base = f.Base.BorderStyle(lipgloss.RoundedBorder()).BorderForeground(Brand)
	f.Card = f.Base
	f.Title = lipgloss.NewStyle().Bold(true)
	f.NoteTitle = f.Title
	f.Description = MutedStyle
	f.ErrorIndicator = f.ErrorIndicator.Foreground(Error)
	f.ErrorMessage = f.ErrorMessage.Foreground(Error)
	f.SelectSelector = lipgloss.NewStyle().Foreground(Brand).SetString("❯ ")
	f.MultiSelectSelector = f.SelectSelector
	f.SelectedOption = lipgloss.NewStyle().Foreground(Brand)
	f.NextIndicator = f.NextIndicator.Foreground(Brand)
	f.PrevIndicator = f.PrevIndicator.Foreground(Brand)
	f.FocusedButton = f.FocusedButton.Foreground(ink).Background(lipgloss.Color("#f2691b")).Bold(true)
	f.BlurredButton = lipgloss.NewStyle().Foreground(Muted).Padding(0, 2).MarginRight(1)
	f.TextInput.Cursor = lipgloss.NewStyle().Foreground(Brand)
	f.TextInput.Prompt = lipgloss.NewStyle().Foreground(Brand)
	f.TextInput.Placeholder = FaintStyle

	t.Blurred = t.Focused
	t.Blurred.Base = f.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.Title = MutedStyle
	t.Blurred.SelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.TextInput.Prompt = MutedStyle
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()

	key := lipgloss.NewStyle()
	t.Help.ShortKey, t.Help.FullKey = key, key
	t.Help.ShortDesc, t.Help.FullDesc = MutedStyle, MutedStyle
	t.Help.ShortSeparator, t.Help.FullSeparator = FaintStyle, FaintStyle
	return t
}
