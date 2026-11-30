package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"os"
	"runtime"
)

func main() {
	replay := flag.Bool("replay", false, "expect the pinned disagreement")
	flag.Parse()
	fmt.Printf("%s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	failures := 0
	page := template.Must(template.New("attr").Parse(`<div title="{{.}}"></div>`))
	for _, c := range []struct{ input, want, pinned string }{
		{`<textarea>a &lt; b</textarea>`, `<div title="a &lt; b"></div>`, `<div title="a &lt; b"></div>`},
		{`<textarea>a < b</textarea>`, `<div title="a &lt; b"></div>`, `<div title="a "></div>`},
		{`<textarea>a < b < c</textarea>`, `<div title="a &lt; b &lt; c"></div>`, `<div title="a &lt; b "></div>`},
	} {
		var out bytes.Buffer
		if err := page.Execute(&out, template.HTML(c.input)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		got := out.String()
		fmt.Printf("%q: expected %q, observed %q\n", c.input, c.want, got)
		want := c.want
		if *replay {
			want = c.pinned
		}
		if got != want {
			failures++
		}
	}
	if failures > 0 {
		os.Exit(1)
	}
}
