package errors

func GoLeanReviewPrivateIs(err, target error, comparable bool) bool {
	return is(err, target, comparable)
}
