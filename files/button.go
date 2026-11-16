package files

import (
	tea "charm.land/bubbletea/v2"
)

type Button interface { onClick() tea.Cmd }

type OpenDirectory struct { name string }

func (o OpenDirectory) onClick() tea.Cmd {
	return func() tea.Msg {  return message_SETWD{ dirNameRelative: o.name } }
}

type OpenFile struct { name string }

func (o OpenFile) onClick() tea.Cmd {
	return func() tea.Msg {  return message_SETWF{ fNameRelative: o.name } }
}

type PopDirectory struct {}
func (p PopDirectory) onClick() tea.Cmd {
	return func() tea.Msg { return message_SETWDTOPARENT{} }
}