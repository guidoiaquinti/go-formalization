namespace GoLean.Runtime

/-- The Go source reads the byte backing a well-formed bool and widens it
    to int. The valid Boolean byte representations are zero and one. -/
def boolToInt (value : Bool) : Nat :=
  let storedByte : UInt8 := if value then 1 else 0
  storedByte.toNat

theorem boolToInt_value (value : Bool) :
    boolToInt value = if value then 1 else 0 := by
  cases value <;> rfl

end GoLean.Runtime
