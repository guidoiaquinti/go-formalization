package runtime

var goLeanNameTable [64]byte
var goLeanNameModule = moduledata{funcnametab: goLeanNameTable[:]}
var goLeanNameZero _func
var goLeanNameFirst = _func{nameOff: 5}
var goLeanNameSecond = _func{nameOff: 19}
var goLeanNameEmpty = _func{nameOff: 18}

func init() {
	copy(goLeanNameTable[:], "zero\x00pkg.é[shape]\x00tail\x00")
}

// These static descriptors only read their own padded, NUL-terminated
// name table. No PC lookup uses them.
func GoLeanRawNameControl(mutation, index int) (out string, panicked bool) {
	descriptor := []*_func{nil, &goLeanNameZero, &goLeanNameFirst, &goLeanNameSecond, &goLeanNameEmpty}[index]
	info := funcInfo{_func: descriptor, datap: &goLeanNameModule}
	if index == 0 {
		info = funcInfo{}
	}
	defer func() { panicked = recover() != nil }()
	switch mutation {
	case 1:
		// Dropping the validity guard attempts to read an absent descriptor.
		return info.datap.funcName(info.nameOff), false
	case 2:
		// Always decode table byte zero for a zero-offset descriptor.
		if info.valid() && info.nameOff == 0 {
			return gostringnocopy(&info.datap.funcnametab[0]), false
		}
	case 3:
		if info.valid() && info.nameOff != 0 {
			return info.datap.funcName(5), false
		}
	case 4:
		// Mistakenly return raw bytes beyond the NUL terminator.
		if info.valid() && info.nameOff != 0 {
			return string(info.datap.funcnametab[info.nameOff:24]), false
		}
	}
	return funcname(info), false
}
