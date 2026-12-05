package io

func GoLeanMultiReaderTransfer(reader Reader, dst Writer, buffer []byte) (int64, error, int) {
	m := reader.(*multiReader)
	var n int64
	var err error
	if buffer == nil {
		n, err = m.WriteTo(dst)
	} else {
		n, err = m.writeToWithBuffer(dst, buffer)
	}
	return n, err, len(m.readers)
}
