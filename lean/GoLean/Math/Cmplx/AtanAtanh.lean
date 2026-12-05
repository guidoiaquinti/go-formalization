import GoLean.Math.Cmplx.Tan
import GoLean.Math.Atan2
import GoLean.Math.Atanh
import GoLean.Math.Log

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000
private def one : Nat := 0x3ff0000000000000
private def half : Nat := 0x3fe0000000000000
private def quarter : Nat := 0x3fd0000000000000
private def halfPi : Nat := 0x3ff921fb54442d18
private def magnitude (word : Nat) : Nat := word % 2^63
private def sign (word : Nat) : Nat := word - magnitude word
private def bv := BitVec.ofNat 64

private def minusSquare (fused : Bool) (x base : Nat) : Nat :=
  if magnitude base = infinity then base
  else if fused then GoLean.Math.multiplyAddWords true (GoLean.Math.negateWord x) x base
  else
    let square := GoLean.Math.multiplyWords x x
    if square = infinity then GoLean.Math.negateWord infinity
    else GoLean.Math.subtractWords base square

private def sumSquares (arm64 fused : Bool) (x y : Nat) : Nat :=
  let xx := GoLean.Math.multiplyWords x x
  let yy := GoLean.Math.multiplyWords y y
  if arm64 then
    if yy = infinity then infinity else GoLean.Math.multiplyAddWords true x x yy
  else if xx = infinity then infinity
  else if fused then GoLean.Math.multiplyAddWords true y y xx
  else if yy = infinity then infinity
  else GoLean.Math.addWords xx yy

private def atanGeneral (arm64 fused : Bool) (x y : Nat) : ComplexWords :=
  let a := minusSquare arm64 y (minusSquare arm64 x one)
  let b := sumSquares arm64 fused x (GoLean.Math.subtractWords y one)
  if magnitude a = 0 || magnitude b = 0 then (none, none)
  else
    let angle := GoLean.Math.atan2Word fused (bv (doubleWord x)) (bv a)
    let w := angle.bind (multiplyWordsIEEE half) |>.map fun word =>
      -- For negative angles in [-π/2, 0), the Cody–Waite count truncates to zero.
      if sign word ≠ 0 then word else reducePi (arm64 || fused) word
    let c := divideWordsIEEE (sumSquares arm64 fused x (GoLean.Math.addWords y one)) b
    let imaginary := c.bind (GoLean.Math.logWord arm64 ∘ bv) |>.bind (multiplyWordsIEEE quarter)
    (w, imaginary)

/-- Go 1.27.0 src/math/cmplx/asin.go:184–214. The pinned machine
profiles select rounding in the radicands and sum-of-squares pair. -/
def atan (arm64 fused : Bool) (re im : BitVec 64) : ComplexWords :=
  let x := re.toNat
  let y := im.toNat
  let a := magnitude x
  let b := magnitude y
  if b = 0 then (GoLean.Math.atanWord fused re, some y)
  else if a = 0 ∧ b ≤ one then (some x, GoLean.Math.atanhWord arm64 fused im)
  else if a = infinity || b = infinity then
    (if a > infinity then none else some (sign x + halfPi), some (sign y))
  else if a > infinity || b > infinity then (none, none)
  else atanGeneral arm64 fused x y

theorem atan_realAxis (arm64 fused : Bool) (re im : BitVec 64)
    (zero : im.toNat % 2^63 = 0) :
    atan arm64 fused re im = (GoLean.Math.atanWord fused re, some im.toNat) := by
  simp [atan, magnitude, zero]

theorem atan_imaginaryAxis (arm64 fused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imNonzero : im.toNat % 2^63 ≠ 0)
    (unit : im.toNat % 2^63 ≤ 0x3ff0000000000000) :
    atan arm64 fused re im = (some re.toNat, GoLean.Math.atanhWord arm64 fused im) := by
  simp [atan, magnitude, one, reZero, imNonzero, unit]

theorem atan_infinite (arm64 fused : Bool) (re im : BitVec 64)
    (imNonzero : im.toNat % 2^63 ≠ 0)
    (infinite : re.toNat % 2^63 = 0x7ff0000000000000 ∨ im.toNat % 2^63 = 0x7ff0000000000000) :
    atan arm64 fused re im =
      (if re.toNat % 2^63 > 0x7ff0000000000000 then none
       else some (re.toNat / 2^63 * 2^63 + 0x3ff921fb54442d18),
       some (im.toNat / 2^63 * 2^63)) := by
  have reSign : re.toNat - re.toNat % 2^63 = re.toNat / 2^63 * 2^63 := by omega
  have imSign : im.toNat - im.toNat % 2^63 = im.toNat / 2^63 * 2^63 := by omega
  rcases infinite with reInf | imInf <;>
    by_cases reNaN : re.toNat % 2^63 > 0x7ff0000000000000 <;>
      simp [atan, magnitude, sign, halfPi, one, infinity, *] <;> omega

theorem atan_nan (arm64 fused : Bool) (re im : BitVec 64)
    (imNonzero : im.toNat % 2^63 ≠ 0)
    (reNotInf : re.toNat % 2^63 ≠ 0x7ff0000000000000)
    (imNotInf : im.toNat % 2^63 ≠ 0x7ff0000000000000)
    (nan : 0x7ff0000000000000 < re.toNat % 2^63 ∨ 0x7ff0000000000000 < im.toNat % 2^63) :
    atan arm64 fused re im = (none, none) := by
  rcases nan with reNaN | imNaN
  · have reNonzero : re.toNat % 2^63 ≠ 0 := by omega
    simp [atan, magnitude, infinity, imNonzero, reNonzero, reNotInf, imNotInf, reNaN]
  · have imNotUnit : ¬ im.toNat % 2^63 ≤ 0x3ff0000000000000 := by omega
    simp [atan, magnitude, infinity, one, imNonzero, imNotUnit, reNotInf, imNotInf, imNaN]

/-- Word-level radicand subtraction and square accumulation for the
independently stated general-branch result. -/
private def atanDifferenceSpec (arm64 : Bool) (x base : Nat) : Nat :=
  if base % 2^63 = 0x7ff0000000000000 then base
  else
    match arm64 with
    | true => GoLean.Math.multiplyAddWords true (x ^^^ 2^63) x base
    | false =>
      let square := GoLean.Math.multiplyWords x x
      if square = 0x7ff0000000000000 then 0xfff0000000000000
      else GoLean.Math.subtractWords base square

private def atanSumSpec (arm64 fused : Bool) (x y : Nat) : Nat :=
  let xx := GoLean.Math.multiplyWords x x
  let yy := GoLean.Math.multiplyWords y y
  match arm64, fused with
  | true, _ =>
    if yy = 0x7ff0000000000000 then yy else GoLean.Math.multiplyAddWords true x x yy
  | false, true =>
    if xx = 0x7ff0000000000000 then xx else GoLean.Math.multiplyAddWords true y y xx
  | false, false =>
    if xx = 0x7ff0000000000000 ∨ yy = 0x7ff0000000000000 then
      0x7ff0000000000000
    else GoLean.Math.addWords xx yy

private theorem atanDifference_eq_spec : minusSquare = atanDifferenceSpec := by
  funext arm64 x base
  cases arm64 <;>
    by_cases squareInf : GoLean.Math.multiplyWords x x = 0x7ff0000000000000 <;>
      simp [minusSquare, atanDifferenceSpec, magnitude, infinity, GoLean.Math.negateWord, squareInf]

private theorem atanSum_eq_spec : sumSquares = atanSumSpec := by
  funext arm64 fused x y
  cases arm64 <;> cases fused <;>
    by_cases xx : GoLean.Math.multiplyWords x x = 0x7ff0000000000000 <;>
    by_cases yy : GoLean.Math.multiplyWords y y = 0x7ff0000000000000 <;>
      simp [sumSquares, atanSumSpec, infinity, xx, yy]

theorem atan_general_components (arm64 fused : Bool) (re im : BitVec 64)
    (imNonzero : im.toNat % 2^63 ≠ 0)
    (notImaginaryAxis : ¬ (re.toNat % 2^63 = 0 ∧ im.toNat % 2^63 ≤ 0x3ff0000000000000))
    (reFinite : re.toNat % 2^63 < 0x7ff0000000000000)
    (imFinite : im.toNat % 2^63 < 0x7ff0000000000000) :
    atan arm64 fused re im =
      let x := re.toNat
      let y := im.toNat
      let denominator := atanDifferenceSpec arm64 y (atanDifferenceSpec arm64 x 0x3ff0000000000000)
      let below := atanSumSpec arm64 fused x (GoLean.Math.subtractWords y 0x3ff0000000000000)
      if denominator % 2^63 = 0 ∨ below % 2^63 = 0 then (none, none)
      else
        let angle := GoLean.Math.atan2Word fused (BitVec.ofNat 64 (doubleWord x))
          (BitVec.ofNat 64 denominator)
        let real := (angle.bind (multiplyWordsIEEE 0x3fe0000000000000)).map fun word =>
          if word ≥ 2^63 then word else reducePi (arm64 || fused) word
        let above := atanSumSpec arm64 fused x (GoLean.Math.addWords y 0x3ff0000000000000)
        let imaginary := (divideWordsIEEE above below).bind
          (GoLean.Math.logWord arm64 ∘ BitVec.ofNat 64) |>.bind (multiplyWordsIEEE 0x3fd0000000000000)
        (real, imaginary) := by
  have reNotInf : re.toNat % 2^63 ≠ 0x7ff0000000000000 := by omega
  have imNotInf : im.toNat % 2^63 ≠ 0x7ff0000000000000 := by omega
  have reNotNaN : ¬ 0x7ff0000000000000 < re.toNat % 2^63 := by omega
  have imNotNaN : ¬ 0x7ff0000000000000 < im.toNat % 2^63 := by omega
  have negative (word : Nat) : (sign word ≠ 0) = (2^63 ≤ word) := by
    unfold sign magnitude
    exact propext (by omega)
  simp only [atan, atanGeneral, magnitude, one, infinity, half, quarter, bv, imNonzero,
    notImaginaryAxis, reNotInf, imNotInf, reNotNaN, imNotNaN, decide_false, Bool.false_or,
    ite_false, atanDifference_eq_spec, atanSum_eq_spec, negative]
  by_cases aZero : atanDifferenceSpec arm64 im.toNat
      (atanDifferenceSpec arm64 re.toNat 0x3ff0000000000000) % 2^63 = 0 <;>
    by_cases bZero : atanSumSpec arm64 fused re.toNat
        (GoLean.Math.subtractWords im.toNat 0x3ff0000000000000) % 2^63 = 0 <;>
      simp [aZero, bZero]

/-- Go 1.27.0 src/math/cmplx/asin.go:217–221. Rotate into the circular
function by multiplication by i, then rotate the result back. -/
def atanh (arm64 fused : Bool) (re im : BitVec 64) : ComplexWords :=
  let (r, i) := atan arm64 fused (im ^^^ 0x8000000000000000) re
  (i, r.map GoLean.Math.negateWord)

theorem atanh_rotation (arm64 fused : Bool) (re im : BitVec 64) :
    (atanh arm64 fused re im).1 = (atan arm64 fused (im ^^^ 0x8000000000000000) re).2 := rfl

theorem atanh_components (arm64 fused : Bool) (re im : BitVec 64) :
    atanh arm64 fused re im =
      ((atan arm64 fused (im ^^^ 0x8000000000000000) re).2,
       (atan arm64 fused (im ^^^ 0x8000000000000000) re).1.map
         (fun word => word ^^^ 0x8000000000000000)) := rfl

end GoLean.Math.Cmplx
