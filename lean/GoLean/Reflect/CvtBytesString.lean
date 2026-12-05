namespace GoLean.Reflect

structure ByteStringConversion where
  bytes : List UInt8
  target : Nat
  readOnly : Bool
  addressable : Bool

/-- Go 1.27.0 reflect/value.go:3653–3655 and makeString. Interpret the
source as a snapshot of byte values. The target token denotes the exact
string type, and readOnly projects flag.ro. -/
def cvtBytesString (source : Option (List UInt8)) (target : Nat) (readOnly : Bool) :
    ByteStringConversion :=
  ⟨source.getD [], target, readOnly, false⟩

theorem cvtBytesString_populated (bytes : List UInt8) (target : Nat) (readOnly : Bool) :
    cvtBytesString (some bytes) target readOnly = ⟨bytes, target, readOnly, false⟩ := rfl

theorem cvtBytesString_nil (target : Nat) (readOnly : Bool) :
    cvtBytesString none target readOnly = cvtBytesString (some []) target readOnly := rfl

end GoLean.Reflect
