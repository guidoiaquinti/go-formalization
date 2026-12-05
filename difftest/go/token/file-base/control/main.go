package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"path/filepath"
	"runtime"
	"strconv"
)

type metadata struct {
	name string
	base int
	size int
}

func observe(f *token.File) metadata {
	return metadata{f.Name(), f.Base(), f.Size()}
}

func exercise(read func(*token.File) metadata) int {
	const raw = "src/one \x00é\xff.go"
	set := token.NewFileSet()
	first := set.AddFile(raw, 41, 5)
	first.AddLine(3)
	first.AddLineColumnInfo(0, "remapped.go", 90, 7)
	empty := set.AddFile("", -1, 0)
	third := set.AddFile("folder/leaf.go", -1, 10)
	if !third.SetLines([]int{0, 3, 7}) {
		log.Fatal("invalid fixture lines")
	}
	wide := token.NewFileSet().AddFile("wide.go", math.MaxInt-10, 7)
	fixtures := []struct {
		file *token.File
		want metadata
	}{
		{new(token.File), metadata{"", 0, 0}},
		{first, metadata{raw, 41, 5}},
		{empty, metadata{"", 47, 0}},
		{third, metadata{"folder/leaf.go", 48, 10}},
		{wide, metadata{"wide.go", math.MaxInt - 10, 7}},
	}
	failures := 0
	for _, w := range fixtures {
		if read(w.file) != w.want {
			failures++
		}
	}
	set.RemoveFile(first)
	if read(first) != (metadata{raw, 41, 5}) {
		failures++
	}
	return failures
}

func nilPanics(read func(*token.File)) (panicked bool) {
	defer func() { _, panicked = recover().(runtime.Error) }()
	read(nil)
	return false
}

func main() {
	narrow := 0
	if strconv.IntSize == 64 {
		narrow = 1
	}
	controls := []struct {
		name string
		run  func(*token.File) metadata
		want int
	}{
		{"pinned accessors", observe, 0},
		{"base from size", func(f *token.File) metadata { m := observe(f); m.base = f.Size(); return m }, 5},
		{"base truncated to int32", func(f *token.File) metadata { m := observe(f); m.base = int(int32(f.Base())); return m }, narrow},
		{"name from adjusted position", func(f *token.File) metadata {
			m := observe(f)
			m.name = f.PositionFor(f.Pos(0), true).Filename
			return m
		}, 2},
		{"name from basename", func(f *token.File) metadata {
			m := observe(f)
			if m.name != "" {
				m.name = filepath.Base(m.name)
			}
			return m
		}, 3},
		{"size from line count", func(f *token.File) metadata { m := observe(f); m.size = f.LineCount(); return m }, 5},
	}
	for _, control := range controls {
		got := exercise(control.run)
		if got != control.want {
			log.Fatalf("%s: %d mismatches, want %d", control.name, got, control.want)
		}
		fmt.Printf("%s: %d mismatches\n", control.name, got)
	}
	for _, control := range []struct {
		name string
		run  func(*token.File)
	}{
		{"Base", func(f *token.File) { _ = f.Base() }},
		{"Name", func(f *token.File) { _ = f.Name() }},
		{"Size", func(f *token.File) { _ = f.Size() }},
	} {
		if !nilPanics(control.run) || nilPanics(func(*token.File) {}) {
			log.Fatalf("%s: expected runtime panic and rejection of nil-tolerant mutant", control.name)
		}
	}
}
