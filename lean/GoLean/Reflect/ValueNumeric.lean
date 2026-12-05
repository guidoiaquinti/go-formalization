import GoLean.Reflect.ValueCapabilities

namespace GoLean.Reflect

private def word (width bits : Nat) : Nat := bits % 2^width

private def signExtend (width bits : Nat) : Int :=
  let truncated := word width bits
  if truncated ≥ 2^(width-1) then Int.ofNat truncated - Int.ofNat (2^width) else truncated

private def outOfFloat32 (bits : Nat) : Bool :=
  let magnitude := bits % 2^63
  5183643170566569984 < magnitude && magnitude < 9218868437227405312

/-- Go 1.27.0, reflect/value.go:1974–2003.
Overflow is reported only for finite magnitudes greater than MaxFloat32. -/
def valueOverflowFloat (kind bits : Nat) : Option Bool :=
  if kind == 13 then some (outOfFloat32 bits) else if kind == 14 then some false else none
def valueOverflowComplex (kind real imag : Nat) : Option Bool :=
  if kind == 15 then some (outOfFloat32 real || outOfFloat32 imag)
  else if kind == 16 then some false else none

/-- Go 1.27.0, reflect/value.go:2007–2030. -/
def valueOverflowInt (kind width bits : Nat) : Option Bool :=
  if valueCanInt kind then some (signExtend 64 bits != signExtend width bits) else none
def valueOverflowUint (kind width bits : Nat) : Option Bool :=
  if valueCanUint kind then some (bits != word width bits) else none

private def roundEven (value shift : Nat) : Nat :=
  let divisor := 2^shift
  let q := value / divisor
  let residual := value % divisor
  if 2*residual > divisor || 2*residual == divisor && q%2 == 1 then q+1 else q

private def narrow (bits : Nat) : Nat :=
  let s := (bits / 2^63) * 2^31
  let exponent := bits / 2^52 % 2048
  let fraction := bits % 2^52
  let significand := 2^52 + fraction
  if exponent > 1150 then s + 255*2^23
  else if exponent < 873 then s
  else if exponent < 897 then s + roundEven significand (926-exponent)
  else s + (exponent-896)*2^23 + (roundEven significand 29 - 2^23)

private def guard (kind route : Nat) (accepted : Bool) : Except String Unit :=
  if kind == 0 then .error "kind0"
  else if route == 2 then .error "readonly"
  else if route == 0 then .error "unaddressable"
  else if !accepted then .error s!"kind{kind}" else .ok ()

/-- Go 1.27.0, reflect/value.go:2185–2190. -/
def valueSetBool (kind route : Nat) (value : Bool) : Except String Bool := do
  guard kind route (kind == 1)
  return value

/-- Go 1.27.0, reflect/value.go:2248–2267 and 2297–2317. -/
def valueSetInt (kind route width bits : Nat) : Except String Int := do
  guard kind route (valueCanInt kind)
  return signExtend width bits

def valueSetUint (kind route width bits : Nat) : Except String Nat := do
  guard kind route (valueCanUint kind)
  return word width bits

/-- Go 1.27.0, reflect/value.go:2218–2243. Narrowing uses IEEE
round-to-nearest-even; narrow NaN payload encoding is outside scope. -/
def valueSetFloat (kind route bits : Nat) : Except String Nat := do
  guard kind route (kind == 13 || kind == 14)
  return if kind == 13 then narrow bits else bits

def valueSetComplex (kind route real imag : Nat) : Except String (Nat × Nat) := do
  guard kind route (kind == 15 || kind == 16)
  return if kind == 15 then (narrow real,narrow imag) else (real,imag)

theorem valueOverflowFloat_wide (bits : Nat) : valueOverflowFloat 14 bits = some false := rfl
theorem valueOverflowComplex_wide (r i : Nat) : valueOverflowComplex 16 r i = some false := rfl
theorem valueOverflowInt_wide (bits : Nat) : valueOverflowInt 6 64 bits = some false := by simp [valueOverflowInt,valueCanInt]
theorem valueOverflowUint_wide (bits : Nat) (h : bits < 2^64) :
    valueOverflowUint 11 64 bits = some false := by simp [valueOverflowUint,valueCanUint,word,Nat.mod_eq_of_lt h]
theorem valueSetBool_hidden (b : Bool) : valueSetBool 1 2 b = .error "readonly" := rfl
theorem valueSetInt_hidden (bits : Nat) : valueSetInt 2 2 64 bits = .error "readonly" := rfl
theorem valueSetUint_hidden (bits : Nat) : valueSetUint 7 2 64 bits = .error "readonly" := rfl
theorem valueSetFloat_wide (bits : Nat) : valueSetFloat 14 1 bits = .ok bits := rfl
theorem valueSetComplex_wide (r i : Nat) : valueSetComplex 16 1 r i = .ok (r,i) := rfl

end GoLean.Reflect
