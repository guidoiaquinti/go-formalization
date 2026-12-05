package runtime

func GoLeanRuntimeErrorString(text string) string { return errorString(text).Error() }
func GoLeanRuntimePlainError(text string) string  { return plainError(text).Error() }

var GoLeanRuntimeItoa = itoa
