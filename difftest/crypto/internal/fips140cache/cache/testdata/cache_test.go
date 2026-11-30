package fips140cache

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"weak"
)

type goLeanCacheCommand struct{ Op, Key, Check, Create, Value int }
type goLeanCacheFixture struct {
	Commands []goLeanCacheCommand
	Want     string
}

type goLeanCacheKey struct{ marker *int }
type goLeanCacheValue struct{ id int }

var goLeanCacheErr = errors.New("fixture error")

func goLeanCacheValueID(v *goLeanCacheValue) int {
	if v == nil {
		return 0
	}
	return v.id
}

func goLeanCacheGet(cache *Cache[goLeanCacheKey, goLeanCacheValue], key *goLeanCacheKey,
	cmd goLeanCacheCommand, values []*goLeanCacheValue) (receipt string) {
	status, checked, called, value := "ok", "-", false, 0
	defer func() {
		if p := recover(); p != nil {
			switch p {
			case "fixture check":
				status = "panic:check"
			case "fixture new":
				status = "panic:new"
			case "runtime.AddCleanup: ptr is nil":
				status = "panic:cleanup"
			default:
				panic(p)
			}
		}
		receipt = fmt.Sprintf("%s:%d:%s:%t", status, value, checked, called)
	}()
	got, err := cache.Get(key, func() (*goLeanCacheValue, error) {
		called = true
		switch cmd.Create {
		case 1:
			return values[cmd.Value], goLeanCacheErr
		case 2:
			panic("fixture new")
		default:
			return values[cmd.Value], nil
		}
	}, func(v *goLeanCacheValue) bool {
		if checked != "-" {
			panic("check callback called twice")
		}
		checked = strconv.Itoa(goLeanCacheValueID(v))
		if cmd.Check == 2 {
			panic("fixture check")
		}
		return cmd.Check == 1
	})
	value = goLeanCacheValueID(got)
	switch err {
	case nil:
	case goLeanCacheErr:
		status = "error"
	default:
		panic(err)
	}
	return ""
}

func TestGoLeanFipsCache(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_FIPS_CACHE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	values := []*goLeanCacheValue{nil, {id: 1}, {id: 2}, {id: 3}}
	for n := 0; ; n++ {
		var row goLeanCacheFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		keys := []*goLeanCacheKey{nil, {marker: new(int)}, {marker: new(int)}, {marker: new(int)}}
		cache := new(Cache[goLeanCacheKey, goLeanCacheValue])
		snapshot := func() string {
			var parts []string
			for _, key := range keys {
				if v, found := cache.m.Load(weak.Make(key)); found {
					id := goLeanCacheValueID(v.(*goLeanCacheValue))
					if v != values[id] {
						t.Fatal("cache replaced the value pointer")
					}
					parts = append(parts, strconv.Itoa(id))
				} else {
					parts = append(parts, "-")
				}
			}
			return strings.Join(parts, ",")
		}
		var results []string
		for _, cmd := range row.Commands {
			status := "evict"
			if cmd.Op == 0 {
				cache.evict(weak.Make(keys[cmd.Key]))
			} else {
				status = goLeanCacheGet(cache, keys[cmd.Key], cmd, values)
			}
			results = append(results, status+":"+snapshot())
		}
		runtime.KeepAlive(keys)
		if got := strings.Join(results, "|"); got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
