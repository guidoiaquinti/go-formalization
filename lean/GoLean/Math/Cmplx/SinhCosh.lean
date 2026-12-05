import GoLean.Math.Cmplx.SinCos

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000
private def signWord (word : Nat) : Nat := word / 2^63 * 2^63

private def hyperbolicProducts (cosine : Bool) (arm64 expFused trigFused : Bool)
    (re im : BitVec 64) : ComplexWords :=
  match GoLean.Math.sincosWords arm64 trigFused im, sinhcoshWords arm64 expFused trigFused re with
  | some (s, c), some (sh, ch) =>
    if cosine then (multiplyWordsIEEE c ch, multiplyWordsIEEE s sh)
    else (multiplyWordsIEEE c sh, multiplyWordsIEEE s ch)
  | _, _ => (none, none)

/-- Go 1.27.0 src/math/cmplx/sin.go:86–106. Applies the pinned
nonfinite cases before computing the two hyperbolic sine products. -/
def sinh (arm64 expFused trigFused : Bool) (re im : BitVec 64) : ComplexWords :=
  let realMag := re.toNat % 2^63
  let imagMag := im.toNat % 2^63
  if realMag = 0 ∧ infinity ≤ imagMag then (some re.toNat, none)
  else if realMag = infinity ∧ imagMag = 0 then (some re.toNat, some im.toNat)
  else if realMag = infinity ∧ infinity ≤ imagMag then (some re.toNat, none)
  else if imagMag = 0 ∧ infinity < realMag then (none, some im.toNat)
  else hyperbolicProducts false arm64 expFused trigFused re im

theorem sinh_zeroReal_nonfiniteImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (zero : re.toNat % 2^63 = 0) (nonfinite : 0x7ff0000000000000 ≤ im.toNat % 2^63) :
    sinh arm64 expFused trigFused re im = (some re.toNat, none) := by
  simp [sinh, infinity, zero, nonfinite]

/-- Go 1.27.0 src/math/cmplx/sin.go:156–174. The imaginary product is
sine times sinh, with signed zero retained in the nonfinite shortcuts. -/
def cosh (arm64 expFused trigFused : Bool) (re im : BitVec 64) : ComplexWords :=
  let realMag := re.toNat % 2^63
  let imagMag := im.toNat % 2^63
  if realMag = 0 ∧ infinity ≤ imagMag then
    (none, multiplyWordsIEEE re.toNat (signWord im.toNat))
  else if realMag = infinity ∧ imagMag = 0 then
    (some infinity, multiplyWordsIEEE im.toNat (signWord re.toNat))
  else if realMag = infinity ∧ infinity ≤ imagMag then (some infinity, none)
  else if imagMag = 0 ∧ infinity < realMag then (none, some im.toNat)
  else hyperbolicProducts true arm64 expFused trigFused re im

theorem cosh_nanReal_zeroImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (nan : 0x7ff0000000000000 < re.toNat % 2^63) (zero : im.toNat % 2^63 = 0) :
    cosh arm64 expFused trigFused re im = (none, some im.toNat) := by
  simp [cosh, infinity, Nat.ne_of_gt nan, nan, zero]


theorem cosh_zeroReal_nonfiniteImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (zero : re.toNat % 2^63 = 0) (nonfinite : 0x7ff0000000000000 ≤ im.toNat % 2^63) :
    cosh arm64 expFused trigFused re im =
      (none, multiplyWordsIEEE re.toNat (im.toNat / 2^63 * 2^63)) := by
  simp [cosh, infinity, signWord, zero, nonfinite]

theorem sinh_nanReal_zeroImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (nan : 0x7ff0000000000000 < re.toNat % 2^63) (zero : im.toNat % 2^63 = 0) :
    sinh arm64 expFused trigFused re im = (none, some im.toNat) := by
  simp [sinh, infinity, Nat.ne_of_gt nan, nan, zero]

theorem sinh_cosh_infiniteReal_zeroImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (realInfinite : re.toNat % 2^63 = 0x7ff0000000000000) (zero : im.toNat % 2^63 = 0) :
    sinh arm64 expFused trigFused re im = (some re.toNat, some im.toNat) ∧
    cosh arm64 expFused trigFused re im =
      (some 0x7ff0000000000000, multiplyWordsIEEE im.toNat (re.toNat / 2^63 * 2^63)) := by
  simp [sinh, cosh, infinity, signWord, realInfinite, zero]

theorem sinh_cosh_infiniteReal_nonfiniteImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (realInfinite : re.toNat % 2^63 = 0x7ff0000000000000)
    (imagNonfinite : 0x7ff0000000000000 ≤ im.toNat % 2^63) :
    sinh arm64 expFused trigFused re im = (some re.toNat, none) ∧
    cosh arm64 expFused trigFused re im = (some 0x7ff0000000000000, none) := by
  have imagNonzero : im.toNat % 2^63 ≠ 0 := by omega
  simp [sinh, cosh, infinity, realInfinite, imagNonfinite, imagNonzero]

/-- Outside the special cases, the scalar pairs determine both results.
An absent scalar pair yields NaNs in both components. -/
theorem sinh_cosh_products (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (notZeroReal : ¬ (re.toNat % 2^63 = 0 ∧ 0x7ff0000000000000 ≤ im.toNat % 2^63))
    (notInfiniteRealZeroImag : ¬ (re.toNat % 2^63 = 0x7ff0000000000000 ∧ im.toNat % 2^63 = 0))
    (notBothNonfinite : ¬ (re.toNat % 2^63 = 0x7ff0000000000000 ∧
      0x7ff0000000000000 ≤ im.toNat % 2^63))
    (notNaNRealZeroImag : ¬ (im.toNat % 2^63 = 0 ∧ 0x7ff0000000000000 < re.toNat % 2^63)) :
    (sinh arm64 expFused trigFused re im, cosh arm64 expFused trigFused re im) =
      match GoLean.Math.sincosWords arm64 trigFused im,
          sinhcoshWords arm64 expFused trigFused re with
      | some (s, c), some (sh, ch) =>
        ((multiplyWordsIEEE c sh, multiplyWordsIEEE s ch),
          (multiplyWordsIEEE c ch, multiplyWordsIEEE s sh))
      | _, _ => ((none, none), (none, none)) := by
  simp only [sinh, cosh, infinity, notZeroReal, notInfiniteRealZeroImag, notBothNonfinite,
    notNaNRealZeroImag, ite_false, hyperbolicProducts]
  rcases GoLean.Math.sincosWords arm64 trigFused im with _ | ⟨s, c⟩ <;>
    rcases sinhcoshWords arm64 expFused trigFused re with _ | ⟨sh, ch⟩ <;> rfl

end GoLean.Math.Cmplx
