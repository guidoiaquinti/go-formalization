package io

func GoLeanCopyBuffer(dst Writer, src Reader, scratch []byte) (int64, error) {
	return copyBuffer(dst, src, scratch)
}
