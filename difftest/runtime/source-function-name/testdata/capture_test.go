package runtime

var goLeanSourceNameModule moduledata

// GoLeanSourceFunctionName exercises srcFunc.name with optional test metadata.
func GoLeanSourceFunctionName(present bool, table []byte, offset int32) string {
	source := srcFunc{nameOff: offset}
	if present {
		goLeanSourceNameModule.funcnametab = table
		defer func() { goLeanSourceNameModule.funcnametab = nil }()
		source.datap = &goLeanSourceNameModule
	}
	return source.name()
}
