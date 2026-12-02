namespace GoLean.Encoding.Json

structure StructFieldCandidate where
  name : String
  path : List Nat
  explicitName : Bool

private def fieldPriority (field : StructFieldCandidate) : Nat × Nat :=
  (field.path.length, if field.explicitName then 0 else 1)

private def dominantField (name : String) (fields : List StructFieldCandidate) :
    Option StructFieldCandidate :=
  match (fields.filter (fun field => field.name == name)).mergeSort
      (fun a b =>
        let (ad, atag) := fieldPriority a
        let (bd, btag) := fieldPriority b
        ad < bd || (ad == bd && atag ≤ btag)) with
  | [] => none
  | [field] => some field
  | first :: second :: _ =>
    if fieldPriority first != fieldPriority second then some first else none

/-- Field selection and numbering in Go 1.27.0 fields.go:285–353.
Reflection traversal supplies candidates in breadth-first order. Each
candidate path is unique. Fallback paths are supplied in depth order. -/
def makeStructFields (fields : List StructFieldCandidate) (fallbacks : List (List Nat)) :
    List (Nat × StructFieldCandidate) × Option (List Nat) :=
  let surviving := fields.filter fun candidate =>
    (dominantField candidate.name fields).any (fun field => field.path == candidate.path)
  let numbered := surviving.zipIdx.map fun (field, id) => (id, field)
  let flattened := numbered.mergeSort fun a b => compare a.2.path b.2.path != .gt
  let fallback := match fallbacks with
    | [] => none
    | [only] => some only
    | first :: second :: _ => if first.length != second.length then some first else none
  (flattened, fallback)

theorem makeStructFields_fallbackTie (fields : List StructFieldCandidate)
    (first second : List Nat) (rest : List (List Nat)) (same : first.length = second.length) :
    (makeStructFields fields (first :: second :: rest)).2 = none := by
  simp [makeStructFields, same]

theorem makeStructFields_shallowerFallback (fields : List StructFieldCandidate)
    (first second : List Nat) (rest : List (List Nat)) (shallower : first.length < second.length) :
    (makeStructFields fields (first :: second :: rest)).2 = some first := by
  simp [makeStructFields, Nat.ne_of_lt shallower]

end GoLean.Encoding.Json
