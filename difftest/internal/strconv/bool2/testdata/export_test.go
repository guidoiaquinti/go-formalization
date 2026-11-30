package strconv

func GoLeanBool2[T ~int | ~uint32 | ~uint64](value bool) T {
	return bool2[T](value)
}
