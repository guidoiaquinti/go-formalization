package cmp

type goLeanReviewFloat float32
type goLeanReviewString string

func GoLeanReviewFloatIsNaN(value float32) bool {
	return isNaN(goLeanReviewFloat(value))
}

func GoLeanReviewStringIsNaN(value string) bool {
	return isNaN(goLeanReviewString(value))
}
