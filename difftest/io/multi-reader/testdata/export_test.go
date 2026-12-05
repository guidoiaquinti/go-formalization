package io

func GoLeanMultiRead(reader Reader, p []byte) (int, error, int) {
	m := reader.(*multiReader)
	n, err := m.Read(p)
	return n, err, len(m.readers)
}

func GoLeanMultiReaderList(reader Reader) []Reader { return reader.(*multiReader).readers }

func GoLeanEOFRead(p []byte) (int, error) { return (eofReader{}).Read(p) }
