package strconv

import "math"

var GoLeanSkewed = skewed

func GoLeanPack32(m uint32, e int) (uint32, bool) {
	v, err := pack32(m, e)
	if err != nil && err != ErrRange {
		panic(err)
	}
	return math.Float32bits(v), err != nil
}

func GoLeanPack64(m uint64, e int) (uint64, bool) {
	v, err := pack64(m, e)
	if err != nil && err != ErrRange {
		panic(err)
	}
	return math.Float64bits(v), err != nil
}

func GoLeanUnrounded(u uint64, delta int) (uint64, uint64, uint64, uint64, uint64, uint64, uint64) {
	a := unrounded(u)
	return a.floor(), a.roundHalfDown(), a.round(), a.roundHalfUp(), a.ceil(), uint64(a.nudge(delta)), uint64(unmin(u))
}

func GoLeanUnroundedDiv(u, d uint64) uint64       { return uint64(unrounded(u).div(d)) }
func GoLeanUnroundedShift(u uint64, s int) uint64 { return uint64(unrounded(u).rsh(s)) }

func GoLeanPrescale(e, p, lp int) (uint64, uint64, int) {
	var c scaler
	prescale(&c, e, p, lp)
	return c.pmHi, c.pmLo, c.s
}

func GoLeanUscale(x, hi, lo uint64, s int) uint64 {
	return uint64(uscale(x, &scaler{hi, lo, s}))
}
