package fmt

func GoLeanFmtArgumentParsing(format string, start, stop, arg, i, count, flags, kind int, number int64) string {
	type Alias int16
	value := any(number)
	switch kind {
	case 1:
		value = uint64(number)
	case 2:
		value = Alias(number)
	case 3:
		value = true
	case 4:
		value = nil
	case 5:
		value = float64(number)
	}
	num, isNum, next := parsenum(format, start, stop)
	index, width, ok := parseArgNumber(format)
	p := pp{reordered: flags&1 != 0, goodArgNum: flags&2 != 0}
	index2, next2, ok2 := p.argNumber(arg, format, i, count)
	n, valid, newArg := intFromArg([]any{value}, arg)
	return Sprintf("%t|%d,%t,%d|%d,%d,%t|%d,%d,%t,%t,%t|%d,%t,%d",
		tooLarge(int(number)), num, isNum, next, index, width, ok, index2, next2, ok2, p.reordered, p.goodArgNum, n, valid, newArg)
}
