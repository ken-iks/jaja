package files

import (
	tea "charm.land/bubbletea/v2"
)

type Button interface { onClick() tea.Cmd }

type OpenDirectory struct { path string }

func (o OpenDirectory) onClick() tea.Cmd {
	return func() tea.Msg {  return message_SETWD{ dirNameAbsolute: o.path } }
}

type OpenFile struct { path string }

func (o OpenFile) onClick() tea.Cmd {
	return func() tea.Msg {  return message_SETWF{ fNameAbsolute: o.path } }
}