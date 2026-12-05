package runtime

var goLeanTextAddressModule moduledata

type GoLeanTextSection struct {
	Start, End, Base uintptr
}

func GoLeanModuleTextAddr(base, end uintptr, off uint32, sections []GoLeanTextSection) uintptr {
	var textMap []textsect
	for _, section := range sections {
		textMap = append(textMap, textsect{vaddr: section.Start, end: section.End, baseaddr: section.Base})
	}
	module := &goLeanTextAddressModule
	module.text, module.etext, module.textsectmap = base, end, textMap
	defer func() { module.textsectmap = nil }()
	return module.textAddr(off)
}
