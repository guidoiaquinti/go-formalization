package runtime

var goLeanSourceLeftTable, goLeanSourceRightTable [64]byte
var goLeanSourceLeft = moduledata{funcnametab: goLeanSourceLeftTable[:]}
var goLeanSourceRight = moduledata{funcnametab: goLeanSourceRightTable[:]}

func init() {
	copy(goLeanSourceLeftTable[:], "zero\x00\xffé\x00next\x00")
	copy(goLeanSourceRightTable[:], "zero\x00link\x00")
}

// All nonzero offsets select bytes inside the corresponding padded table.
func GoLeanSourceNameControl(module, mutation int, offset int32) (out string, panicked bool) {
	source := srcFunc{nameOff: offset}
	switch module {
	case 1:
		source.datap = &goLeanSourceLeft
	case 2:
		source.datap = &goLeanSourceRight
	}
	defer func() { panicked = recover() != nil }()
	switch mutation {
	case 1:
		return source.datap.funcName(source.nameOff), false
	case 2:
		if source.datap != nil && offset == 0 {
			return gostringnocopy(&source.datap.funcnametab[0]), false
		}
	case 3:
		if source.datap != nil {
			return goLeanSourceLeft.funcName(offset), false
		}
	case 4:
		if source.datap != nil && offset != 0 {
			return string(source.datap.funcnametab[offset:14]), false
		}
	}
	return source.name(), false
}
