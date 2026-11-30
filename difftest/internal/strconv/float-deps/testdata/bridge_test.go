package strconv

//go:noinline
func GoLeanFloat64FromBits(word uint64) float64 { return float64frombits(word) }

//go:noinline
func GoLeanFloat32FromBits(word uint32) float32 { return float32frombits(word) }

//go:noinline
func GoLeanFloat64Bits(value float64) uint64 { return float64bits(value) }

//go:noinline
func GoLeanFloat32Bits(value float32) uint32 { return float32bits(value) }

func GoLeanFloatInf(sign int) float64     { return inf(sign) }
func GoLeanFloatNaN() float64             { return nan() }
func GoLeanFloatIsNaN(value float64) bool { return isNaN(value) }
