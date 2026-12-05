namespace GoLean.Go.Doc

structure TypeParamIdent where
  name : List UInt8
  identity : Nat
  deriving BEq

/-- Flatten field names in traversal order. A nil field or identifier
    contributes a nil entry, which panics only if the search reaches it. -/
def typeParamNames (fields : Option (List (Option (List (Option TypeParamIdent))))) :
    List (Option TypeParamIdent) :=
  (fields.getD []).flatMap fun field => field.getD [none]

def lookupTypeParam (name : List UInt8) :
    List (Option TypeParamIdent) → Except Unit (Option Nat)
  | [] => .ok none
  | none :: _ => .error ()
  | some id :: rest =>
    if id.name == name then .ok (some id.identity) else lookupTypeParam name rest

private def decisiveTypeParam (name : List UInt8) : Option TypeParamIdent → Bool
  | none => true
  | some id => id.name == name

theorem lookupTypeParam_first (name : List UInt8) (names : List (Option TypeParamIdent)) :
    lookupTypeParam name names =
      match names.find? (decisiveTypeParam name) with
      | none => .ok none
      | some none => .error ()
      | some (some id) => .ok (some id.identity) := by
  induction names with
  | nil => rfl
  | cons head tail ih =>
    cases head with
    | none => rfl
    | some id =>
      cases equal : id.name == name <;>
        simp [lookupTypeParam, decisiveTypeParam, equal, ih]

theorem lookupTypeParam_nil (name : List UInt8) :
    lookupTypeParam name (typeParamNames none) = .ok none := rfl

end GoLean.Go.Doc
