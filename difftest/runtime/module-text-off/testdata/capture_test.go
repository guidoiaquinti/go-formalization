package runtime

var goLeanTextOffsetModule moduledata

type GoLeanOffsetSection struct {
	Start, End, Base uintptr
}

func GoLeanModuleTextOff(base, pc uintptr, sections []GoLeanOffsetSection) (uint32, bool) {
	var textMap []textsect
	for _, section := range sections {
		textMap = append(textMap, textsect{vaddr: section.Start, end: section.End, baseaddr: section.Base})
	}
	module := &goLeanTextOffsetModule
	module.text, module.textsectmap = base, textMap
	defer func() { module.textsectmap = nil }()
	return module.textOff(pc)
}
