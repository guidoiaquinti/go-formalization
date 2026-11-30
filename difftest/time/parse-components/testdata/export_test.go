package time

func GoLeanTimeDigit(s string, i int) (digit, panicked, matched bool) {
	invoke := func(f func() bool) (value, panicFlag bool) {
		defer func() { panicFlag = recover() != nil }()
		return f(), false
	}
	ds, ps := invoke(func() bool { return isDigit(s, i) })
	db, pb := invoke(func() bool { return isDigit([]byte(s), i) })
	return ds, ps, ds == db && ps == pb
}

func GoLeanTimeParseFields(s string, fixed bool, separator byte) (bool, string, [2]int, [2]string, [2]bool, bool) {
	n2, s2, e2 := getnum(s, fixed)
	n3, s3, e3 := getnum3(s, fixed)
	return commaOrPeriod(separator), cutspace(s), [2]int{n2, n3}, [2]string{s2, s3},
		[2]bool{e2 != nil, e3 != nil}, (e2 == nil || e2 == errBad) && (e3 == nil || e3 == errBad)
}

func GoLeanTimeParseGeneric(s string) (uint64, string, bool, int, bool, bool) {
	x, rest, err := leadingInt(s)
	xb, restb, errb := leadingInt([]byte(s))
	n, nerr := atoi(s)
	nb, nerrb := atoi([]byte(s))
	matched := x == xb && rest == string(restb) && err == errb && n == nb && nerr == nerrb &&
		(err == nil || err == errLeadingInt && restb == nil) && (nerr == nil || nerr == errAtoi)
	return x, rest, err != nil, n, nerr != nil, matched
}
