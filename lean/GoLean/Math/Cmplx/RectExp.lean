import GoLean.Math.Cmplx.Words
import GoLean.Math.Exp
import GoLean.Math.Sincos

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000

/-- Go 1.27.0 src/math/cmplx/rect.go:10–13. Multiply the radius by
cosine for the real component and by sine for the imaginary component. -/
def rect (arm64 fused : Bool) (radius theta : BitVec 64) : ComplexWords :=
  match GoLean.Math.sincosWords arm64 fused theta with
  | none => (none, none)
  | some (sine, cosine) => (multiplyWordsIEEE radius.toNat cosine, multiplyWordsIEEE radius.toNat sine)

theorem rect_products (arm64 fused : Bool) (radius theta : BitVec 64) (sine cosine : Nat)
    (components : GoLean.Math.sincosWords arm64 fused theta = some (sine, cosine)) :
    rect arm64 fused radius theta =
      (multiplyWordsIEEE radius.toNat cosine, multiplyWordsIEEE radius.toNat sine) := by
  simp [rect, components]

theorem rect_nonfiniteAngle (arm64 fused : Bool) (radius theta : BitVec 64)
    (nonfinite : 0x7ff0000000000000 ≤ theta.toNat % 2^63) :
    rect arm64 fused radius theta = (none, none) := by
  simp [rect, GoLean.Math.sincosWords_nonfinite arm64 fused theta nonfinite]

theorem rect_infiniteRadius_zeroAngle (arm64 fused : Bool) :
    rect arm64 fused (BitVec.ofNat 64 infinity) (BitVec.ofNat 64 0) = (some infinity, none) := rfl

/-- Go 1.27.0 src/math/cmplx/exp.go:51–74. Select the non-finite shortcuts
before calling Exp and Sincos; the products are computed separately. -/
def exp (arm64 expFused trigFused : Bool) (re im : BitVec 64) : ComplexWords :=
  let realMagnitude := re.toNat % 2^63
  let imagMagnitude := im.toNat % 2^63
  if realMagnitude = infinity then
    if re.toNat < 2^63 ∧ imagMagnitude = 0 then (some re.toNat, some im.toNat)
    else if imagMagnitude ≥ infinity then
      if re.toNat ≥ 2^63 then (some 0, some (im.toNat / 2^63 * 2^63))
      else (some infinity, none)
    else rect arm64 trigFused (BitVec.ofNat 64 (GoLean.Math.expWord arm64 expFused re)) im
  else if realMagnitude > infinity ∧ imagMagnitude = 0 then (none, some im.toNat)
  else rect arm64 trigFused (BitVec.ofNat 64 (GoLean.Math.expWord arm64 expFused re)) im

theorem exp_positiveInfinity_zero (arm64 expFused trigFused : Bool) (im : BitVec 64)
    (zero : im.toNat % 2^63 = 0) :
    exp arm64 expFused trigFused (BitVec.ofNat 64 infinity) im =
      (some infinity, some im.toNat) := by
  simp [exp, infinity, zero]

theorem exp_nanReal_zero (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (nan : re.toNat % 2^63 > 0x7ff0000000000000) (zero : im.toNat % 2^63 = 0) :
    exp arm64 expFused trigFused re im = (none, some im.toNat) := by
  simp [exp, infinity, Nat.ne_of_gt nan, nan, zero]


theorem exp_infiniteReal_nonfiniteImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (realInfinite : re.toNat % 2^63 = 0x7ff0000000000000)
    (imagNonfinite : 0x7ff0000000000000 ≤ im.toNat % 2^63) :
    exp arm64 expFused trigFused re im =
      if re.toNat < 2^63 then (some 0x7ff0000000000000, none)
      else (some 0, some (im.toNat / 2^63 * 2^63)) := by
  have imagNonzero : im.toNat % 2^63 ≠ 0 := by omega
  by_cases positive : re.toNat < 2^63
  · have notNegative : ¬ 2^63 ≤ re.toNat := by omega
    simp [exp, infinity, realInfinite, imagNonfinite, imagNonzero, positive, notNegative]
  · have negative : 2^63 ≤ re.toNat := by omega
    simp [exp, infinity, realInfinite, imagNonfinite, positive, negative]

theorem exp_ordinary (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (noInfinityShortcut : re.toNat % 2^63 = 0x7ff0000000000000 →
      ¬ (re.toNat < 2^63 ∧ im.toNat % 2^63 = 0) ∧
        im.toNat % 2^63 < 0x7ff0000000000000)
    (noNaNShortcut : ¬ (0x7ff0000000000000 < re.toNat % 2^63 ∧ im.toNat % 2^63 = 0)) :
    exp arm64 expFused trigFused re im =
      rect arm64 trigFused (BitVec.ofNat 64 (GoLean.Math.expWord arm64 expFused re)) im := by
  by_cases realInfinite : re.toNat % 2^63 = 0x7ff0000000000000
  · obtain ⟨notZeroShortcut, imagFinite⟩ := noInfinityShortcut realInfinite
    have imagNotNonfinite : ¬ 0x7ff0000000000000 ≤ im.toNat % 2^63 := by omega
    simp [exp, infinity, realInfinite, notZeroShortcut, imagNotNonfinite]
  · simp [exp, infinity, realInfinite, noNaNShortcut]

end GoLean.Math.Cmplx
