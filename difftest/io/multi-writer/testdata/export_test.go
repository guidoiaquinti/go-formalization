package io

func GoLeanMultiWriterList(value Writer) []Writer { return value.(*multiWriter).writers }

func GoLeanMultiWrite(value Writer, bytes []byte, asString bool) (int, error) {
	m := value.(*multiWriter)
	if asString {
		return m.WriteString(string(bytes))
	}
	return m.Write(bytes)
}
