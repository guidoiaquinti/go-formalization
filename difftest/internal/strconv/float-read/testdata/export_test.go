package strconv

import "math"

var (
	GoLeanReadFloat        = readFloat
	GoLeanAtOf32           = atof32
	GoLeanAtOf64           = atof64
	GoLeanParseFloatPrefix = parseFloatPrefix
	GoLeanAtOf32Exact      = atof32exact
	GoLeanAtOf64Exact      = atof64exact
)

func GoLeanParseFloat32(d uint64, p int, negative bool) (float32, error) {
	var sign uint32
	if negative {
		sign = 1 << 31
	}
	return parseFloat32(d, p, sign)
}

func GoLeanParseFloat64(d uint64, p int, negative bool) (float64, error) {
	var sign uint64
	if negative {
		sign = 1 << 63
	}
	return parseFloat64(d, p, sign)
}

func GoLeanAtOfHex(d uint64, p int, negative, trunc, narrow bool) (uint64, error) {
	info := &float64info
	if narrow {
		info = &float32info
	}
	f, err := atofHex("", info, d, p, negative, trunc)
	if narrow {
		return uint64(math.Float32bits(float32(f))), err
	}
	return math.Float64bits(f), err
}

func GoLeanDecimalFloatBits(digits string, dp int, neg, narrow bool) (uint64, bool) {
	d := decimal{nd: len(digits), dp: dp, neg: neg}
	copy(d.d[:], digits)
	info := &float64info
	if narrow {
		info = &float32info
	}
	return d.floatBits(info)
}

func GoLeanSwapOptimize(value bool) bool {
	before := optimize
	optimize = value
	return before
}
