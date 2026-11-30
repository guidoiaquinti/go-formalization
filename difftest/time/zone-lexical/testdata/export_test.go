package time

func goLeanZonePanic(fn func() int) (n int, p bool) {
	defer func() { p = recover() != nil }()
	return fn(), false
}

func GoLeanZoneLexical(input string, min, max int) ([5]int, [2]bool, [4]bool, [4]string) {
	signed, sp := goLeanZonePanic(func() int { return parseSignedOffset(input) })
	gmt, gp := goLeanZonePanic(func() int { return parseGMT(input) })
	zone, zok := parseTimeZone(input)
	name, ns, nok := tzsetName(input)
	number, rs, rok := tzsetNum(input, min, max)
	offset, os, ook := tzsetOffset(input)
	return [5]int{signed, gmt, zone, number, offset}, [2]bool{sp, gp}, [4]bool{zok, nok, rok, ook}, [4]string{name, ns, rs, os}
}
