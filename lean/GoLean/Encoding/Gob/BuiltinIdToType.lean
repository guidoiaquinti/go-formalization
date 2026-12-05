namespace GoLean.Encoding.Gob

/-- Go 1.27.0, encoding/gob/type.go:190–195. The array captures
the builtin registry and its optional descriptor identities. -/
def gobBuiltinIdToType (table : Array (Option Nat)) (id : Int) : Option Nat :=
  if id < 0 then none
  else if h : id.toNat < table.size then table[id.toNat]
  else none

theorem gobBuiltinIdToType_inRange (table : Array (Option Nat)) (id : Int)
    (nonnegative : 0 ≤ id) (inRange : id.toNat < table.size) :
    gobBuiltinIdToType table id = table[id.toNat] := by
  simp [gobBuiltinIdToType, Int.not_lt.mpr nonnegative, inRange]

theorem gobBuiltinIdToType_outOfRange (table : Array (Option Nat)) (id : Int)
    (outOfRange : id < 0 ∨ table.size ≤ id.toNat) :
    gobBuiltinIdToType table id = none := by
  rcases outOfRange with negative | above
  · simp [gobBuiltinIdToType, negative]
  · simp [gobBuiltinIdToType, Nat.not_lt.mpr above]

end GoLean.Encoding.Gob
