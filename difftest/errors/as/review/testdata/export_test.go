package errors

import "internal/reflectlite"

func GoLeanReviewAsSearch(err error, target any) bool {
	value := reflectlite.ValueOf(target)
	return as(err, target, value, value.Type().Elem())
}

func GoLeanReviewAsTypeSearch[E error](err error, slot **E) (E, bool) {
	return asType(err, slot)
}
