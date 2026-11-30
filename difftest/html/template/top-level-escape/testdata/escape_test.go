package template

import (
	"errors"
	"testing"
	"text/template/parse"
)

func TestGoLeanTopLevelEscape(t *testing.T) {
	for _, mode := range []string{"success", "end", "prior", "missing"} {
		t.Run(mode, func(t *testing.T) {
			source := "body"
			if mode == "end" {
				source = "<script>"
			}
			root := Must(New("root").Parse(source))
			oldTree := root.text.Tree
			node := new(parse.TextNode)
			root.esc.textNodeEdits[node] = []byte("committed")
			name := "root"
			prior := &Error{ErrorCode: ErrBranchEnd, Name: "old", Description: "prior"}
			switch mode {
			case "success":
				root.Tree = nil
			case "prior":
				root.esc.output[name] = context{state: stateText, err: prior}
			case "missing":
				name = "missing"
			}
			err := escapeTemplate(root, oldTree.Root, name)
			if mode == "success" {
				if err != nil || root.escapeErr != escapeOK || root.Tree != oldTree ||
					string(node.Text) != "committed" || len(root.esc.textNodeEdits) != 0 {
					t.Fatalf("wrong success or commit state: err %v, cache %v", err, root.escapeErr)
				}
				return
			}
			var diagnostic *Error
			if !errors.As(err, &diagnostic) || diagnostic.Name != name ||
				len(node.Text) != 0 || string(root.esc.textNodeEdits[node]) != "committed" {
				t.Fatalf("wrong error or pending state: %v", err)
			}
			switch mode {
			case "missing":
				if diagnostic.ErrorCode != ErrNoSuchTemplate || root.escapeErr != nil ||
					root.Tree != oldTree || root.text.Tree != oldTree {
					t.Fatalf("wrong missing-template state: %v", err)
				}
			case "end", "prior":
				if root.escapeErr != err || root.Tree != nil || root.text.Tree != nil ||
					(mode == "end" && diagnostic.ErrorCode != ErrEndContext) ||
					(mode == "prior" && diagnostic != prior) {
					t.Fatalf("wrong failure state: %v", err)
				}
			}
		})
	}
}
