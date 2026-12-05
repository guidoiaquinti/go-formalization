package errors

func GoLeanErrorStringError(text string, absent bool) string {
	var receiver *errorString
	if !absent {
		receiver = &errorString{s: text}
	}
	return receiver.Error()
}
