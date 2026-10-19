package renderer

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ken-iks/jaja/qide"
)

type QideRenderer struct {
	ide *qide.QuickIDE
}

func (qr QideRenderer) Init() tea.Cmd {
	// this just means no I/O right now
	return nil
}

func (qr QideRenderer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
				case "ctrl+c":
					return qr, tea.Quit
			}
	}
	return qr, nil
}

func (qr QideRenderer) View() tea.View {
	return tea.View{}
}