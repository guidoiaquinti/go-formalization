package main

import (
	"fmt"
	"log"
	"path"
)

func main() {
	for _, f := range []struct {
		input, dir, file, base, ext string
	}{
		{"", "", "", ".", ""},
		{"///", "///", "", "/", ""},
		{"dir.with.dot/file", "dir.with.dot/", "file", "file", ""},
		{"dir/name.tar.gz///", "dir/name.tar.gz///", "", "name.tar.gz", ""},
		{"dir/.profile", "dir/", ".profile", ".profile", ".profile"},
		{"C:\\folder\\file.", "", "C:\\folder\\file.", "C:\\folder\\file.", "."},
		{"\xff/\x00.\xfe", "\xff/", "\x00.\xfe", "\x00.\xfe", ".\xfe"},
	} {
		dir, file := path.Split(f.input)
		if dir != f.dir || file != f.file || dir+file != f.input {
			log.Fatalf("Split(%q) = (%q, %q), want (%q, %q)", f.input, dir, file, f.dir, f.file)
		}
		if base := path.Base(f.input); base != f.base {
			log.Fatalf("Base(%q) = %q, want %q", f.input, base, f.base)
		}
		if ext := path.Ext(f.input); ext != f.ext {
			log.Fatalf("Ext(%q) = %q, want %q", f.input, ext, f.ext)
		}
	}
	fmt.Println("Seven path fixtures passed for Split, Base and Ext")
}
