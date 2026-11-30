import GoLean.Html.Template.ReadFileFS

namespace GoLean.Html.Template

-- On Unix filepath.Base is slash-based, as is path.Base.
-- https://github.com/golang/go/blob/go1.27.0/src/html/template/template.go#L521-L525
-- https://github.com/golang/go/blob/go1.27.0/src/internal/filepathlite/path.go#L225-L258
def readFileOS (read : List Nat → α) (file : List Nat) : List Nat × α :=
  readFileFS read file

theorem readFileOS_forwards (read : List Nat → α) (file : List Nat) :
    (readFileOS read file).2 = read file := rfl

theorem readFileOS_empty (read : List Nat → α) :
    readFileOS read [] = ([46], read []) := rfl

end GoLean.Html.Template
