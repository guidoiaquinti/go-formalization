import GoLean.Encoding.Gob.TypeIDGobType

namespace GoLean.Encoding.Gob

private def nilTypeName : List UInt8 := "<nil>".toUTF8.data.toList

/-- Go 1.27.0 encoding/gob/type.go:223–228. The registry snapshot
    is stable across both lookups. A present typed nil descriptor
    has no name observation because its concrete method panics. -/
def gobNameForID (table : List (Option Nat)) (id : Int)
    (descriptorName : Nat → Option (List UInt8)) : Option (List UInt8) :=
  match gobTypeForID table id with
  | none => some nilTypeName
  | some identity => descriptorName identity

theorem gobNameForID_missing (table : List (Option Nat)) (id : Int)
    (readName : Nat → Option (List UInt8)) (missing : gobTypeForID table id = none) :
    gobNameForID table id readName = some [60, 110, 105, 108, 62] := by
  simp only [gobNameForID, missing]
  rfl

theorem gobNameForID_present (table : List (Option Nat)) (id : Int)
    (readName : Nat → Option (List UInt8)) (identity : Nat)
    (present : gobTypeForID table id = some identity) :
    gobNameForID table id readName = readName identity := by
  simp [gobNameForID, present]

end GoLean.Encoding.Gob
