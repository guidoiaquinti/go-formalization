import GoLean.Math.Cmplx.Sqrt
import GoLean.Math.Cmplx.Logarithms
import GoLean.Math.Asin
import GoLean.Math.Asinh

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000
private def one : Nat := 0x3ff0000000000000
private def halfPi : Nat := 0x3ff921fb54442d18
private def quarterPi : Nat := 0x3fe921fb54442d18
private def negativeZero : Nat := 2^63
private def magnitude (word : Nat) : Nat := word % 2^63
private def sign (word : Nat) : Nat := word - magnitude word
private def bv := BitVec.ofNat 64

private def addIEEE (x y : Nat) : Option Nat :=
  if magnitude x > infinity || magnitude y > infinity then none
  else if magnitude x = infinity && magnitude y = infinity then
    if x = y then some x else none
  else if magnitude x = infinity then some x
  else if magnitude y = infinity then some y
  else if x = negativeZero && y = negativeZero then some negativeZero
  else some (GoLean.Math.addWords x y)

private def nanWord (component : Option Nat) : BitVec 64 :=
  bv (component.getD 0x7ff8000000000001)

private def squareReal (arm64 : Bool) (x y : Nat) : Option Nat := do
  let xx ← multiplyWordsIEEE x x
  if arm64 && magnitude y < infinity then
    if xx = infinity then some xx
    else some (GoLean.Math.multiplyAddWords true (GoLean.Math.negateWord y) y xx)
  else
    let yy ← multiplyWordsIEEE y y
    addIEEE xx (GoLean.Math.negateWord yy)

private def squareImag (fused : Bool) (x y : Nat) : Option Nat := do
  let xy ← multiplyWordsIEEE x y
  if magnitude xy = infinity || magnitude xy = 0 then addIEEE xy xy
  else if fused then some (GoLean.Math.multiplyAddWords true x y xy)
  else addIEEE xy xy

private def asinGeneral (arm64 fused : Bool) (x y : Nat) : ComplexWords :=
  let xx := squareReal arm64 x y
  let xy := squareImag fused x y
  let re := xx.bind (fun word => addIEEE one (GoLean.Math.negateWord word))
  let im := xy.map GoLean.Math.negateWord
  let (r, i) := sqrt arm64 fused (nanWord re) (nanWord im)
  let reSum := r.bind (addIEEE (GoLean.Math.negateWord y))
  let imSum := i.bind (addIEEE x)
  let (r, i) := log arm64 fused (nanWord reSum, nanWord imSum)
  (i, r.map GoLean.Math.negateWord)

/-- Go 1.27.0 src/math/cmplx/asin.go:51–84. Dispatch axis and nonfinite
shortcuts before the rounded square, square root and logarithm. -/
def asin (arm64 fused : Bool) (re im : BitVec 64) : ComplexWords :=
  let x := re.toNat
  let y := im.toNat
  let a := magnitude x
  let b := magnitude y
  if b = 0 ∧ a ≤ one then (GoLean.Math.asinWord arm64 fused re, some y)
  else if a = 0 ∧ b ≤ one then (some x, GoLean.Math.asinhWord arm64 fused im)
  else if b > infinity then
    if a = 0 then (some x, none)
    else if a = infinity then (none, some x)
    else (none, none)
  else if b = infinity then
    if a > infinity then (none, some y)
    else if a = infinity then (some (sign x + quarterPi), some y)
    else (some (sign x), some y)
  else if a = infinity then (some (sign x + halfPi), some (sign y + infinity))
  else asinGeneral arm64 fused x y

theorem asin_realAxis (arm64 fused : Bool) (re im : BitVec 64)
    (zero : im.toNat % 2^63 = 0) (unit : re.toNat % 2^63 ≤ 0x3ff0000000000000) :
    (asin arm64 fused re im).2 = some im.toNat := by
  simp [asin, magnitude, one, zero, unit]

/-- Go 1.27.0 src/math/cmplx/asin.go:133–136. Subtract the real
component of Asin from pi/2 and negate the imaginary component. -/
def acos (arm64 fused : Bool) (re im : BitVec 64) : ComplexWords :=
  let (r, i) := asin arm64 fused re im
  (r.bind (fun word => addIEEE halfPi (GoLean.Math.negateWord word)), i.map GoLean.Math.negateWord)

theorem acos_imag (arm64 fused : Bool) (re im : BitVec 64) :
    (acos arm64 fused re im).2 = (asin arm64 fused re im).2.map GoLean.Math.negateWord := rfl

theorem acos_components (arm64 fused : Bool) (re im : BitVec 64) :
    acos arm64 fused re im =
      ((asin arm64 fused re im).1.bind (fun word =>
        let negative := word ^^^ 0x8000000000000000
        if negative % 2^63 > 0x7ff0000000000000 then none
        else if negative % 2^63 = 0x7ff0000000000000 then some negative
        else some (GoLean.Math.addWords 0x3ff921fb54442d18 negative)),
       (asin arm64 fused re im).2.map (fun word => word ^^^ 0x8000000000000000)) := by
  unfold acos
  rcases asin arm64 fused re im with ⟨r, i⟩
  rcases r with _ | r <;>
    simp [addIEEE, magnitude, infinity, halfPi, negativeZero, GoLean.Math.negateWord] <;> rfl

/-- Go 1.27.0 src/math/cmplx/asin.go:87–117. The axis and IEEE shortcuts
precede the rounded square and the logarithm of the sum with a square root. -/
def asinh (arm64 fused : Bool) (re im : BitVec 64) : ComplexWords :=
  let x := re.toNat
  let y := im.toNat
  let a := magnitude x
  let b := magnitude y
  if b = 0 ∧ a ≤ one then (GoLean.Math.asinhWord arm64 fused re, some y)
  else if a = 0 ∧ b ≤ one then (some x, GoLean.Math.asinWord arm64 fused im)
  else if a = infinity then
    if b = infinity then (some x, some (sign y + quarterPi))
    else if b > infinity then (some x, none)
    else (some x, some (sign y))
  else if a > infinity then
    if b = 0 then (none, some y)
    else if b = infinity then (some y, none)
    else (none, none)
  else if b = infinity then (some (sign x + infinity), some (sign y + halfPi))
  else
    let rr := (squareReal arm64 x y).bind (addIEEE one)
    let ii := squareImag fused x y
    let (r, i) := sqrt arm64 fused (nanWord rr) (nanWord ii)
    log arm64 fused (nanWord (r.bind (addIEEE x)), nanWord (i.bind (addIEEE y)))

theorem asinh_realAxis (arm64 fused : Bool) (re im : BitVec 64)
    (zero : im.toNat % 2^63 = 0) (unit : re.toNat % 2^63 ≤ 0x3ff0000000000000) :
    (asinh arm64 fused re im).2 = some im.toNat := by
  simp [asinh, magnitude, one, zero, unit]

theorem asinh_realAxis_components (arm64 fused : Bool) (re im : BitVec 64)
    (zero : im.toNat % 2^63 = 0) (unit : re.toNat % 2^63 ≤ 0x3ff0000000000000) :
    asinh arm64 fused re im = (GoLean.Math.asinhWord arm64 fused re, some im.toNat) := by
  simp [asinh, magnitude, one, zero, unit]

theorem asinh_imaginaryAxis (arm64 fused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imNonzero : im.toNat % 2^63 ≠ 0)
    (unit : im.toNat % 2^63 ≤ 0x3ff0000000000000) :
    asinh arm64 fused re im = (some re.toNat, GoLean.Math.asinWord arm64 fused im) := by
  simp [asinh, magnitude, one, reZero, imNonzero, unit]

theorem asinh_infiniteReal (arm64 fused : Bool) (re im : BitVec 64)
    (reInfinite : re.toNat % 2^63 = 0x7ff0000000000000) :
    asinh arm64 fused re im =
      (some re.toNat, if im.toNat % 2^63 = 0x7ff0000000000000 then
        some (im.toNat / 2^63 * 2^63 + 0x3fe921fb54442d18)
      else if im.toNat % 2^63 > 0x7ff0000000000000 then none
      else some (im.toNat / 2^63 * 2^63)) := by
  have signed : im.toNat - im.toNat % 2^63 = im.toNat / 2^63 * 2^63 := by omega
  by_cases inf : im.toNat % 2^63 = 0x7ff0000000000000 <;>
    by_cases nan : im.toNat % 2^63 > 0x7ff0000000000000 <;>
      simp [asinh, magnitude, one, infinity, sign, quarterPi, reInfinite, inf, nan, signed] <;> omega

theorem asinh_nanReal (arm64 fused : Bool) (re im : BitVec 64)
    (reNaN : 0x7ff0000000000000 < re.toNat % 2^63) :
    asinh arm64 fused re im =
      if im.toNat % 2^63 = 0 then (none, some im.toNat)
      else if im.toNat % 2^63 = 0x7ff0000000000000 then (some im.toNat, none)
      else (none, none) := by
  have reNonzero : re.toNat % 2^63 ≠ 0 := by omega
  have reNotUnit : ¬ re.toNat % 2^63 ≤ 0x3ff0000000000000 := by omega
  by_cases imZero : im.toNat % 2^63 = 0 <;>
    by_cases imInfinite : im.toNat % 2^63 = 0x7ff0000000000000 <;>
      simp [asinh, magnitude, one, infinity, Nat.ne_of_gt reNaN, reNaN, reNonzero, reNotUnit,
        imZero, imInfinite]

theorem asinh_infiniteImaginary (arm64 fused : Bool) (re im : BitVec 64)
    (reFinite : re.toNat % 2^63 < 0x7ff0000000000000)
    (imInfinite : im.toNat % 2^63 = 0x7ff0000000000000) :
    asinh arm64 fused re im =
      (some (re.toNat / 2^63 * 2^63 + 0x7ff0000000000000),
       some (im.toNat / 2^63 * 2^63 + 0x3ff921fb54442d18)) := by
  have reSign : re.toNat - re.toNat % 2^63 = re.toNat / 2^63 * 2^63 := by omega
  have imSign : im.toNat - im.toNat % 2^63 = im.toNat / 2^63 * 2^63 := by omega
  have reNotInf : re.toNat % 2^63 ≠ 0x7ff0000000000000 := by omega
  have reNotNaN : ¬ 0x7ff0000000000000 < re.toNat % 2^63 := by omega
  simp [asinh, magnitude, one, infinity, halfPi, sign, imInfinite, reNotInf,
    reNotNaN, reSign] <;> omega

/-- Word-level sum used in the Asinh specification. The NaN test comes
first, then each combination of infinite and finite operands. -/
private def asinhRoundedSum (x y : Nat) : Option Nat :=
  if x % 2^63 > 0x7ff0000000000000 ∨ y % 2^63 > 0x7ff0000000000000 then none
  else
    match decide (x % 2^63 = 0x7ff0000000000000), decide (y % 2^63 = 0x7ff0000000000000) with
    | true, true => if x = y then some x else none
    | true, false => some x
    | false, true => some y
    | false, false =>
      if x = 0x8000000000000000 ∧ y = 0x8000000000000000 then some 0x8000000000000000
      else some (GoLean.Math.addWords x y)

private theorem addIEEE_eq_asinhRoundedSum : addIEEE = asinhRoundedSum := by
  funext x y
  by_cases xNaN : x % 2^63 > 0x7ff0000000000000 <;>
    by_cases yNaN : y % 2^63 > 0x7ff0000000000000 <;>
    by_cases xInf : x % 2^63 = 0x7ff0000000000000 <;>
    by_cases yInf : y % 2^63 = 0x7ff0000000000000 <;>
    simp [addIEEE, asinhRoundedSum, magnitude, infinity, negativeZero, xNaN, yNaN, xInf, yInf]
  by_cases xZero : x = 0x8000000000000000 <;>
    by_cases yZero : y = 0x8000000000000000 <;> simp [xZero, yZero]

private def squareRealSpec (arm64 : Bool) (x y : Nat) : Option Nat := do
  let xx ← multiplyWordsIEEE x x
  if arm64 && y % 2^63 < 0x7ff0000000000000 then
    if xx = 0x7ff0000000000000 then some xx
    else some (GoLean.Math.multiplyAddWords true (y ^^^ 2^63) y xx)
  else
    let yy ← multiplyWordsIEEE y y
    asinhRoundedSum xx (yy ^^^ 2^63)

private def squareImagSpec (fused : Bool) (x y : Nat) : Option Nat := do
  let xy ← multiplyWordsIEEE x y
  if xy % 2^63 = 0x7ff0000000000000 || xy % 2^63 = 0 then asinhRoundedSum xy xy
  else if fused then some (GoLean.Math.multiplyAddWords true x y xy)
  else asinhRoundedSum xy xy

private theorem squareReal_eq_spec : squareReal = squareRealSpec := by
  funext arm64 x y
  simp only [squareReal, squareRealSpec, addIEEE_eq_asinhRoundedSum]
  rfl

private theorem squareImag_eq_spec : squareImag = squareImagSpec := by
  funext fused x y
  simp only [squareImag, squareImagSpec, addIEEE_eq_asinhRoundedSum]
  rfl

theorem asinh_general_components (arm64 fused : Bool) (re im : BitVec 64)
    (notRealAxis : ¬ (im.toNat % 2^63 = 0 ∧ re.toNat % 2^63 ≤ 0x3ff0000000000000))
    (notImaginaryAxis : ¬ (re.toNat % 2^63 = 0 ∧ im.toNat % 2^63 ≤ 0x3ff0000000000000))
    (reFinite : re.toNat % 2^63 < 0x7ff0000000000000)
    (imNotInfinite : im.toNat % 2^63 ≠ 0x7ff0000000000000) :
    asinh arm64 fused re im =
      let rr := (squareRealSpec arm64 re.toNat im.toNat).bind (asinhRoundedSum 0x3ff0000000000000)
      let ii := squareImagSpec fused re.toNat im.toNat
      let (r, i) := sqrt arm64 fused
        (BitVec.ofNat 64 (rr.getD 0x7ff8000000000001))
        (BitVec.ofNat 64 (ii.getD 0x7ff8000000000001))
      log arm64 fused
        (BitVec.ofNat 64 ((r.bind (asinhRoundedSum re.toNat)).getD 0x7ff8000000000001),
         BitVec.ofNat 64 ((i.bind (asinhRoundedSum im.toNat)).getD 0x7ff8000000000001)) := by
  have reNotInf : re.toNat % 2^63 ≠ 0x7ff0000000000000 := by omega
  have reNotNaN : ¬ 0x7ff0000000000000 < re.toNat % 2^63 := by omega
  simp only [asinh, magnitude, one, infinity, notRealAxis, notImaginaryAxis, reNotInf,
    reNotNaN, imNotInfinite, ite_false, squareReal_eq_spec, squareImag_eq_spec, addIEEE_eq_asinhRoundedSum]
  rfl

theorem asin_realAxis_components (arm64 fused : Bool) (re im : BitVec 64)
    (zero : im.toNat % 2^63 = 0) (unit : re.toNat % 2^63 ≤ 0x3ff0000000000000) :
    asin arm64 fused re im = (GoLean.Math.asinWord arm64 fused re, some im.toNat) := by
  simp [asin, magnitude, one, zero, unit]

theorem asin_imaginaryAxis (arm64 fused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imNonzero : im.toNat % 2^63 ≠ 0)
    (unit : im.toNat % 2^63 ≤ 0x3ff0000000000000) :
    asin arm64 fused re im = (some re.toNat, GoLean.Math.asinhWord arm64 fused im) := by
  simp [asin, magnitude, one, reZero, imNonzero, unit]

theorem asin_nanImaginary (arm64 fused : Bool) (re im : BitVec 64)
    (imNaN : 0x7ff0000000000000 < im.toNat % 2^63) :
    asin arm64 fused re im =
      if re.toNat % 2^63 = 0 then (some re.toNat, none)
      else if re.toNat % 2^63 = 0x7ff0000000000000 then (none, some re.toNat)
      else (none, none) := by
  have imNonzero : im.toNat % 2^63 ≠ 0 := by omega
  have imNotUnit : ¬ im.toNat % 2^63 ≤ 0x3ff0000000000000 := by omega
  by_cases reZero : re.toNat % 2^63 = 0 <;>
    by_cases reInfinite : re.toNat % 2^63 = 0x7ff0000000000000 <;>
    simp [asin, magnitude, one, infinity, imNaN, imNonzero, imNotUnit, reZero, reInfinite]

theorem asin_infiniteImaginary (arm64 fused : Bool) (re im : BitVec 64)
    (imInfinite : im.toNat % 2^63 = 0x7ff0000000000000) :
    asin arm64 fused re im =
      (if re.toNat % 2^63 > 0x7ff0000000000000 then none
       else if re.toNat % 2^63 = 0x7ff0000000000000 then
         some (re.toNat / 2^63 * 2^63 + 0x3fe921fb54442d18)
       else some (re.toNat / 2^63 * 2^63), some im.toNat) := by
  have reSign : re.toNat - re.toNat % 2^63 = re.toNat / 2^63 * 2^63 := by omega
  by_cases reNaN : re.toNat % 2^63 > 0x7ff0000000000000 <;>
    by_cases reInfinite : re.toNat % 2^63 = 0x7ff0000000000000 <;>
      simp [asin, magnitude, one, infinity, sign, quarterPi, imInfinite, reNaN, reInfinite, reSign] <;> omega

theorem asin_infiniteReal (arm64 fused : Bool) (re im : BitVec 64)
    (reInfinite : re.toNat % 2^63 = 0x7ff0000000000000)
    (imFinite : im.toNat % 2^63 < 0x7ff0000000000000) :
    asin arm64 fused re im =
      (some (re.toNat / 2^63 * 2^63 + 0x3ff921fb54442d18),
       some (im.toNat / 2^63 * 2^63 + 0x7ff0000000000000)) := by
  have imNotInf : im.toNat % 2^63 ≠ 0x7ff0000000000000 := by omega
  have imNotNaN : ¬ 0x7ff0000000000000 < im.toNat % 2^63 := by omega
  have reSign : re.toNat - 0x7ff0000000000000 = re.toNat / 2^63 * 2^63 := by omega
  have imSign : im.toNat - im.toNat % 2^63 = im.toNat / 2^63 * 2^63 := by omega
  simp [asin, magnitude, one, infinity, sign, halfPi, reInfinite, imNotInf, imNotNaN, reSign, imSign]

theorem asin_general_components (arm64 fused : Bool) (re im : BitVec 64)
    (notRealAxis : ¬ (im.toNat % 2^63 = 0 ∧ re.toNat % 2^63 ≤ 0x3ff0000000000000))
    (notImaginaryAxis : ¬ (re.toNat % 2^63 = 0 ∧ im.toNat % 2^63 ≤ 0x3ff0000000000000))
    (imFinite : im.toNat % 2^63 < 0x7ff0000000000000)
    (reNotInfinite : re.toNat % 2^63 ≠ 0x7ff0000000000000) :
    asin arm64 fused re im =
      let rr := (squareRealSpec arm64 re.toNat im.toNat).bind
        (fun word => asinhRoundedSum 0x3ff0000000000000 (word ^^^ 2^63))
      let ii := (squareImagSpec fused re.toNat im.toNat).map (fun word => word ^^^ 2^63)
      let (r, i) := sqrt arm64 fused
        (BitVec.ofNat 64 (rr.getD 0x7ff8000000000001))
        (BitVec.ofNat 64 (ii.getD 0x7ff8000000000001))
      let (logRe, logIm) := log arm64 fused
        (BitVec.ofNat 64 ((r.bind (asinhRoundedSum (im.toNat ^^^ 2^63))).getD 0x7ff8000000000001),
         BitVec.ofNat 64 ((i.bind (asinhRoundedSum re.toNat)).getD 0x7ff8000000000001))
      (logIm, logRe.map (fun word => word ^^^ 2^63)) := by
  have imNotInf : im.toNat % 2^63 ≠ 0x7ff0000000000000 := by omega
  have imNotNaN : ¬ 0x7ff0000000000000 < im.toNat % 2^63 := by omega
  simp only [asin, magnitude, one, infinity, notRealAxis, notImaginaryAxis, imNotInf,
    imNotNaN, reNotInfinite, ite_false, asinGeneral, squareReal_eq_spec, squareImag_eq_spec,
    addIEEE_eq_asinhRoundedSum]
  rfl

/-- Go 1.27.0 src/math/cmplx/asin.go:139–148. Select the signed half-pi
for zero, otherwise rotate the result of Acos according to its imaginary part. -/
def acosh (arm64 fused : Bool) (re im : BitVec 64) : ComplexWords :=
  if magnitude re.toNat = 0 ∧ magnitude im.toNat = 0 then
    (some 0, some (sign im.toNat + halfPi))
  else
    let (r, i) := acos arm64 fused re im
    if i.any (fun word => magnitude word = 0 || word ≥ negativeZero) then
      (i.map GoLean.Math.negateWord, r)
    else (i, r.map GoLean.Math.negateWord)

theorem acosh_zero (arm64 fused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imZero : im.toNat % 2^63 = 0) :
    acosh arm64 fused re im = (some 0, some (im.toNat + 0x3ff921fb54442d18)) := by
  simp [acosh, sign, halfPi, magnitude, reZero, imZero]


theorem acosh_nonzero_rotation (arm64 fused : Bool) (re im : BitVec 64)
    (nonzero : ¬ (re.toNat % 2^63 = 0 ∧ im.toNat % 2^63 = 0)) :
    acosh arm64 fused re im =
      let (r, i) := acos arm64 fused re im
      match i with
      | none => (none, r.map (fun word => word ^^^ 0x8000000000000000))
      | some word =>
        if word % 2^63 = 0 ∨ 2^63 ≤ word then (some (word ^^^ 0x8000000000000000), r)
        else (some word, r.map (fun v => v ^^^ 0x8000000000000000)) := by
  simp only [acosh, magnitude, nonzero, ite_false, negativeZero]
  rcases acos arm64 fused re im with ⟨r, i⟩
  have negate : GoLean.Math.negateWord = (fun word => word ^^^ 0x8000000000000000) := rfl
  rcases i with _ | word
  · simp [negate]
  · by_cases zero : word % 2^63 = 0 <;> simp [negate, zero]

end GoLean.Math.Cmplx
