package space

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type SpaceRow struct {
	content []byte
} 

type SpaceSize struct {
	// maximum number of logical characters that can
	// be displayed on a given line before horizontal
	// scroll
	SizeX int
	// maximum number of rows that can be displayed
	// without vertical scroll
	SizeY int
}

type TextSpace struct {
	rows []SpaceRow
	size SpaceSize
	showOutline bool
}

func NewTextSpace(size int, showOutline bool) *TextSpace {
	return &TextSpace{
		rows: make([]SpaceRow, size),
		size: SpaceSize{ SizeX: size, SizeY: size },
		showOutline: showOutline,
	}
}

func (t *TextSpace) Init() tea.Cmd {
	return func() tea.Msg {
		return message_INIT_SPACE{}
	}
}

func (t *TextSpace) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case message_INIT_SPACE:
			// Q: what do I actually want to do on init?
			return t, nil
		case tea.KeyPressMsg:
			switch msg.String() {
				// TODO: use a state machine to make it so that its
				// ctrl double c to be able to close program not just
				// regular ctrl c
				case WithModifiers([]KeyModifier{KM_CTRL}, 'c'):
					return t, tea.Quit
			}
	}
	return t, nil
}

func (t *TextSpace) getTextSpaceRendererElement(i int, j int, padding int) string {
	if t.showOutline {
		// horizontal lines at j=0 and j=t.size.SizeY + (padding - 1)
		// vertical lines at x=0 and x=t.size.SizeX + (padding - 1)
		// space on the lines right by them
		if j==0 || j==t.size.SizeY + (padding - 1) {
			return "|"
		}
		if i==0 || i==t.size.SizeX + (padding - 1) {
			return "—"
		}
		if j<=padding || i<=padding || j>=t.size.SizeY || i>=t.size.SizeX {
			return " "
		}
	}
	// TODO: this should be a content iteration to show the text
	// at a given point -> the i and j will need to be adjusted
	// with padding for a zero index of the grapheme clusters
	return "·"
}

func (t *TextSpace) View() tea.View {
	style := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.White).
		Padding(2)
	//padding := 2
	var renderTarget strings.Builder
	for _ = range t.size.SizeX {
		for _ = range t.size.SizeY {
			renderTarget.WriteString(" · ")
		}
		renderTarget.WriteString("\n")
	}
	renderTargetStr := style.Render(renderTarget.String())
	renderTargetStr += "\nPress ctrl+c to quit.\n"
	view := tea.NewView(renderTargetStr)
	view.AltScreen = true
	// TODO: investigate onMouse and Cursor functionality here
	return view
}