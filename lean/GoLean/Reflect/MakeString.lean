namespace GoLean.Reflect

structure MadeString where
  bytes : List UInt8
  target : Nat
  flags : Nat

/-- Go 1.27.0 reflect/value.go:3562–3567. A new string value initially
has the String kind, indirect storage, and the addressable bit. After
storing the string, remove the addressable bit and add the supplied
read-only flag. The target token denotes the exact requested string type. -/
def makeString (readOnly : Bool) (bytes : List UInt8) (target : Nat) : MadeString :=
  let allocated := 24 ||| 128 ||| 256
  let cleared := allocated ^^^ (allocated &&& 256)
  let permission := if readOnly then 32 else 0
  ⟨bytes, target, cleared ||| permission⟩

theorem makeString_result (readOnly : Bool) (bytes : List UInt8) (target : Nat) :
    makeString readOnly bytes target = ⟨bytes, target, if readOnly then 184 else 152⟩ := by
  cases readOnly <;> rfl

end GoLean.Reflect
