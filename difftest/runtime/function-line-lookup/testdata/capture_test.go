package runtime

var goLeanLineFixture _func

type GoLeanFunctionLineProfile struct {
	Number, ResolvedLine int32
	TableBytes           int
	File                 string
	Line                 int32
}

func GoLeanFunctionLineLookup(pc uintptr, valid, fileStream, lineStream, strict bool) GoLeanFunctionLineProfile {
	if !valid {
		file, line := funcline1(funcInfo{}, pc, strict)
		return GoLeanFunctionLineProfile{-1, -1, 0, file, line}
	}
	info := findfunc(pc)
	if !info.valid() || info.pcfile == 0 || info.pcln == 0 {
		panic("missing linked line metadata")
	}
	goLeanLineFixture = *info._func
	info._func = &goLeanLineFixture
	if !fileStream {
		info.pcfile = 0
	}
	if !lineStream {
		info.pcln = 0
	}
	file, line := funcline1(info, pc, strict)
	fileNumber, _ := pcvalue(info, info.pcfile, pc, strict)
	lineNumber, _ := pcvalue(info, info.pcln, pc, strict)
	return GoLeanFunctionLineProfile{fileNumber, lineNumber, len(info.datap.filetab), file, line}
}
