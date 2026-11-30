package template

import (
	"errors"
	"testing"
)

func TestGoLeanTemplateEscape(t *testing.T) {
	for _, mode := range []string{"incomplete", "fresh success", "fresh failure", "cached failure", "cached success"} {
		t.Run(mode, func(t *testing.T) {
			root := New("root")
			cached := errors.New("cached error")
			switch mode {
			case "fresh success":
				Must(root.Parse("plain"))
			case "fresh failure":
				Must(root.Parse("<script>"))
			case "cached failure":
				root.escapeErr = cached
			case "cached success":
				root.escapeErr = escapeOK
			}
			err := root.escape()
			if !root.nameSpace.escaped {
				t.Fatal("execution guard not set")
			}
			switch mode {
			case "incomplete":
				if err == nil || err.Error() != `template: "root" is an incomplete or empty template` || root.escapeErr != nil {
					t.Fatalf("got %v, cache %v", err, root.escapeErr)
				}
			case "fresh failure":
				var diag *Error
				if !errors.As(err, &diag) || diag.ErrorCode != ErrEndContext ||
					root.escapeErr != err || root.escape() != err {
					t.Fatalf("unexpected contextual error or cache: %v, %v", err, root.escapeErr)
				}
			case "cached failure":
				if err != cached || root.escapeErr != cached {
					t.Fatalf("got %v, cache %v, want cached error", err, root.escapeErr)
				}
			default:
				if err != nil || root.escapeErr != escapeOK || root.escape() != nil {
					t.Fatalf("got %v, cache %v, want success", err, root.escapeErr)
				}
			}
		})
	}
}
