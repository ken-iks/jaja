package files

type message_SETWD struct{
	dirNameRelative string
}

type message_SETPICKERFILES struct {
	files []PickerEntry
}

type message_SETPICKERHEADER struct {
	title string
}

type message_SETWDTOPARENT struct {}

type message_SETWF struct{
	fNameRelative string
}