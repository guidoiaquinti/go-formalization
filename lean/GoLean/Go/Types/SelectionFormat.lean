import GoLean.Go.Types.PackageFormat

namespace GoLean.Go.Types.SelectionFormat

open PackageFormat (Package packagePrefix)

def builtinString (name : String) (pkg : Option Package) : String :=
  "builtin " ++ (packagePrefix pkg none).1 ++ name

inductive SelectionKind where
  | field | method | expression

private def selectionLabel : SelectionKind → String
  | .field => "field "
  | .method => "method "
  | .expression => "method expr "

/-- Combines the receiver, declared name and type-writer output for a selection. -/
def selectionString (kind : SelectionKind) (receiver name typeText : String) : String :=
  let separator := match kind with
    | .field => " "
    | _ => ""
  selectionLabel kind ++ "(" ++ receiver ++ ") " ++ name ++ separator ++ typeText

/-- Selection.String uses the supplied default-qualified type-writer output. -/
def selectionMethodString (kind : SelectionKind) (receiver name typeText : String) : String :=
  selectionString kind receiver name typeText

theorem builtinString_unsafe : builtinString "Sizeof" (some ⟨"unsafe","unsafe",[]⟩) =
    "builtin unsafe.Sizeof" := rfl
theorem selectionString_field :
    selectionString .field "*p.T" "F" "q.N" = "field (*p.T) F q.N" := rfl
theorem selectionMethodString_expression :
    selectionMethodString .expression "p.T" "M" "(p.T) int" =
      "method expr (p.T) M(p.T) int" := rfl

end GoLean.Go.Types.SelectionFormat
