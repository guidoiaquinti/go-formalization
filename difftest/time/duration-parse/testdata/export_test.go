package time

func GoLeanDurationDiagnostic(input, msg string) (string, string) {
	return quote(input), (&parseDurationError{msg, input}).Error()
}
