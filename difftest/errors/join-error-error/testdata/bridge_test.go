package errors

func GoLeanJoinErrorError(children []error, absent bool) string {
	var receiver *joinError
	if !absent {
		receiver = &joinError{errs: children}
	}
	return receiver.Error()
}
