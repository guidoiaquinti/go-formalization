package cmp

func GoLeanIsNaN[T Ordered](x T) bool { return isNaN(x) }
