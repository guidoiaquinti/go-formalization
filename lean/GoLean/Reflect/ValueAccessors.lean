import GoLean.Reflect.ValueCapabilities

namespace GoLean.Reflect

private def signed (bits width : Nat) : Int :=
  let word := bits % 2^width
  if word ≥ 2^(width-1) then Int.ofNat word - Int.ofNat (2^width) else Int.ofNat word

/-- Go 1.27.0, reflect/value.go:1456–1473 and 2555–2576. -/
def valueInt (kind width bits : Nat) : Option Int :=
  if valueCanInt kind then some (signed bits width) else none

def valueUint (kind width bits : Nat) : Option Nat :=
  if valueCanUint kind then some (bits % 2^width) else none

private def widenBinary32 (bits : Nat) : Nat :=
  let bits := bits % 2^32
  let sign := (bits / 2^31) * 2^63
  let exponent := bits / 2^23 % 256
  let mantissa := bits % 2^23
  if exponent == 0 then
    if mantissa == 0 then sign else
      let highest := mantissa.log2
      sign + (highest + 874) * 2^52 + (mantissa - 2^highest) * 2^(52-highest)
  else
    sign + (if exponent == 255 then 2047 else exponent + 896) * 2^52 + mantissa * 2^29

/-- Go 1.27.0, reflect/value.go:1385–1396, IEEE binary32/64 bits.
Binary32 NaNs are excluded from the fixture domain. -/
def valueFloat (kind bits : Nat) : Option Nat :=
  if kind == 13 then some (widenBinary32 bits)
  else if kind == 14 then some (bits % 2^64) else none

/-- Go 1.27.0, reflect/value.go:1205–1215, IEEE component bits. -/
def valueComplex (kind real imag : Nat) : Option (Nat × Nat) :=
  if kind == 15 then some (widenBinary32 real,widenBinary32 imag)
  else if kind == 16 then some (real % 2^64,imag % 2^64) else none

/-- Go 1.27.0, reflect/value.go:1643–1670 and 1855–1857. -/
def valueKind (flagKind : Nat) : Nat := flagKind
def valueIsValid (kind : Nat) : Bool := kind != 0
def valueIsNil (kind : Nat) (nil boundMethod : Bool) : Option Bool :=
  if [18,19,20,21,22,23,26].contains kind then some (nil && !boundMethod) else none

/-- Go 1.27.0, reflect/value.go:2493–2529. The descriptor supplied
by a bound method fixture is its receiver-free function type. -/
def valueType (kind : Nat) (descriptor : List Nat) : Option (List Nat) :=
  if kind == 0 then none else some descriptor

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0, reflect/value.go:2454–2471. -/
def valueString (kind : Nat) (descriptor contents : List Nat) : List Nat :=
  if kind == 24 then contents
  else if kind == 0 then bytes "<invalid Value>"
  else [60] ++ descriptor ++ bytes " Value>"

theorem valueInt_invalid : valueInt 0 64 0 = none := rfl
theorem valueUint_invalid : valueUint 0 64 0 = none := rfl
theorem valueFloat_wide (bits : Nat) : valueFloat 14 bits = some (bits % 2^64) := rfl
theorem valueComplex_wide (x y : Nat) : valueComplex 16 x y = some (x%2^64,y%2^64) := rfl
theorem valueKind_project (kind : Nat) : valueKind kind = kind := rfl
theorem valueIsValid_invalid : valueIsValid 0 = false := rfl
theorem valueIsNil_method (nil : Bool) : valueIsNil 19 nil true = some false := by cases nil <;> rfl
theorem valueType_invalid (name : List Nat) : valueType 0 name = none := rfl
theorem valueString_raw (name text : List Nat) : valueString 24 name text = text := rfl

end GoLean.Reflect
