import GoLean.Math.Cmplx.AbsPhase
import GoLean.Math.Cmplx.RectExp
import GoLean.Math.Cmplx.SignAndNaN
import GoLean.Math.Pow

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000
private def magnitude (word : Nat) : Nat := word % 2^63
private def bv := BitVec.ofNat 64

private def addAngle (fused : Bool) (a b c : Nat) : Option Nat := do
  let product ← multiplyWordsIEEE a b
  if c = 2^63 && product = 2^63 && (!fused || magnitude a = 0 || magnitude b = 0) then
    some (2^63)
  else if magnitude a < infinity && magnitude b < infinity && magnitude c < infinity && fused then
    some (GoLean.Math.multiplyAddWords true a b c)
  else if magnitude product = infinity then
    if magnitude c = infinity && product ≠ c then none else some product
  else if magnitude c = infinity then some c
  else some (GoLean.Math.addWords c product)

private def nonzeroPow (arm64 expFused trigFused : Bool)
    (x y : BitVec 64 × BitVec 64) : Option ComplexWords := do
  let modulus := (abs arm64 x).getD 0x7ff8000000000001
  if modulus = 0 then return (some 0, some 0)
  let radius ← GoLean.Math.powWords arm64 expFused (bv modulus) y.1
  let angle ← phase trigFused x
  if magnitude y.2.toNat = 0 then
    let theta ← multiplyWordsIEEE y.1.toNat angle
    return rect arm64 trigFused (bv radius) (bv theta)
  let scalingArgument ← multiplyWordsIEEE (GoLean.Math.negateWord y.2.toNat) angle
  let radius ← multiplyWordsIEEE radius (GoLean.Math.expWord arm64 expFused (bv scalingArgument))
  let logarithm ← GoLean.Math.logWord arm64 (bv modulus)
  -- Arm64 fuses the logarithmic product; amd64 v3/v4 fuses the phase product.
  let theta ← if arm64 || !trigFused then do
    let phaseProduct ← multiplyWordsIEEE y.1.toNat angle
    addAngle arm64 y.2.toNat logarithm phaseProduct
  else do
    let logProduct ← multiplyWordsIEEE y.2.toNat logarithm
    addAngle true y.1.toNat angle logProduct
  return rect arm64 trigFused (bv radius) (bv theta)

/-- Go 1.27.0 src/math/cmplx/pow.go:50–81. Preserve the ordered zero-base
branches, including the reachable panic with a NaN real exponent and
infinite imaginary exponent. Other bases use the pinned scalar polar
arithmetic and return independently rounded products. -/
def pow (arm64 expFused trigFused : Bool) (x y : BitVec 64 × BitVec 64) :
    Except String ComplexWords :=
  if magnitude x.1.toNat = 0 ∧ magnitude x.2.toNat = 0 then
    let re := magnitude y.1.toNat
    if isNaN y then .ok (none, none)
    else if re = 0 then .ok (some 0x3ff0000000000000, some 0)
    else if re > infinity then .error "not reached"
    else if y.1.toNat ≥ 2^63 then
      .ok (some infinity, some (if magnitude y.2.toNat = 0 then 0 else infinity))
    else .ok (some 0, some 0)
  else .ok ((nonzeroPow arm64 expFused trigFused x y).getD (none, none))

theorem pow_zeroBase_zeroReal (arm64 expFused trigFused : Bool) (x y : BitVec 64 × BitVec 64)
    (xRe : x.1.toNat % 2^63 = 0) (xIm : x.2.toNat % 2^63 = 0)
    (yRe : y.1.toNat % 2^63 = 0) (notNaN : isNaN y = false) :
    pow arm64 expFused trigFused x y = .ok (some 0x3ff0000000000000, some 0) := by
  simp [pow, magnitude, xRe, xIm, yRe, notNaN]


theorem pow_zeroBase_nan (arm64 expFused trigFused : Bool) (x y : BitVec 64 × BitVec 64)
    (xRe : x.1.toNat % 2^63 = 0) (xIm : x.2.toNat % 2^63 = 0)
    (nan : isNaN y = true) :
    pow arm64 expFused trigFused x y = .ok (none, none) := by
  simp [pow, magnitude, xRe, xIm, nan]

theorem pow_zeroBase_panic (arm64 expFused trigFused : Bool) (x y : BitVec 64 × BitVec 64)
    (xRe : x.1.toNat % 2^63 = 0) (xIm : x.2.toNat % 2^63 = 0)
    (realNaN : 0x7ff0000000000000 < y.1.toNat % 2^63) (notNaN : isNaN y = false) :
    pow arm64 expFused trigFused x y = .error "not reached" := by
  have realNonzero : y.1.toNat % 2^63 ≠ 0 := by omega
  simp [pow, magnitude, infinity, xRe, xIm, notNaN, realNaN, realNonzero]

theorem pow_zeroBase_signedReal (arm64 expFused trigFused : Bool) (x y : BitVec 64 × BitVec 64)
    (xRe : x.1.toNat % 2^63 = 0) (xIm : x.2.toNat % 2^63 = 0)
    (realNonzero : y.1.toNat % 2^63 ≠ 0)
    (realNotNaN : y.1.toNat % 2^63 ≤ 0x7ff0000000000000) (notNaN : isNaN y = false) :
    pow arm64 expFused trigFused x y =
      if y.1.toNat ≥ 2^63 then
        .ok (some 0x7ff0000000000000, some (if y.2.toNat % 2^63 = 0 then 0 else 0x7ff0000000000000))
      else .ok (some 0, some 0) := by
  by_cases negative : y.1.toNat ≥ 2^63 <;>
    by_cases imagZero : y.2.toNat % 2^63 = 0 <;>
      simp [pow, magnitude, infinity, xRe, xIm, notNaN, realNonzero, Nat.not_lt.mpr realNotNaN,
        negative, imagZero]

theorem pow_nonzeroBase_zeroMagnitude (arm64 expFused trigFused : Bool)
    (x y : BitVec 64 × BitVec 64)
    (nonzero : ¬ (x.1.toNat % 2^63 = 0 ∧ x.2.toNat % 2^63 = 0))
    (modulus : abs arm64 x = some 0) :
    pow arm64 expFused trigFused x y = .ok (some 0, some 0) := by
  simp [pow, magnitude, nonzero, nonzeroPow, modulus]

theorem pow_nonzeroBase_realExponent (arm64 expFused trigFused : Bool)
    (x y : BitVec 64 × BitVec 64)
    (nonzero : ¬ (x.1.toNat % 2^63 = 0 ∧ x.2.toNat % 2^63 = 0))
    (modulus : (abs arm64 x).getD 0x7ff8000000000001 ≠ 0)
    (realExponent : y.2.toNat % 2^63 = 0) :
    pow arm64 expFused trigFused x y = .ok ((do
      let radius ← GoLean.Math.powWords arm64 expFused
        (BitVec.ofNat 64 ((abs arm64 x).getD 0x7ff8000000000001)) y.1
      let angle ← phase trigFused x
      let theta ← multiplyWordsIEEE y.1.toNat angle
      return rect arm64 trigFused (BitVec.ofNat 64 radius) (BitVec.ofNat 64 theta)).getD (none, none)) := by
  simp [pow, magnitude, nonzero, nonzeroPow, modulus, realExponent, bv]

/-- The polar angle adds a product to a previously rounded term. Describe
the signed-zero and infinity cases independently of the executable helper. -/
private def polarAngleWord (fused : Bool) (a b c : Nat) : Option Nat :=
  match multiplyWordsIEEE a b with
  | none => none
  | some product =>
    if c = 2^63 && product = 2^63 && (!fused || a % 2^63 = 0 || b % 2^63 = 0) then
      some (2^63)
    else if a % 2^63 < 0x7ff0000000000000 && b % 2^63 < 0x7ff0000000000000 &&
        c % 2^63 < 0x7ff0000000000000 && fused then
      some (GoLean.Math.multiplyAddWords true a b c)
    else if product % 2^63 = 0x7ff0000000000000 then
      if c % 2^63 = 0x7ff0000000000000 && product ≠ c then none else some product
    else if c % 2^63 = 0x7ff0000000000000 then some c
    else some (GoLean.Math.addWords c product)

private theorem addAngle_eq_polarAngleWord (fused : Bool) (a b c : Nat) :
    addAngle fused a b c = polarAngleWord fused a b c := by
  unfold addAngle polarAngleWord magnitude infinity
  cases multiplyWordsIEEE a b <;> rfl

theorem pow_nonzeroBase_complexExponent (arm64 expFused trigFused : Bool)
    (x y : BitVec 64 × BitVec 64)
    (nonzero : ¬ (x.1.toNat % 2^63 = 0 ∧ x.2.toNat % 2^63 = 0))
    (modulus : (abs arm64 x).getD 0x7ff8000000000001 ≠ 0)
    (nonrealExponent : y.2.toNat % 2^63 ≠ 0) :
    pow arm64 expFused trigFused x y = .ok ((do
      let m := BitVec.ofNat 64 ((abs arm64 x).getD 0x7ff8000000000001)
      let radius ← GoLean.Math.powWords arm64 expFused m y.1
      let angle ← phase trigFused x
      let argument ← multiplyWordsIEEE (GoLean.Math.negateWord y.2.toNat) angle
      let scaledRadius ← multiplyWordsIEEE radius (GoLean.Math.expWord arm64 expFused (BitVec.ofNat 64 argument))
      let logarithm ← GoLean.Math.logWord arm64 m
      let theta ← if arm64 || !trigFused then do
        let phaseProduct ← multiplyWordsIEEE y.1.toNat angle
        polarAngleWord arm64 y.2.toNat logarithm phaseProduct
      else do
        let logProduct ← multiplyWordsIEEE y.2.toNat logarithm
        polarAngleWord true y.1.toNat angle logProduct
      return rect arm64 trigFused (BitVec.ofNat 64 scaledRadius) (BitVec.ofNat 64 theta)).getD (none, none)) := by
  simp [pow, magnitude, nonzero, nonzeroPow, modulus, nonrealExponent, bv, addAngle_eq_polarAngleWord]

end GoLean.Math.Cmplx
