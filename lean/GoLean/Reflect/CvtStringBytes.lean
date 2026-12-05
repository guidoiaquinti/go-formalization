namespace GoLean.Reflect

structure StringByteConversion where
  bytes : List UInt8
  target : Nat
  readOnly : Bool
  addressable : Bool
  isNil : Bool

/-- Go 1.27.0 reflect/value.go:3658–3660 and makeBytes. The string
    is represented by its original bytes, including malformed UTF-8. -/
def cvtStringBytes (source : List UInt8) (target : Nat) (readOnly : Bool) :
    StringByteConversion :=
  ⟨source, target, readOnly, false, false⟩

theorem cvtStringBytes_bytes (source : List UInt8) (target : Nat) (readOnly : Bool) :
    (cvtStringBytes source target readOnly).bytes = source := rfl

theorem cvtStringBytes_metadata (source : List UInt8) (target : Nat) (readOnly : Bool) :
    let result := cvtStringBytes source target readOnly
    result.target = target ∧ result.readOnly = readOnly ∧
      result.addressable = false ∧ result.isNil = false := by
  exact ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Reflect
