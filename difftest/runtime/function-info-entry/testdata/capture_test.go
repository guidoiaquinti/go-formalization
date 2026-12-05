package runtime

import "internal/abi"

var goLeanFunctionEntryFixture _func
var goLeanFunctionEntryModule moduledata

func GoLeanFunctionInfoEntry(base uintptr, offset uint32) uintptr {
	goLeanFunctionEntryModule.text = base
	goLeanFunctionEntryFixture.entryOff = offset
	info := funcInfo{_func: &goLeanFunctionEntryFixture, datap: &goLeanFunctionEntryModule}
	return info.entry()
}

type GoLeanEntryCase struct {
	Base      uintptr
	Offset    uint32
	Got, Want uintptr
}

func GoLeanFunctionInfoLinkedEntries() []GoLeanEntryCase {
	pcs := [...]uintptr{
		abi.FuncPCABIInternal(Gosched),
		abi.FuncPCABIInternal(Goexit),
		abi.FuncPCABIInternal(GoLeanFunctionInfoLinkedEntries),
	}
	var cases []GoLeanEntryCase
	for _, pc := range pcs {
		info := findfunc(pc)
		if !info.valid() || len(info.datap.textsectmap) > 1 {
			panic("missing contiguous linked descriptor")
		}
		cases = append(cases, GoLeanEntryCase{info.datap.text, info.entryOff, info.entry(), pc})
	}
	return cases
}
