package fmt

import "reflect"

func GoLeanFmtGetField(index int, addressable bool, n int) (result string) {
	var nilPointer *int
	v := struct {
		Integer        int
		integer        int
		Nil            any
		Number         any
		number         any
		TypedNil       any
		Pointer        *int
		wrappedPointer any
	}{n, n, nil, n, n, nilPointer, &n, &n}
	value := reflect.ValueOf(v)
	if addressable {
		value = reflect.ValueOf(&v).Elem()
	}
	defer func() {
		if p := recover(); p != nil {
			if message, ok := p.(string); !ok || message != "reflect: Field index out of range" {
				panic(p)
			}
			result = "panic"
		}
	}()
	field := getField(value, index)
	kind := field.Kind()
	var number int64
	var isNil bool
	switch kind {
	case reflect.Int:
		number = field.Int()
	case reflect.Pointer:
		isNil = field.IsNil()
		if !isNil {
			number = field.Elem().Int()
		}
	case reflect.Interface:
		isNil = field.IsNil()
	}
	return Sprintf("%s,%t,%d,%t,%t", kind.String(), isNil, number, field.CanAddr(), field.CanInterface())
}
