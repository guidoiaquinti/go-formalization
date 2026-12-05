namespace GoLean.Encoding.Gob

/-- Go 1.27.0 encoding/gob/type.go:207–212 and 183–188. The
    receiver reserves zero, even when the registry has a slot there. -/
def gobTypeForID (table : List (Option Nat)) (id : Int) : Option Nat :=
  if id ≤ 0 then none else (table[id.toNat]?).join

theorem gobTypeForID_nonpositive (table : List (Option Nat)) (id : Int) (reserved : id ≤ 0) :
    gobTypeForID table id = none := by simp [gobTypeForID, reserved]

theorem gobTypeForID_slot (table : List (Option Nat)) (id : Nat) (positive : 0 < id)
    (present : id < table.length) :
    gobTypeForID table (Int.ofNat id) = table[id] := by
  simp [gobTypeForID, Nat.ne_of_gt positive, List.getElem?_eq_getElem present]

theorem gobTypeForID_outside (table : List (Option Nat)) (id : Nat) (outside : table.length ≤ id) :
    gobTypeForID table (Int.ofNat id) = none := by
  unfold gobTypeForID
  split
  · rfl
  · simp [List.getElem?_eq_none outside]

end GoLean.Encoding.Gob
