package strconv

func GoLeanUnquotePrefix(input string, unescape bool) (string, string, error) {
	return unquote(input, unescape)
}
