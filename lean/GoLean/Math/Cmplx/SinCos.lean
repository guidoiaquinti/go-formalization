import GoLean.Math.Cmplx.Words
import GoLean.Math.Sincos
import GoLean.Math.Sinh
import GoLean.Math.Cosh

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000
private def signWord (word : Nat) : Nat := word / 2^63 * 2^63

/-- Go 1.27.0 src/math/cmplx/sin.go:176–184. For small inputs use
the scalar functions; otherwise use Exp and the rounded half reciprocal. -/
def sinhcoshWords (arm64 expFused trigFused : Bool) (x : BitVec 64) :
    Option (Nat × Nat) :=
  if x.toNat % 2^63 ≤ 0x3fe0000000000000 then do
    let sine ← GoLean.Math.sinhWord arm64 trigFused expFused x
    let cosine ← GoLean.Math.coshWord arm64 expFused x
    return (sine, cosine)
  else
    let e := GoLean.Math.expWord arm64 expFused x
    if e % 2^63 > infinity then none
    else if e = infinity then some (infinity, infinity)
    else
      let ei := if e = 0 then infinity else GoLean.Math.divideWords 0x3fe0000000000000 e
      if ei = infinity then some (GoLean.Math.negateWord infinity, infinity)
      else
        let half := GoLean.Math.multiplyWords e 0x3fe0000000000000
        some (GoLean.Math.subtractWords half ei, GoLean.Math.addWords half ei)

theorem sinhcoshWords_small (arm64 expFused trigFused : Bool) (x : BitVec 64)
    (small : x.toNat % 2^63 ≤ 0x3fe0000000000000) :
    sinhcoshWords arm64 expFused trigFused x = (do
      let sine ← GoLean.Math.sinhWord arm64 trigFused expFused x
      let cosine ← GoLean.Math.coshWord arm64 expFused x
      return (sine, cosine)) := by
  simp [sinhcoshWords, small]

theorem sinhcoshWords_large_nan (arm64 expFused trigFused : Bool) (x : BitVec 64)
    (large : 0x3fe0000000000000 < x.toNat % 2^63)
    (nan : 0x7ff0000000000000 < GoLean.Math.expWord arm64 expFused x % 2^63) :
    sinhcoshWords arm64 expFused trigFused x = none := by
  simp [sinhcoshWords, infinity, Nat.not_le.mpr large, nan]

theorem sinhcoshWords_large_infinity (arm64 expFused trigFused : Bool) (x : BitVec 64)
    (large : 0x3fe0000000000000 < x.toNat % 2^63)
    (overflow : GoLean.Math.expWord arm64 expFused x = 0x7ff0000000000000) :
    sinhcoshWords arm64 expFused trigFused x =
      some (0x7ff0000000000000, 0x7ff0000000000000) := by
  simp [sinhcoshWords, infinity, Nat.not_le.mpr large, overflow]

theorem sinhcoshWords_large_zero (arm64 expFused trigFused : Bool) (x : BitVec 64)
    (large : 0x3fe0000000000000 < x.toNat % 2^63)
    (underflow : GoLean.Math.expWord arm64 expFused x = 0) :
    sinhcoshWords arm64 expFused trigFused x =
      some (0xfff0000000000000, 0x7ff0000000000000) := by
  simp [sinhcoshWords, infinity, Nat.not_le.mpr large, underflow, GoLean.Math.negateWord]

theorem sinhcoshWords_large_products (arm64 expFused trigFused : Bool) (x : BitVec 64)
    (large : 0x3fe0000000000000 < x.toNat % 2^63) (e : Nat)
    (expResult : GoLean.Math.expWord arm64 expFused x = e)
    (notNaN : e % 2^63 ≤ 0x7ff0000000000000)
    (nonzero : e ≠ 0) (finite : e ≠ 0x7ff0000000000000) :
    sinhcoshWords arm64 expFused trigFused x =
      let halfExp := GoLean.Math.multiplyWords e 0x3fe0000000000000
      let reciprocal := GoLean.Math.divideWords 0x3fe0000000000000 e
      if reciprocal = 0x7ff0000000000000 then
        some (0xfff0000000000000, 0x7ff0000000000000)
      else
        some (GoLean.Math.subtractWords halfExp reciprocal, GoLean.Math.addWords halfExp reciprocal) := by
  simp [sinhcoshWords, infinity, Nat.not_le.mpr large, expResult, Nat.not_lt.mpr notNaN,
    nonzero, finite, GoLean.Math.negateWord]

private def sinCosProducts (cosine : Bool) (arm64 expFused trigFused : Bool)
    (re im : BitVec 64) : ComplexWords :=
  match GoLean.Math.sincosWords arm64 trigFused re, sinhcoshWords arm64 expFused trigFused im with
  | some (s, c), some (sh, ch) =>
    if cosine then (multiplyWordsIEEE c ch, multiplyWordsIEEE (GoLean.Math.negateWord s) sh)
    else (multiplyWordsIEEE s ch, multiplyWordsIEEE c sh)
  | _, _ => (none, none)

/-- Go 1.27.0 src/math/cmplx/sin.go:53–73. The early branches retain
the appropriate signed component before evaluating the scalar products. -/
def sin (arm64 expFused trigFused : Bool) (re im : BitVec 64) : ComplexWords :=
  let realMag := re.toNat % 2^63
  let imagMag := im.toNat % 2^63
  if imagMag = 0 ∧ infinity ≤ realMag then (none, some im.toNat)
  else if imagMag = infinity ∧ realMag = 0 then (some re.toNat, some im.toNat)
  else if imagMag = infinity ∧ infinity ≤ realMag then (none, some im.toNat)
  else if realMag = 0 ∧ infinity < imagMag then (some re.toNat, none)
  else sinCosProducts false arm64 expFused trigFused re im

theorem sin_nonfiniteReal_zeroImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (nonfinite : 0x7ff0000000000000 ≤ re.toNat % 2^63)
    (zero : im.toNat % 2^63 = 0) :
    sin arm64 expFused trigFused re im = (none, some im.toNat) := by
  simp [sin, infinity, nonfinite, zero]

/-- Go 1.27.0 src/math/cmplx/sin.go:124–144. The cosine form negates
the sine term and selects its own nonfinite branches. -/
def cos (arm64 expFused trigFused : Bool) (re im : BitVec 64) : ComplexWords :=
  let realMag := re.toNat % 2^63
  let imagMag := im.toNat % 2^63
  if imagMag = 0 ∧ infinity ≤ realMag then
    (none, multiplyWordsIEEE (GoLean.Math.negateWord im.toNat) (signWord re.toNat))
  else if imagMag = infinity ∧ realMag = 0 then
    (some infinity, multiplyWordsIEEE (GoLean.Math.negateWord re.toNat) (signWord im.toNat))
  else if imagMag = infinity ∧ infinity ≤ realMag then (some infinity, none)
  else if realMag = 0 ∧ infinity < imagMag then (none, some 0)
  else sinCosProducts true arm64 expFused trigFused re im

theorem cos_zeroReal_nanImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (zero : re.toNat % 2^63 = 0)
    (nan : 0x7ff0000000000000 < im.toNat % 2^63) :
    cos arm64 expFused trigFused re im = (none, some 0) := by
  simp [cos, infinity, zero, Nat.ne_of_gt nan, nan]


theorem cos_nonfiniteReal_zeroImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (nonfinite : 0x7ff0000000000000 ≤ re.toNat % 2^63)
    (zero : im.toNat % 2^63 = 0) :
    cos arm64 expFused trigFused re im =
      (none, multiplyWordsIEEE (GoLean.Math.negateWord im.toNat) (re.toNat / 2^63 * 2^63)) := by
  simp [cos, infinity, nonfinite, zero, signWord]

theorem sin_zeroReal_nanImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (zero : re.toNat % 2^63 = 0)
    (nan : 0x7ff0000000000000 < im.toNat % 2^63) :
    sin arm64 expFused trigFused re im = (some re.toNat, none) := by
  simp [sin, infinity, zero, Nat.ne_of_gt nan, nan]

theorem sin_cos_zeroReal_infiniteImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (zero : re.toNat % 2^63 = 0)
    (imagInfinite : im.toNat % 2^63 = 0x7ff0000000000000) :
    sin arm64 expFused trigFused re im = (some re.toNat, some im.toNat) ∧
    cos arm64 expFused trigFused re im =
      (some 0x7ff0000000000000, multiplyWordsIEEE (GoLean.Math.negateWord re.toNat) (im.toNat / 2^63 * 2^63)) := by
  simp [sin, cos, infinity, zero, imagInfinite, signWord]

theorem sin_cos_nonfiniteReal_infiniteImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (nonfinite : 0x7ff0000000000000 ≤ re.toNat % 2^63)
    (imagInfinite : im.toNat % 2^63 = 0x7ff0000000000000) :
    sin arm64 expFused trigFused re im = (none, some im.toNat) ∧
    cos arm64 expFused trigFused re im = (some 0x7ff0000000000000, none) := by
  have realNonzero : re.toNat % 2^63 ≠ 0 := by omega
  simp [sin, cos, infinity, nonfinite, imagInfinite, realNonzero]

/-- Outside the special cases, the scalar pairs determine both results.
An absent scalar pair yields NaNs in both components. -/
theorem sin_cos_products (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (notZeroImag : ¬ (im.toNat % 2^63 = 0 ∧ 0x7ff0000000000000 ≤ re.toNat % 2^63))
    (notInfiniteImagZeroReal : ¬ (im.toNat % 2^63 = 0x7ff0000000000000 ∧ re.toNat % 2^63 = 0))
    (notBothNonfinite : ¬ (im.toNat % 2^63 = 0x7ff0000000000000 ∧
      0x7ff0000000000000 ≤ re.toNat % 2^63))
    (notNaNImagZeroReal : ¬ (re.toNat % 2^63 = 0 ∧ 0x7ff0000000000000 < im.toNat % 2^63)) :
    (sin arm64 expFused trigFused re im, cos arm64 expFused trigFused re im) =
      match GoLean.Math.sincosWords arm64 trigFused re,
          sinhcoshWords arm64 expFused trigFused im with
      | some (s, c), some (sh, ch) =>
        ((multiplyWordsIEEE s ch, multiplyWordsIEEE c sh),
          (multiplyWordsIEEE c ch, multiplyWordsIEEE (GoLean.Math.negateWord s) sh))
      | _, _ => ((none, none), (none, none)) := by
  simp only [sin, cos, infinity, notZeroImag, notInfiniteImagZeroReal, notBothNonfinite,
    notNaNImagZeroReal, ite_false, sinCosProducts]
  rcases GoLean.Math.sincosWords arm64 trigFused re with _ | ⟨s, c⟩ <;>
    rcases sinhcoshWords arm64 expFused trigFused im with _ | ⟨sh, ch⟩ <;> rfl

end GoLean.Math.Cmplx
