namespace GoLean.Math.Big.RatInternals

structure SignedMagnitude where
  magnitude : Nat
  negative : Bool

structure Fraction where
  numerator : SignedMagnitude
  denominator : SignedMagnitude

/-- Go 1.27.0 math/big/rat.go:433–456. The zero and integer
    branches update denominator magnitude without touching its sign. -/
def ratNorm (z : Fraction) : Fraction :=
  if z.numerator.magnitude == 0 then
    ⟨⟨0, false⟩, {z.denominator with magnitude := 1}⟩
  else if z.denominator.magnitude == 0 then
    {z with denominator := {z.denominator with magnitude := 1}}
  else
    let factor := Nat.gcd z.numerator.magnitude z.denominator.magnitude
    ⟨{z.numerator with magnitude := z.numerator.magnitude / factor},
      ⟨z.denominator.magnitude / factor, false⟩⟩

private def denominatorValue (n : Nat) : Nat := if n == 0 then 1 else n

/-- Go 1.27.0 math/big/rat.go:458–471. -/
def mulDenom (x y : Nat) : Nat := denominatorValue x * denominatorValue y

/-- Go 1.27.0 math/big/rat.go:473–482. -/
def scaleDenom (x : SignedMagnitude) (factor : Nat) : SignedMagnitude :=
  {x with magnitude := x.magnitude * denominatorValue factor}

theorem ratNorm_zero_sign (a b : Bool) (d : Nat) :
    ratNorm ⟨⟨0,a⟩,⟨d,b⟩⟩ = ⟨⟨0,false⟩,⟨1,b⟩⟩ := rfl

theorem ratNorm_reduction :
    ratNorm ⟨⟨42,true⟩,⟨30,true⟩⟩ = ⟨⟨7,true⟩,⟨5,false⟩⟩ := rfl

theorem mulDenom_zero_left (d : Nat) : mulDenom 0 d = (if d == 0 then 1 else d) := by
  simp [mulDenom, denominatorValue]

theorem scaleDenom_zero_factor (m : Nat) (neg : Bool) :
    scaleDenom ⟨m,neg⟩ 0 = ⟨m,neg⟩ := by
  simp [scaleDenom, denominatorValue]

end GoLean.Math.Big.RatInternals
