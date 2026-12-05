package fmt

func GoLeanFmtBufferWrite(dst, data []byte, r rune, c byte, reserve int) ([]string, [2]int, [2]error) {
	fresh := func() buffer {
		if len(dst)+reserve == 0 {
			return nil
		}
		buf := make(buffer, len(dst), len(dst)+reserve)
		copy(buf, dst)
		return buf
	}
	slice, text, single, scalar := fresh(), fresh(), fresh(), fresh()
	slice.write(data)
	text.writeString(string(data))
	single.writeByte(c)
	scalar.writeRune(r)

	writer := pp{buf: fresh()}
	stringWriter := pp{buf: fresh()}
	n, err := writer.Write(data)
	m, stringErr := stringWriter.WriteString(string(data))
	return []string{string(slice), string(text), string(single), string(scalar),
		string(writer.buf), string(stringWriter.buf)}, [2]int{n, m}, [2]error{err, stringErr}
}
