package errors

func GoLeanJoinErrorUnwrap(stored []error, absent bool) []error {
	var receiver *joinError
	if !absent {
		receiver = &joinError{errs: stored}
	}
	return receiver.Unwrap()
}
