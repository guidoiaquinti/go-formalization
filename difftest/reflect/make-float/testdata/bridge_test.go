package reflect

import "math"

func GoLeanMakeFloat(source Value, bits uint64, target Type) (Value, uint, uint64) {
	result := makeFloat(source.flag.ro(), math.Float64frombits(bits), target)
	if target.Kind() == Float32 {
		return result, uint(result.flag), uint64(math.Float32bits(*(*float32)(result.ptr)))
	}
	return result, uint(result.flag), math.Float64bits(*(*float64)(result.ptr))
}
