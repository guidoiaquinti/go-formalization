import GoLean.Go.Types.ObjectID

namespace GoLean.Go.Types.ScopeDisplay

structure Entry where
  name : String
  identity : Nat
  text : String

private def entriesInOrder (entries : List Entry) : List Entry :=
  entries.mergeSort (fun a b => decide (a.name ≤ b.name))

private def bytes (text : String) : List Nat := text.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 go/types/scope.go:78–86, given resolved entries. -/
def lookupIgnoringCase (entries : List Entry) (name : String) (exportedOnly : Bool) : List Nat :=
  (entriesInOrder entries).filterMap fun e =>
    if (!exportedOnly || GoLean.Go.Types.ObjectID.isExported (bytes e.name)) &&
        GoLean.Strings.equalFold (bytes e.name) (bytes name)
    then some e.identity else none

theorem lookupIgnoringCase_empty (name : String) (exportedOnly : Bool) :
    lookupIgnoringCase [] name exportedOnly = [] := by simp [lookupIgnoringCase, entriesInOrder]

inductive Scope where
  | node (address comment : String) (entries : List Entry) (children : List Scope)

private def renderScope (recurse : Bool) : Nat → Nat → Scope → String
  | 0, _, _ => ""
  | remaining + 1, depth, .node address comment entries children =>
    let indent := String.join (List.replicate depth ".  ")
    let header := indent ++ comment ++ " scope " ++ address ++ " {\n"
    let entries := String.join ((entriesInOrder entries).map (fun e => indent ++ ".  " ++ e.text ++ "\n"))
    let children := if recurse then String.join (children.map (renderScope recurse remaining (depth + 1))) else ""
    header ++ entries ++ children ++ indent ++ "}\n"

/-- Go 1.27.0 go/types/scope.go:137–155. Address strings project observed
    pointers. The model uses a depth budget for the stated finite trees. -/
def writeTo (scope : Scope) (depth : Int) (recurse : Bool) : Option String :=
  if depth < 0 then none else some (renderScope recurse 3 depth.toNat scope)

theorem writeTo_negative (scope : Scope) (depth : Int) (recurse : Bool) (h : depth < 0) :
    writeTo scope depth recurse = none := by simp [writeTo, h]

/-- Go 1.27.0 go/types/scope.go:158–162. -/
def scopeString (scope : Scope) : Option String := writeTo scope 0 false

theorem scopeString_ignores_children (addr comment : String) (entries : List Entry)
    (children : List Scope) :
    scopeString (.node addr comment entries children) = scopeString (.node addr comment entries []) := rfl

end GoLean.Go.Types.ScopeDisplay
