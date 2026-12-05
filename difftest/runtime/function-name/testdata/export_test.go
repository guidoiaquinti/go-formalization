package runtime

var GoLeanFuncNameForPrint = funcNameForPrint

func GoLeanProfileRawFunctionName(entry uintptr) string {
	return funcname(findfunc(entry))
}
