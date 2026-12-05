namespace GoLean.Encoding.Gob

inductive StructDisplayDescriptor where
  | leaf (display : String)
  | struct (name : String) (fields : List (String × Nat))

private def appendStructField (render : Nat → List Nat → Option (String × List Nat))
    (accumulated : String × List Nat) (field : String × Nat) : Option (String × List Nat) := do
  let (fieldType, visited) ← render field.2 accumulated.2
  return (accumulated.1 ++ field.1 ++ " " ++ fieldType ++ "; ", visited)

/-- Walk a finite resolved struct graph, preserving the seen state across
fields. A repeated struct ID supplies the recorded descriptor name. -/
def structDisplay (table : List StructDisplayDescriptor) :
    Nat → Nat → List Nat → Option (String × List Nat)
  | 0, _, _ => none
  | fuel + 1, id, seen => do
    match ← table[id]? with
    | .leaf text => return (text, seen)
    | .struct name fields =>
      if id ∈ seen then return (name, seen)
      else
        let (body, visited) ← fields.foldlM (appendStructField (structDisplay table fuel))
          (name ++ " = struct { ", id :: seen)
        return (body ++ "}", visited)

/-- Go 1.27.0 encoding/gob/type.go:422–438. A nil struct displays
the literal <nil>. Every non-nil call starts with an empty seen set. -/
def structTypeString (table : List StructDisplayDescriptor) (root : Option Nat) : Option String :=
  match root with
  | none => some "<nil>"
  | some id => (structDisplay table (table.length + 1) id []).map Prod.fst

theorem structTypeString_nil (table : List StructDisplayDescriptor) :
    structTypeString table none = some "<nil>" := rfl

private def fieldDisplayStep (render : Nat → List Nat → Option (String × List Nat))
    (state : String × List Nat) (field : String × Nat) : Option (String × List Nat) :=
  (render field.2 state.2).map
    (fun value => (state.1 ++ field.1 ++ " " ++ value.1 ++ "; ", value.2))

private theorem appendStructField_eq_step
    (render : Nat → List Nat → Option (String × List Nat)) :
    appendStructField render = fieldDisplayStep render := by
  funext state field
  unfold appendStructField fieldDisplayStep
  cases render field.2 state.2 <;> rfl

theorem structDisplay_struct (table : List StructDisplayDescriptor) (fuel root : Nat)
    (name : String) (fields : List (String × Nat)) (seen : List Nat)
    (found : table[root]? = some (.struct name fields)) :
    structDisplay table (fuel + 1) root seen =
      if root ∈ seen then some (name, seen)
      else (fields.foldlM (fieldDisplayStep (structDisplay table fuel))
        (name ++ " = struct { ", root :: seen)).map (fun value => (value.1 ++ "}", value.2)) := by
  by_cases visited : root ∈ seen
  · simp [structDisplay, found, visited]
  · simp [structDisplay, found, visited, appendStructField_eq_step]
    cases fields.foldlM (fieldDisplayStep (structDisplay table fuel))
      (name ++ " = struct { ", root :: seen) <;> rfl

theorem structTypeString_root (table : List StructDisplayDescriptor) (root : Nat)
    (name : String) (fields : List (String × Nat))
    (found : table[root]? = some (.struct name fields)) :
    structTypeString table (some root) =
      (fields.foldlM (fieldDisplayStep (structDisplay table table.length))
        (name ++ " = struct { ", [root])).map (fun value => value.1 ++ "}") := by
  simp [structTypeString, structDisplay_struct _ _ _ _ _ _ found, Option.map_map]
  rfl

theorem structTypeString_shared (rootName childName fieldA fieldB childField leafText : String) :
    structTypeString [.struct rootName [(fieldA, 1), (fieldB, 1)],
      .struct childName [(childField, 2)], .leaf leafText] (some 0) =
      some (rootName ++ " = struct { " ++ fieldA ++ " " ++
        (childName ++ " = struct { " ++ childField ++ " " ++ leafText ++ "; " ++ "}") ++ "; " ++
        fieldB ++ " " ++ childName ++ "; " ++ "}") := by
  rfl

theorem structTypeString_self (name fieldName : String) :
    structTypeString [.struct name [(fieldName, 0)]] (some 0) =
      some (name ++ " = struct { " ++ fieldName ++ " " ++ name ++ "; " ++ "}") := by
  rfl

end GoLean.Encoding.Gob
