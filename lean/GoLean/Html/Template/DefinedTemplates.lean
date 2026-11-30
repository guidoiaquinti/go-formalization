import GoLean.Strconv.QuoteString

namespace GoLean.Html.Template

-- Entries are in the associated text-template map's iteration order.
-- none represents a template with no tree or with no root.
-- https://github.com/golang/go/blob/go1.27.0/src/html/template/template.go#L168-L174
-- https://github.com/golang/go/blob/go1.27.0/src/text/template/exec.go#L232-L251
def definedTemplates (entries : List (Option (List Nat))) : List Nat :=
  let names := entries.filterMap id
  match names with
  | [] => []
  | first :: rest =>
    ("; defined templates are: ".toList.map Char.toNat) ++
    GoLean.Strconv.QuoteString.quote first ++
    rest.flatMap (fun name => [44, 32] ++ GoLean.Strconv.QuoteString.quote name)

theorem definedTemplates_undefined (entries : List (Option (List Nat))) :
    definedTemplates (none :: entries) = definedTemplates entries := rfl

theorem definedTemplates_empty : definedTemplates [] = [] := rfl

end GoLean.Html.Template
