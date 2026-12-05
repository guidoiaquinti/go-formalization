package io

func GoLeanNopCloserReader(wrapper ReadCloser) (Reader, bool) {
	switch wrapped := wrapper.(type) {
	case nopCloser:
		return wrapped.Reader, true
	case nopCloserWriterTo:
		return wrapped.Reader, true
	default:
		return nil, false
	}
}

func GoLeanPlainNopClose(wrapper ReadCloser) (error, bool) {
	plain, ok := wrapper.(nopCloser)
	if !ok {
		return nil, false
	}
	return plain.Close(), true
}

func GoLeanWriterToNopClose(wrapper ReadCloser) (error, bool) {
	fast, ok := wrapper.(nopCloserWriterTo)
	if !ok {
		return nil, false
	}
	return fast.Close(), true
}

func GoLeanZeroWriterToNopClose() error {
	return (nopCloserWriterTo{}).Close()
}
