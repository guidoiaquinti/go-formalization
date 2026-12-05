package io

func GoLeanTeeReaderEndpoints(value Reader) (Reader, Writer, bool) {
	tee, ok := value.(*teeReader)
	if !ok || tee == nil {
		return nil, nil, false
	}
	return tee.r, tee.w, true
}
