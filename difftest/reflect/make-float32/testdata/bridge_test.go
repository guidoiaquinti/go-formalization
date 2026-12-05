package reflect

import "math"

func GoLeanMakeFloat32(source Value, bits uint32, target Type) (Value, uint, uint32) {
	result := makeFloat32(source.flag.ro(), math.Float32frombits(bits), target)
	return result, uint(result.flag), math.Float32bits(*(*float32)(result.ptr))
}
