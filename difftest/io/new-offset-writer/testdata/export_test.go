package io

func GoLeanOffsetWriterState(value *OffsetWriter) (WriterAt, int64, int64) {
	return value.w, value.base, value.off
}
