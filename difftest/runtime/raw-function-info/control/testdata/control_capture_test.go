package runtime

import (
	"internal/abi"
	"unsafe"
)

var goLeanRawInfoDetachedA = _func{entryOff: 1}
var goLeanRawInfoDetachedB = _func{entryOff: 2}

func GoLeanRawFunctionInfoControl(mode int) [5]bool {
	pcs := [...]uintptr{abi.FuncPCABIInternal(Gosched), abi.FuncPCABIInternal(Goexit)}
	var inputs [5]*_func
	var expected [5]*moduledata
	for index, pc := range pcs {
		info := findfunc(pc)
		if !info.valid() || info.datap == nil {
			panic("expected normal linked runtime fixture")
		}
		inputs[index], expected[index] = info._func, info.datap
	}
	if inputs[0] == inputs[1] {
		panic("expected different linked descriptors")
	}
	inputs[2], inputs[3] = &goLeanRawInfoDetachedA, &goLeanRawInfoDetachedB
	var checks [5]bool
	for i, input := range inputs {
		result := input.funcInfo()
		switch mode {
		case 1:
			result.datap = &firstmoduledata
		case 2:
			if result.datap == nil {
				result._func = nil
			}
		case 3:
			result.datap = nil
		case 4:
			// Use actual text ranges where the function metadata range belongs.
			// The pointer is converted only to a numeric address, never dereferenced.
			result.datap = findmoduledatap(uintptr(unsafe.Pointer(input)))
		}
		checks[i] = result._func == input && result.datap == expected[i]
	}
	return checks
}
