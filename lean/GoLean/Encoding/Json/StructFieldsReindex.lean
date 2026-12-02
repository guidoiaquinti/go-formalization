namespace GoLean.Encoding.Json

structure FieldPath where
  first : Nat
  tail : List Nat

/-- Go 1.27.0 encoding/json/v2/fields.go:45–59.
Field construction supplies a nonempty index path. An empty tail is
represented by none, corresponding to the nil Go slice. -/
def structFieldsReindex (flattened : List FieldPath) (fallback : Option FieldPath) :
    List (Nat × Option (List Nat)) × Option (Nat × Option (List Nat)) :=
  let split (path : FieldPath) :=
    (path.first, if path.tail.isEmpty then none else some path.tail)
  (flattened.map split, fallback.map split)

theorem structFieldsReindex_singleton (index : Nat) (rest : List FieldPath)
    (fallback : Option FieldPath) :
    (structFieldsReindex (⟨index, []⟩ :: rest) fallback).1.head? = some (index, none) := rfl

theorem structFieldsReindex_fallbackTail (first second : Nat) (tail : List Nat)
    (fields : List FieldPath) :
    (structFieldsReindex fields (some ⟨first, second :: tail⟩)).2 =
      some (first, some (second :: tail)) := rfl

end GoLean.Encoding.Json
