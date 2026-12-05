namespace GoLean.Encoding.Gob

/-- Go 1.27.0 encoding/gob/type.go:183–219. The query has the signed
value of a Go typeId. A missing slot or a result from the descriptor's
own string method is supplied by the registry observation. -/
def typeIdString (display : Nat → Option String) (id : Int) : String :=
  let descriptor := if id ≤ 0 then none else display id.toNat
  match descriptor with
  | none => "<nil>"
  | some text => text

theorem typeIdString_nonpositive (display : Nat → Option String) (id : Int) (invalid : id ≤ 0) :
    typeIdString display id = "<nil>" := by
  simp [typeIdString, invalid]

theorem typeIdString_absent (display : Nat → Option String) (id : Int)
    (positive : 0 < id) (vacant : display id.toNat = none) :
    typeIdString display id = "<nil>" := by
  simp [typeIdString, Int.not_le.mpr positive, vacant]

theorem typeIdString_present (display : Nat → Option String) (id : Nat) (text : String)
    (positive : 0 < id) (found : display id = some text) :
    typeIdString display (Int.ofNat id) = text := by
  simp [typeIdString, Nat.ne_of_gt positive, found]

end GoLean.Encoding.Gob
