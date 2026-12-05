package runtime

var goLeanZeroNameFunc _func

// GoLeanRawName inspects a bounded region of real function-name metadata.
// When testing the reserved offset, a static zero-name descriptor supplies the reserved offset.
func GoLeanRawName(pc uintptr, forceZero bool) (valid bool, offset int, table, name string) {
	info := findfunc(pc)
	if !info.valid() {
		return false, 0, "", funcname(info)
	}
	if forceZero {
		info._func = &goLeanZeroNameFunc
	}
	if info.nameOff == 0 {
		return true, 0, "", funcname(info)
	}
	byteOffset := int(info.nameOff)
	start := max(0, byteOffset-3)
	end := min(len(info.datap.funcnametab), byteOffset+512)
	return true, byteOffset - start, string(info.datap.funcnametab[start:end]), funcname(info)
}
