import GoLean.Math.Big.FloatState

namespace GoLean.Math.Big.FloatConversions

open GoLean.Math.Big.FloatState (State)

private def signed (negative : Bool) (n : Nat) : Int :=
  if negative then -Int.ofNat n else Int.ofNat n

private def truncAccuracy (negative : Bool) : Int := if negative then 1 else -1

private def pair (sig : Nat) (offset : Int) : Nat × Nat :=
  (sig * 2 ^ offset.toNat, 2 ^ (-offset).toNat)

/-- The finite significand is positive and odd. The normalized exponent is
    the offset plus the width of the significand. -/
private def height (sig : Nat) (offset : Int) : Int := sig.log2 + 1 + offset

/-- Go 1.27.0 math/big/float.go:741–777. The pinned unsigned exactness branch
    tests MinPrec against 64. -/
def uint64 (x : State) : Nat × Int :=
  match x.magnitude with
  | .zero => (0, 0)
  | .infinity => if x.negative then (0, 1) else (2^64-1, -1)
  | .finite sig e =>
    if x.negative then (0, 1)
    else if height sig e ≤ 0 then (0, -1)
    else if height sig e > 64 then (2^64-1, -1)
    else
      let (n,d) := pair sig e
      (n/d, if sig.log2+1 ≤ 64 then 0 else -1)

/-- Go 1.27.0 math/big/float.go:786–834. -/
def int64 (x : State) : Int × Int :=
  match x.magnitude with
  | .zero => (0, 0)
  | .infinity => (if x.negative then -(2^63) else 2^63-1, truncAccuracy x.negative)
  | .finite sig e =>
    let exp := height sig e
    if exp ≤ 0 then (0, truncAccuracy x.negative)
    else if exp ≤ 63 then
      let (n,d) := pair sig e
      (signed x.negative (n/d), if e ≥ 0 then 0 else truncAccuracy x.negative)
    else if x.negative then (-(2^63), if exp == 64 && sig == 1 then 0 else 1)
    else (2^63-1, -1)

/-- Go 1.27.0 math/big/float.go:1082–1132. -/
def integer (x : State) : Option Int × Int :=
  match x.magnitude with
  | .zero => (some 0, 0)
  | .infinity => (none, truncAccuracy x.negative)
  | .finite sig e =>
    let (n,d) := pair sig e
    (some (signed x.negative (n/d)), if e ≥ 0 then 0 else truncAccuracy x.negative)

/-- Go 1.27.0 math/big/float.go:1140–1179. -/
def rational (x : State) : Option (Int × Nat) × Int :=
  match x.magnitude with
  | .zero => (some (0, 1), 0)
  | .infinity => (none, truncAccuracy x.negative)
  | .finite sig e =>
    let (n,d) := pair sig e
    (some (signed x.negative n,d), 0)

theorem uint64_one_and_half :
    uint64 ⟨.finite 3 (-1), false, 53, 0, 0⟩ = (1, 0) := rfl

theorem int64_min :
    int64 ⟨.finite 1 63, true, 53, 0, 0⟩ = (-9223372036854775808, 0) := rfl

theorem integer_inf (sign : Bool) (p m : Nat) (a : Int) :
    (integer ⟨.infinity, sign, p, m, a⟩).1 = none := rfl

theorem rational_zero (sign : Bool) (p m : Nat) (a : Int) :
    rational ⟨.zero, sign, p, m, a⟩ = (some (0,1),0) := rfl

end GoLean.Math.Big.FloatConversions
