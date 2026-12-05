package runtime

var goLeanFileFixture _func
var goLeanFileModule moduledata

// GoLeanFunctionFile uses an unregistered descriptor and bounded filename tables.
func GoLeanFunctionFile(present bool, unit uint32, index int32, offsets []uint32, names []byte) string {
	if !present {
		return funcfile(funcInfo{}, index)
	}
	goLeanFileFixture.cuOffset = unit
	goLeanFileModule.cutab, goLeanFileModule.filetab = offsets, names
	defer func() { goLeanFileModule.cutab, goLeanFileModule.filetab = nil, nil }()
	return funcfile(funcInfo{_func: &goLeanFileFixture, datap: &goLeanFileModule}, index)
}
