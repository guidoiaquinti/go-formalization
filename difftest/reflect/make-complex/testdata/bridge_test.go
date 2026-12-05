package reflect

import "math"

func GoLeanMakeComplex(source Value, re, im uint64, target Type) (Value, uint, [2]uint64) {
	input := complex(math.Float64frombits(re), math.Float64frombits(im))
	result := makeComplex(source.flag.ro(), input, target)
	if target.Kind() == Complex64 {
		z := *(*complex64)(result.ptr)
		return result, uint(result.flag), [2]uint64{uint64(math.Float32bits(real(z))), uint64(math.Float32bits(imag(z)))}
	}
	z := *(*complex128)(result.ptr)
	return result, uint(result.flag), [2]uint64{math.Float64bits(real(z)), math.Float64bits(imag(z))}
}
