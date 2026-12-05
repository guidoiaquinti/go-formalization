package fmtsort

import "reflect"

func GoLeanCompare(a, b reflect.Value) int            { return compare(a, b) }
func GoLeanNilCompare(a, b reflect.Value) (int, bool) { return nilCompare(a, b) }
