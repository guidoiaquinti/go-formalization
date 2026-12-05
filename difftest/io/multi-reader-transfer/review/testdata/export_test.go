package io

// GoLeanMultiReaderSlots exposes the reader slots for the retention check.
func GoLeanMultiReaderSlots(reader Reader) []Reader { return reader.(*multiReader).readers }
