package runtime

import (
	"internal/abi"
	"unsafe"
)

func GoLeanFunctionInfoCastCases() [8]int {
	pcs := [...]uintptr{
		abi.FuncPCABIInternal(GoLeanFunctionInfoCastCases),
		abi.FuncPCABIInternal(Gosched),
		abi.FuncPCABIInternal(Goexit),
	}
	var pointers [4]*_func
	var modules [2]*moduledata
	for i, pc := range pcs {
		info := findfunc(pc)
		if info._func == nil || info.datap == nil {
			panic("missing fixture metadata")
		}
		for _, previous := range pointers[:i+1] {
			if info._func == previous {
				panic("duplicate fixture function")
			}
		}
		pointers[i+1] = info._func
		modules[1] = info.datap
	}

	var results [8]int
	for i, fn := range pointers {
		for j, module := range modules {
			info := funcInfo{_func: fn, datap: module}
			got := unsafe.Pointer(info._Func())
			index := 2*i + j
			results[index] = -1
			for k, ptr := range pointers {
				if got == unsafe.Pointer(ptr) {
					results[index] = k
					break
				}
			}
		}
	}
	return results
}
