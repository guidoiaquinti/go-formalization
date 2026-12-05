namespace GoLean.Encoding.Gob

inductive MapDisplayDescriptor where
  | leaf (display : String)
  | map (name : String) (key element : Nat)

/-- Interpret a finite resolved descriptor table. Scalar leaves provide
their text directly. Each fresh map increases the seen set before either
child is rendered. The second child inherits updates from the first. -/
def mapDisplay (table : List MapDisplayDescriptor) :
    Nat → Nat → List Nat → Option (String × List Nat)
  | 0, _, _ => none
  | fuel + 1, id, seen => do
    match ← table[id]? with
    | .leaf text => return (text, seen)
    | .map name key element =>
      if id ∈ seen then return (name, seen)
      else
        let (keyText, afterKey) ← mapDisplay table fuel key (id :: seen)
        let (elementText, afterElement) ← mapDisplay table fuel element afterKey
        return ("map[" ++ keyText ++ "]" ++ elementText, afterElement)

/-- Go 1.27.0 encoding/gob/type.go:377. The entry point always starts
with fresh seen state. Fuel bounds a path by the number of descriptors
plus one step for its final leaf or revisit. -/
def mapTypeString (table : List MapDisplayDescriptor) (root : Nat) : Option String :=
  (mapDisplay table (table.length + 1) root []).map Prod.fst

theorem mapTypeString_root (table : List MapDisplayDescriptor) (root key element : Nat)
    (name : String) (rootMap : table[root]? = some (.map name key element)) :
    mapTypeString table root = (do
      let (keyText, afterKey) ← mapDisplay table table.length key [root]
      let (elementText, _) ← mapDisplay table table.length element afterKey
      return "map[" ++ keyText ++ "]" ++ elementText) := by
  simp [mapTypeString, mapDisplay, rootMap]
  cases mapDisplay table table.length key [root] with
  | none => rfl
  | some pair =>
    rcases pair with ⟨keyText, afterKey⟩
    simp only [Option.bind_some, Function.comp_apply]
    cases mapDisplay table table.length element afterKey <;> rfl

theorem mapDisplay_fresh (table : List MapDisplayDescriptor) (fuel id key element : Nat)
    (seen : List Nat) (name : String)
    (found : table[id]? = some (.map name key element)) (fresh : id ∉ seen) :
    mapDisplay table (fuel + 1) id seen =
      (mapDisplay table fuel key ([id] ++ seen)).bind fun (keyText, afterKey) =>
      (mapDisplay table fuel element afterKey).map fun (elementText, afterElement) =>
        ("map[" ++ keyText ++ "]" ++ elementText, afterElement) := by
  simp [mapDisplay, found, fresh]
  cases mapDisplay table fuel key (id :: seen) with
  | none => rfl
  | some pair =>
    rcases pair with ⟨keyText, afterKey⟩
    simp only [Option.bind_some]
    cases mapDisplay table fuel element afterKey <;> rfl

theorem mapDisplay_revisit (table : List MapDisplayDescriptor) (fuel id key element : Nat)
    (seen : List Nat) (name : String)
    (found : table[id]? = some (.map name key element)) (visited : id ∈ seen) :
    mapDisplay table (fuel + 1) id seen = some (name, seen) := by
  simp [mapDisplay, found, visited]

theorem mapDisplay_leaf (table : List MapDisplayDescriptor) (fuel id : Nat)
    (seen : List Nat) (text : String) (found : table[id]? = some (.leaf text)) :
    mapDisplay table (fuel + 1) id seen = some (text, seen) := by
  simp [mapDisplay, found]

theorem mapTypeString_shared (rootName childName keyText elemText : String) :
    mapTypeString [.map rootName 1 1, .map childName 2 3, .leaf keyText, .leaf elemText] 0 =
      some ("map[map[" ++ keyText ++ "]" ++ elemText ++ "]" ++ childName) := by
  rfl

end GoLean.Encoding.Gob
