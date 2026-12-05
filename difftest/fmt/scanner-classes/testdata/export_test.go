package fmt

func GoLeanFmtScannerClasses(r rune, text string) (bool, bool, int, bool, int, bool) {
	digit, ok := hexDigit(r)
	return isSpace(r), notSpace(r), indexRune(text, r), hasX(text), digit, ok
}
