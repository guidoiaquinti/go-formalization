namespace GoLean.Go.Types.BindAndList

structure Binding where
  indices : List Int
  outcome : String

private def bindLoop (ids : List Nat) (position : Nat) (indices : List Int) : Binding :=
  match ids with
  | [] => ⟨indices, "list"⟩
  | id :: rest =>
    match indices[id]? with
    | some old =>
      if old < 0 then bindLoop rest (position + 1) (indices.set id position)
      else ⟨indices, "rebind"⟩
    | none => ⟨indices, "nil-parameter"⟩

/-- Go 1.27.0 go/types/typelists.go:89–100. The missing index token
    represents a nil type parameter. Earlier writes survive rejection. -/
def bindTParams (ids : List Nat) (indices : List Int) : Binding :=
  if ids.isEmpty then ⟨indices, "nil-list"⟩ else bindLoop ids 0 indices

theorem bindTParams_duplicate :
    (bindTParams [0, 0] [-1, -1]).indices = [0, -1] ∧
    (bindTParams [0, 0] [-1, -1]).outcome = "rebind" := ⟨rfl, rfl⟩

inductive ParamName where
  | nilPointer
  | unnamed
  | named (spelling : String) (predeclared : Bool)

/-- Go 1.27.0 go/types/typeparam.go:103 and typestring.go:301–329,
    projecting the Universe membership check. -/
def typeParamString : ParamName → Option String
  | .nilPointer => none
  | .unnamed => some "<unnamed type parameter>"
  | .named spelling predeclared =>
    some (if predeclared then spelling ++ "/* type parameter */" else spelling)

theorem typeParamString_predeclared (name : String) :
    typeParamString (.named name true) = some (name ++ "/* type parameter */") := rfl

private def renderList (elements : List (Option String)) : Option String := do
  let texts ← elements.mapM id
  return "[" ++ String.intercalate ", " texts ++ "]"

/-- Go 1.27.0 go/types/typelists.go:32–43. -/
def typeParamListString (list : Option (List ParamName)) : Option String :=
  list.bind fun elements => renderList (elements.map typeParamString)

theorem typeParamListString_nil : typeParamListString none = none := rfl

/-- Go 1.27.0 go/types/typelists.go:73–84. Element rendering is projected. -/
def typeListString (list : Option (List (Option String))) : Option String :=
  list.bind renderList

theorem typeListString_pair (a b : String) :
    typeListString (some [some a, some b]) = some ("[" ++ a ++ ", " ++ b ++ "]") := rfl

end GoLean.Go.Types.BindAndList
