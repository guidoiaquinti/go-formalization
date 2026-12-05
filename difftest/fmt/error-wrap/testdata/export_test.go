package fmt

func GoLeanWrapAccessors(message string, mask, slice int, errs []error) (string, error, string, []error) {
	single := &wrapError{msg: message}
	if mask&1 != 0 {
		single.err = errs[0]
	}
	multiple := &wrapErrors{msg: message}
	switch slice {
	case 1:
		multiple.errs = []error{}
	case 2:
		multiple.errs = []error{nil, errs[0], errs[1]}
	}
	return single.Error(), single.Unwrap(), multiple.Error(), multiple.Unwrap()
}

func GoLeanPrivateErrorf(format string, args ...any) error {
	return errorf(format, args...)
}
