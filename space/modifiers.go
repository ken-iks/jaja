package space

import (
	"slices"
	"strings"
)

//NOTE: modifiers always print in the following order:
// ctrl -> alt  -> shift  -> meta -> hyper  -> super
type KeyModifier int
const (
	KM_CTRL KeyModifier = iota
	KM_ALT
	KM_SHIFT
	KM_META 
	KM_HYPER
	// NOTE: super is equivalent to cmd on mac. but most
	// terminals on mac dont natively leak cmd presses to
	// the terminal because they use it for their own purposes
	// so prefer KM_CTRL for your hotkeys
	KM_SUPER 
)

func (mod KeyModifier) asString() string {
	switch mod {
		case KM_CTRL:
			return "ctrl"
		case KM_ALT:
			return "alt"
		case KM_SHIFT:
			return "shift"
		case KM_META:
			return "meta"
		case KM_HYPER:
			return "hyper"
		case KM_SUPER:
			return "super"
	}
	return ""
}

// with modifiers gives you the msg.String() match for a KeyPressMessage
// on the bubble tea package. Utilize to ensure stable ordering for with 
// the modifiers as is consistent with package implementation
func withModifiers(mods []KeyModifier, char rune) string {
	var keyStroke strings.Builder
	// since iotas are just strings at runtime, we can directly sort them and
	// just use the sorted slice for enforcing ordering
	slices.Sort(mods)
	for _, mod := range mods {
		keyStroke.WriteString(mod.asString())
		keyStroke.WriteString("+")
	}
	keyStroke.WriteRune(char)
	return keyStroke.String()
}

