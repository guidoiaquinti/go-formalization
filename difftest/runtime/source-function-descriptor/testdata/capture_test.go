package runtime

import "internal/abi"

var goLeanSourceDescriptorFunc _func
var goLeanSourceDescriptorModule moduledata

type GoLeanSourceDescriptorFields struct {
	Module, Name, Line, ID int
}

func GoLeanSourceDescriptor(present bool, module, name, line, id int) GoLeanSourceDescriptorFields {
	linked := findfunc(abi.FuncPCABIInternal(GoLeanSourceDescriptor))
	modules := [...]*moduledata{nil, linked.datap, &goLeanSourceDescriptorModule}
	info := funcInfo{datap: modules[module]}
	if present {
		goLeanSourceDescriptorFunc.nameOff = int32(name)
		goLeanSourceDescriptorFunc.startLine = int32(line)
		goLeanSourceDescriptorFunc.funcID = abi.FuncID(id)
		info._func = &goLeanSourceDescriptorFunc
	}
	return goLeanInspectSourceDescriptor(info, modules[:])
}

func GoLeanLinkedSourceDescriptor() (GoLeanSourceDescriptorFields, GoLeanSourceDescriptorFields) {
	info := findfunc(abi.FuncPCABIInternal(GoLeanLinkedSourceDescriptor))
	if info._func == nil || info.datap == nil {
		panic("missing linked descriptor")
	}
	want := GoLeanSourceDescriptorFields{1, int(info.nameOff), int(info.startLine), int(info.funcID)}
	return want, goLeanInspectSourceDescriptor(info, []*moduledata{nil, info.datap})
}

func goLeanInspectSourceDescriptor(info funcInfo, modules []*moduledata) GoLeanSourceDescriptorFields {
	got := info.srcFunc()
	module := -1
	for i, candidate := range modules {
		if got.datap == candidate {
			module = i
			break
		}
	}
	return GoLeanSourceDescriptorFields{module, int(got.nameOff), int(got.startLine), int(got.funcID)}
}
