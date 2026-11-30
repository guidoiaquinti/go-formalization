import GoLean.Math.Big.RatConstruct

namespace GoLean.Math.Big

private def denom (x : RatValue) : Nat :=
  if x.denominator == 0 then 1 else x.denominator

/-- Go 1.27.0 math/big/rat.go:358–367. -/
def ratSet (x : RatValue) : RatValue := ⟨x.numerator, denom x⟩

def ratAbs (x : RatValue) : RatValue := ⟨Int.ofNat x.numerator.natAbs, denom x⟩

def ratNeg (x : RatValue) : RatValue := ⟨-x.numerator, denom x⟩

def ratInv (old x : RatValue) : RatUpdate :=
  if x.numerator == 0 then ⟨old, true⟩
  else
    let n : Int := Int.ofNat (denom x)
    ⟨⟨if x.numerator < 0 then -n else n, x.numerator.natAbs⟩, false⟩

private def scaled (x y : RatValue) : Int :=
  x.numerator * Int.ofNat (denom y)

def ratCmp (x y : RatValue) : Int :=
  let (a, b) := (scaled x y, scaled y x)
  if a < b then -1 else if a > b then 1 else 0

private def normalize (a b : Int) : RatValue := (ratSetFrac ⟨0, 0⟩ a b).state

def ratAdd (x y : RatValue) : RatValue :=
  normalize (scaled x y + scaled y x) (Int.ofNat (denom x * denom y))

def ratSub (x y : RatValue) : RatValue :=
  normalize (scaled x y - scaled y x) (Int.ofNat (denom x * denom y))

/-- The same-pointer branch squares an already normalized input. -/
def ratMul (x y : RatValue) (same : Bool) : RatValue :=
  if same then ⟨x.numerator * x.numerator, denom x * denom x⟩
  else normalize (x.numerator * y.numerator) (Int.ofNat (denom x * denom y))

def ratQuo (old x y : RatValue) : RatUpdate :=
  if y.numerator == 0 then ⟨old, true⟩
  else ⟨normalize (scaled x y) (scaled y x), false⟩

theorem ratSet_zero : ratSet ⟨0, 0⟩ = ⟨0, 1⟩ := rfl
theorem ratAbs_negative : ratAbs ⟨-3, 2⟩ = ⟨3, 2⟩ := rfl
theorem ratNeg_zero : ratNeg ⟨0, 0⟩ = ⟨0, 1⟩ := rfl
theorem ratInv_zero (old : RatValue) : ratInv old ⟨0, 0⟩ = ⟨old, true⟩ := rfl
theorem ratCmp_self (x : RatValue) : ratCmp x x = 0 := by simp [ratCmp]
theorem ratAdd_reduces : ratAdd ⟨1, 6⟩ ⟨1, 3⟩ = ⟨1, 2⟩ := rfl
theorem ratSub_cancels : ratSub ⟨-3, 2⟩ ⟨-3, 2⟩ = ⟨0, 1⟩ := rfl
theorem ratMul_square : ratMul ⟨-3, 2⟩ ⟨-3, 2⟩ true = ⟨9, 4⟩ := rfl
theorem ratQuo_zero (old x : RatValue) : ratQuo old x ⟨0, 0⟩ = ⟨old, true⟩ := rfl

end GoLean.Math.Big
