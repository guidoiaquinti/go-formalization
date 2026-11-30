package template

import (
	"errors"
	"testing"
	text "text/template"
)

func TestGoLeanLookupAndEscape(t *testing.T) {
	cached := errors.New("cached escape failure")
	for _, mode := range []string{"undefined", "incomplete", "out-of-sync", "cached", "success", "fresh", "cached success"} {
		t.Run(mode, func(t *testing.T) {
			root := Must(New("root").Parse("root"))
			var target *Template
			switch mode {
			case "incomplete", "cached":
				target = root.New("target")
				if mode == "cached" {
					target.escapeErr = cached
				}
			case "out-of-sync":
				target = root.New("target")
				target.text = text.Must(text.New("target").Parse("body"))
			case "success":
				target = Must(root.New("target").Parse("body"))
			case "fresh", "cached success":
				target = Must(root.New("target").Parse("<script>"))
				if mode == "cached success" {
					target.escapeErr = escapeOK
				}
			}
			var got *Template
			var err error
			panicValue := func() (value any) {
				defer func() { value = recover() }()
				got, err = root.lookupAndEscapeTemplate("target")
				return nil
			}()
			if !root.nameSpace.escaped {
				t.Fatal("execution guard was not set")
			}
			if mode == "out-of-sync" {
				if panicValue != "html/template internal error: template escaping out of sync" {
					t.Fatalf("unexpected panic %v", panicValue)
				}
				return
			}
			if panicValue != nil {
				t.Fatalf("unexpected panic %v", panicValue)
			}
			switch mode {
			case "undefined", "incomplete":
				want := `html/template: "target" is undefined`
				if mode == "incomplete" {
					want = `html/template: "target" is an incomplete template`
				}
				if got != nil || err == nil || err.Error() != want {
					t.Fatalf("got %v, %v, want %q", got, err, want)
				}
			case "cached":
				if got != nil || err != cached {
					t.Fatalf("got %v, %v, want original cached error", got, err)
				}
			case "fresh":
				var diagnostic *Error
				if got != target || !errors.As(err, &diagnostic) || diagnostic.ErrorCode != ErrEndContext {
					t.Fatalf("got %v, %v, want target and contextual error", got, err)
				}
			default:
				if got != target || err != nil || target.escapeErr != escapeOK {
					t.Fatalf("got %v, %v, want escaped target", got, err)
				}
			}
		})
	}
}
