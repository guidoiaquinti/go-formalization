import GoLean.Go.Doc.BaseTypeName
import GoLean.Go.Doc.LookupType

namespace GoLean.Go.Doc

structure AnonymousFieldResult where
  name : Option String
  panicked : Bool
  inserted : Option (Nat × NewNamedType)
  marked : Option Nat
  edge : Option (Nat × Bool)

private def topStar : BaseTypeExpr → Bool
  | .star _ => true
  | _ => false

private def fieldNameKey (name : String) : LookupTypeName := name.toList.map Char.toNat

private def recordFieldUpdate (name : String) (edgeMapPresent pointer : Bool)
    (id : Nat) (entry : Option NewNamedType) : AnonymousFieldResult :=
  ⟨if edgeMapPresent then some name else none, !edgeMapPresent,
    entry.map (fun entry => (id, {entry with isEmbedded := true})), some id,
    if edgeMapPresent then some (id, pointer) else none⟩

/-- Go 1.27.0, src/go/doc/reader.go:231–242. Accepts finite projected
    ASTs without typed-nil pointers. Results describe the only writes
    to the reader type map, the resolved object and the parent's edge
    map. The fresh ID is supplied by the caller. -/
def recordAnonymousField (reader : Option (Option ReaderTypeMap))
    (parentEdgeMap : Option Bool) (field : BaseTypeExpr) (fresh : Nat) : AnonymousFieldResult :=
  let (name, imported) := baseTypeName field
  let unchanged := AnonymousFieldResult.mk (some name) false none none none
  match parentEdgeMap with
  | none => unchanged
  | some edges =>
    if imported then unchanged else
    match lookupType (fieldNameKey name) reader with
    | .error () => ⟨none, true, none, none, none⟩
    | .ok .nil => unchanged
    | .ok (.existing id) => recordFieldUpdate name edges (topStar field) id none
    | .ok (.inserted entry) => recordFieldUpdate name edges (topStar field) fresh (some entry)

theorem recordAnonymousField_skip (reader : Option (Option ReaderTypeMap))
    (parent : Option Bool) (field : BaseTypeExpr) (fresh : Nat)
    (skip : parent = none ∨ (baseTypeName field).2 = true) :
    recordAnonymousField reader parent field fresh =
      ⟨some (baseTypeName field).1, false, none, none, none⟩ := by
  rcases skip with absent | imported
  · simp [recordAnonymousField, absent]
  · cases parent <;> simp [recordAnonymousField, imported]

theorem recordAnonymousField_local (reader : Option (Option ReaderTypeMap))
    (edges : Bool) (field : BaseTypeExpr) (fresh : Nat)
    (localName : (baseTypeName field).2 = false) :
    let name := (baseTypeName field).1
    let ptr := match field with | .star _ => true | _ => false
    recordAnonymousField reader (some edges) field fresh =
      match lookupType (fieldNameKey name) reader with
      | .error () => ⟨none, true, none, none, none⟩
      | .ok .nil => ⟨some name, false, none, none, none⟩
      | .ok (.existing id) =>
        if edges then ⟨some name, false, none, some id, some (id, ptr)⟩
        else ⟨none, true, none, some id, none⟩
      | .ok (.inserted entry) =>
        let newEntry := {entry with isEmbedded := true}
        if edges then ⟨some name, false, some (fresh, newEntry), some fresh, some (fresh, ptr)⟩
        else ⟨none, true, some (fresh, newEntry), some fresh, none⟩ := by
  simp only [recordAnonymousField, localName, Bool.false_eq_true, ↓reduceIte]
  cases lookupType (fieldNameKey (baseTypeName field).1) reader with
  | error => rfl
  | ok result => cases result <;> cases edges <;> cases field <;> rfl

end GoLean.Go.Doc
