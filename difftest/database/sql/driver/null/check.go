package main

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math/rand"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	kind             int
	value            int64
	failure, missing bool
}

type converter func(any) (driver.Value, error)

func (f converter) ConvertValue(v any) (driver.Value, error) { return f(v) }

func (p profile) input() any {
	switch p.kind {
	case 0:
		return nil
	case 1:
		return (*int64)(nil)
	default:
		return p.value
	}
}

func exercise(p profile, reject bool) (result string) {
	sentinel := errors.New("delegate error")
	calls := 0
	var delegate driver.ValueConverter
	if !p.missing {
		delegate = converter(func(input any) (driver.Value, error) {
			calls++
			if input != p.input() {
				panic("converted input before delegation")
			}
			if p.failure {
				return p.value, sentinel
			}
			return p.value, nil
		})
	}
	defer func() {
		if failure := recover(); failure != nil {
			if p.kind == 0 || !p.missing {
				panic(failure)
			}
			result = "panic"
		}
	}()
	var wrapper driver.ValueConverter = driver.Null{Converter: delegate}
	if reject {
		wrapper = driver.NotNull{Converter: delegate}
	}
	got, err := wrapper.ConvertValue(p.input())
	if calls == 0 && got == nil {
		if err == nil {
			return "nil"
		}
		if err.Error() == "nil value not allowed" {
			return "reject"
		}
	}
	if err != nil && err != sentinel {
		return "unexpected error: " + err.Error()
	}
	return fmt.Sprintf("%v:%t:%d", got, err != nil, calls)
}

func main() {
	var edges []profile
	for kind := range 3 {
		for failure := range 2 {
			for missing := range 2 {
				edges = append(edges, profile{kind, -1, failure != 0, missing != 0})
			}
		}
	}
	check.CompareSamples("godiff-sql-driver-null", edges, func(r *rand.Rand, _ int) profile {
		return profile{r.Intn(3), int64(r.Uint64()), r.Intn(2) != 0, r.Intn(2) != 0}
	}, func(p profile) string {
		bit := func(v bool) int {
			if v {
				return 1
			}
			return 0
		}
		return fmt.Sprintf("%d %d %d %d", p.kind, p.value, bit(p.failure), bit(p.missing))
	}, func(p profile) string {
		return exercise(p, false) + " " + exercise(p, true)
	}, func(p profile) string {
		if p.kind == 0 {
			return "nil reject"
		}
		if p.missing {
			return "panic panic"
		}
		result := fmt.Sprintf("%d:%t:1", p.value, p.failure)
		return result + " " + result
	})
}
