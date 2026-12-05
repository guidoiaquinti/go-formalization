package runtime

var goLeanFunctionNameModule moduledata

// GoLeanModuleFunctionName reads a bounded, test-only table.
func GoLeanModuleFunctionName(table []byte, offset int32) string {
	goLeanFunctionNameModule.funcnametab = table
	defer func() { goLeanFunctionNameModule.funcnametab = nil }()
	return goLeanFunctionNameModule.funcName(offset)
}
