package io

func GoLeanNopCloserWriteTo(reader Reader, writer Writer) (int64, error) {
	return (nopCloserWriterTo{Reader: reader}).WriteTo(writer)
}
