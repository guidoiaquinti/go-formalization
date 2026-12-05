package reflect

import "iter"

type GoLeanRangeInteger interface {
	int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64 | uintptr
}

type GoLeanRangeBound interface{ int64 | uint64 }

func GoLeanRangeNum[T GoLeanRangeInteger, N GoLeanRangeBound](n N, target Type) iter.Seq[Value] {
	return rangeNum[T](n, target)
}
