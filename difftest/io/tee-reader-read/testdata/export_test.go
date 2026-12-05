package io

func GoLeanTeeRead(r Reader, w Writer, p []byte) (int, error) {
	tee := teeReader{r: r, w: w}
	return tee.Read(p)
}
