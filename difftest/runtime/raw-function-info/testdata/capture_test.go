package runtime

import "unsafe"

var goLeanDetachedRawFunction _func

type GoLeanRawModuleRange struct {
	Identity  int
	Low, High uintptr
}

type GoLeanRawFunctionCase struct {
	Input, Output uintptr
	Module, Want  int
}

func GoLeanRawFunctionInfoCases() ([]GoLeanRawModuleRange, []GoLeanRawFunctionCase) {
	var windows []GoLeanRawModuleRange
	var cases []GoLeanRawFunctionCase
	moduleIDs := make(map[*moduledata]int)
	for md := &firstmoduledata; md != nil; md = md.next {
		id := len(moduleIDs) + 1
		moduleIDs[md] = id
		if len(md.pclntable) != 0 {
			base := uintptr(unsafe.Pointer(&md.pclntable[0]))
			windows = append(windows, GoLeanRawModuleRange{id, base, base + uintptr(len(md.pclntable))})
		}
	}
	add := func(fn *_func, want int) {
		got := fn.funcInfo()
		module := 0
		if got.datap != nil {
			var exists bool
			module, exists = moduleIDs[got.datap]
			if !exists {
				panic("unrecognized module in fixture result")
			}
		}
		cases = append(cases, GoLeanRawFunctionCase{
			uintptr(unsafe.Pointer(fn)), uintptr(unsafe.Pointer(got._func)), module, want,
		})
	}
	add(nil, 0)
	add(&goLeanDetachedRawFunction, 0)
	for md := &firstmoduledata; md != nil; md = md.next {
		if len(md.ftab) == 0 || len(md.pclntable) == 0 {
			continue
		}
		for _, entry := range md.ftab[:len(md.ftab)-1] {
			info := findfunc(md.textAddr(entry.entryoff))
			if info._func == nil || info.datap != md {
				panic("linked fixture did not resolve in its own module")
			}
			add(info._func, moduleIDs[md])
		}
	}
	return windows, cases
}
