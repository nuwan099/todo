package tui

import "github.com/charmbracelet/bubbles/key"

// keyMap holds all named key bindings for the interactive TUI (FR27, FR28, FR29, FR30).
// Bindings are defined once here and referenced by both update.go (matching) and
// view.go (help overlay rendering), so the displayed help always stays in sync with
// the actual key handlers.
type keyMap struct {
	Up   key.Binding
	Down key.Binding

	PageUp   key.Binding
	PageDown key.Binding

	Home key.Binding
	End  key.Binding

	Toggle key.Binding // Space — complete ↔ incomplete (FR28)

	FilterAll        key.Binding // a
	FilterIncomplete key.Binding // i
	FilterCompleted  key.Binding // c
	FilterOverdue    key.Binding // o

	Reload key.Binding // r
	Help   key.Binding // ?
	Quit   key.Binding // q / Esc / Ctrl+C
}

func defaultKeys() keyMap {
	return keyMap{
		Up:   key.NewBinding(key.WithKeys("up"), key.WithHelp("↑", "up")),
		Down: key.NewBinding(key.WithKeys("down"), key.WithHelp("↓", "down")),

		PageUp:   key.NewBinding(key.WithKeys("pgup"), key.WithHelp("PgUp", "page up")),
		PageDown: key.NewBinding(key.WithKeys("pgdown"), key.WithHelp("PgDn", "page down")),

		Home: key.NewBinding(key.WithKeys("home"), key.WithHelp("Home", "first")),
		End:  key.NewBinding(key.WithKeys("end"), key.WithHelp("End", "last")),

		Toggle: key.NewBinding(key.WithKeys(" "), key.WithHelp("Space", "toggle done/undone")),

		FilterAll:        key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "all tasks")),
		FilterIncomplete: key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "incomplete")),
		FilterCompleted:  key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "completed")),
		FilterOverdue:    key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "overdue")),

		Reload: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "reload from disk")),
		Help:   key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "toggle help")),
		Quit:   key.NewBinding(key.WithKeys("q", "esc", "ctrl+c"), key.WithHelp("q/Esc", "quit")),
	}
}

// ShortHelp implements bubbles/help.KeyMap.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Quit, k.Help}
}

// FullHelp implements bubbles/help.KeyMap.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.PageUp, k.PageDown, k.Home, k.End},
		{k.Toggle, k.FilterAll, k.FilterIncomplete, k.FilterCompleted, k.FilterOverdue},
		{k.Reload, k.Help, k.Quit},
	}
}
