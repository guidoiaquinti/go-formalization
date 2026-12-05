import GoLean.Encoding.Gob.MapTypeString

namespace GoLean.Encoding.Gob

abbrev MapDisplaySeen := Nat → Option Bool

private def trueMapIds (table : List MapDisplayDescriptor) (seen : MapDisplaySeen) : List Nat :=
  (List.range table.length).filter fun id => seen id == some true

private def applyMapMarks (seen : MapDisplaySeen) (visited : List Nat) : MapDisplaySeen :=
  fun id => if id ∈ visited then some true else seen id

/-- Go 1.27.0 encoding/gob/type.go:367–375 for a resolved map root.
The inner option is the result of the descriptor traversal. The outer
error represents insertion into a nil caller map. -/
def mapTypeSafeString (table : List MapDisplayDescriptor) (root : Nat)
    (seen : Option MapDisplaySeen) : Except Unit (Option (String × MapDisplaySeen)) :=
  match seen with
  | none => .error ()
  | some present => .ok <|
    (mapDisplay table (table.length + 1) root (trueMapIds table present)).map
      fun (text, visited) => (text, applyMapMarks present visited)

private theorem mem_trueMapIds (table : List MapDisplayDescriptor) (seen : MapDisplaySeen) (id : Nat) :
    id ∈ trueMapIds table seen ↔ id < table.length ∧ seen id = some true := by
  simp [trueMapIds]

private theorem applyMapMarks_trueMapIds (table : List MapDisplayDescriptor) (seen : MapDisplaySeen) :
    applyMapMarks seen (trueMapIds table seen) = seen := by
  funext id
  by_cases found : id ∈ trueMapIds table seen
  · simp [applyMapMarks, found, ((mem_trueMapIds table seen id).mp found).2]
  · simp [applyMapMarks, found]

theorem mapTypeSafeString_nil (table : List MapDisplayDescriptor) (root : Nat) :
    mapTypeSafeString table root none = .error () := rfl

theorem mapTypeSafeString_seenRoot (table : List MapDisplayDescriptor) (root key element : Nat)
    (name : String) (seen : MapDisplaySeen)
    (found : table[root]? = some (.map name key element)) (visited : seen root = some true) :
    mapTypeSafeString table root (some seen) = .ok (some (name, seen)) := by
  have inside : root < table.length := by
    by_cases inside : root < table.length
    · exact inside
    · simp [List.getElem?_eq_none (Nat.le_of_not_gt inside)] at found
  rw [mapTypeSafeString, mapDisplay_revisit _ _ _ _ _ _ _ found
    ((mem_trueMapIds table seen root).mpr ⟨inside, visited⟩)]
  simp [applyMapMarks_trueMapIds]

theorem mapTypeSafeString_freshRoot (table : List MapDisplayDescriptor) (root key element : Nat)
    (name : String) (seen : MapDisplaySeen)
    (found : table[root]? = some (.map name key element)) (fresh : seen root ≠ some true) :
    mapTypeSafeString table root (some seen) = .ok (
      (mapDisplay table table.length key (root :: trueMapIds table seen)).bind
        fun (keyText, afterKey) =>
          (mapDisplay table table.length element afterKey).map fun (elementText, afterElement) =>
            ("map[" ++ keyText ++ "]" ++ elementText,
              fun id => if id ∈ afterElement then some true else seen id)) := by
  have unvisited : root ∉ trueMapIds table seen :=
    fun h => fresh ((mem_trueMapIds table seen root).mp h).2
  rw [mapTypeSafeString, mapDisplay_fresh _ _ _ _ _ _ _ found unvisited]
  simp only [Option.map_bind, List.cons_append, List.nil_append]
  cases mapDisplay table table.length key (root :: trueMapIds table seen) with
  | none => rfl
  | some pair =>
    rcases pair with ⟨keyText, afterKey⟩
    simp only [Option.bind_some, Function.comp_apply]
    cases mapDisplay table table.length element afterKey <;> rfl

theorem mapTypeSafeString_shared (rootName childName keyText elementText : String)
    (unrelated : Option Bool) :
    mapTypeSafeString [.map rootName 1 1, .map childName 2 3, .leaf keyText, .leaf elementText]
        0 (some (fun id => if id < 2 then some false else unrelated)) =
      .ok (some ("map[" ++ ("map[" ++ keyText ++ "]" ++ elementText) ++ "]" ++ childName,
        fun id => if id < 2 then some true else unrelated)) := by
  cases unrelated with
  | none =>
    simp [mapTypeSafeString, trueMapIds, mapDisplay]
    funext id
    rcases id with _ | _ | n <;> simp [applyMapMarks, List.range_succ]
    have outside : ¬ n + 1 + 1 < 2 := by omega
    simp [outside]
  | some flag =>
    cases flag <;>
      simp [mapTypeSafeString, trueMapIds, mapDisplay]
    all_goals
      funext id
      rcases id with _ | _ | _ | _ | n <;> simp [applyMapMarks, List.range_succ]

end GoLean.Encoding.Gob
