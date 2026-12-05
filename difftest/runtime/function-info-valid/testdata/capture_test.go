package runtime

import "internal/abi"

func GoLeanFunctionInfoValidCases() [4]bool {
	fixture := findfunc(abi.FuncPCABIInternal(GoLeanFunctionInfoValidCases))
	if fixture._func == nil || fixture.datap == nil {
		panic("missing function fixture metadata")
	}
	var results [4]bool
	i := 0
	for _, fn := range []*_func{nil, fixture._func} {
		for _, module := range []*moduledata{nil, fixture.datap} {
			info := funcInfo{_func: fn, datap: module}
			results[i] = info.valid()
			i++
		}
	}
	return results
}
