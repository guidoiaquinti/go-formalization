package reflect

import "math"

func GoLeanCvtComplex(source Value, target Type) (Value, uint, [2]uint64) {
	result := cvtComplex(source, target)
	if target.Kind() == Complex64 {
		z := *(*complex64)(result.ptr)
		return result, uint(result.flag), [2]uint64{uint64(math.Float32bits(real(z))), uint64(math.Float32bits(imag(z)))}
	}
	z := *(*complex128)(result.ptr)
	return result, uint(result.flag), [2]uint64{math.Float64bits(real(z)), math.Float64bits(imag(z))}
}
