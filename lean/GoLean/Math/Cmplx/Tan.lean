import GoLean.Math.Cmplx.Words
import GoLean.Math.Cos
import GoLean.Math.Sinh
import GoLean.Math.Cosh

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000
private def one : Nat := 0x3ff0000000000000
private def pi : Nat := 0x400921fb54442d18
private def magnitude (word : Nat) : Nat := word % 2^63
private def signWord (word : Nat) : Nat := word - magnitude word
private def limb (word : Nat) : Nat := word % 2^64

private def inversePiWords : Array Nat := #[
  0, 0x517cc1b727220a94, 0xfe13abe8fa9a6ee0, 0x6db14acc9e21c820,
  0xff28b1d5ef5de2b0, 0xdb92371d2126e970, 0x0324977504e8c90e,
  0x7f0ef58e5894d39f, 0x74411afa975da242, 0x74ce38135a2fbf20,
  0x9cc8eb1cc1a99cfa, 0x4e422fc5defc941d, 0x8ffc4bffef02cc07,
  0xf79788c5ad05368f, 0xb69b3f6793e584db, 0xa7a31fb34f2ff516,
  0xba93dd63f5f2f8bd, 0x9e839cfbc5294975, 0x35fdafd88fc6ae84,
  0x2b0198237e3db5d5]

private def inversePiWindow (index shift : Nat) : Nat :=
  limb (inversePiWords[index]! <<< shift) ||| (inversePiWords[index + 1]! >>> (64 - shift))

/-- The nonnegative finite reduction in Go 1.27.0 src/math/cmplx/tan.go:122–217. -/
def reducePi (fused : Bool) (x : Nat) : Nat :=
  if magnitude x = 0 then x
  else if magnitude x < 0x41d0000000000000 then
    let quotient := GoLean.Math.divideWords x pi
    let t := GoLean.Math.addWords quotient 0x3fe0000000000000
    let integral := (GoLean.Math.signedUnits t).tdiv (2^1074)
    let count := GoLean.Math.roundSigned (integral * 2^1074) 1
    let a := GoLean.Math.multiplyAddWords fused count 0xc00921fb40000000 x
    let b := GoLean.Math.multiplyAddWords fused count 0xbe84442d00000000 a
    GoLean.Math.multiplyAddWords fused count 0xbd08469898cc5170 b
  else
    let exp := (x >>> 52) % 2048 - 1011
    let digit := exp / 64
    let shift := exp % 64
    let mantissa := x % 2^52 + 2^52
    let z0 := inversePiWindow digit shift
    let z1 := inversePiWindow (digit + 1) shift
    let z2 := inversePiWindow (digit + 2) shift
    let low := limb (z1 * mantissa) + ((z2 * mantissa) >>> 64)
    let high := limb (z0 * mantissa + ((z1 * mantissa) >>> 64) + (low >>> 64))
    let lz := if high = 0 then 64 else 63 - high.log2
    let normalized := limb (high <<< (lz + 1)) ||| (if lz < 64 then limb low >>> (63 - lz) else 0)
    let encoded := (normalized >>> 12) ||| ((1022 - lz) <<< 52)
    let fraction := if encoded > 0x3fe0000000000000 then GoLean.Math.subtractWords encoded one else encoded
    GoLean.Math.multiplyWords pi fraction

private def floatNat (n : Nat) : Nat :=
  GoLean.Math.roundSigned (Int.ofNat n * 2^1074) 1

private def seriesLoop (fused : Bool) (fuel x y n factorial xPow yPow sum : Nat) : Nat :=
  match fuel with
  | 0 => sum
  | fuel + 1 =>
    let f := GoLean.Math.multiplyWords (GoLean.Math.multiplyWords factorial (floatNat (n+1))) (floatNat (n+2))
    let xp := GoLean.Math.multiplyWords xPow x
    let yp := GoLean.Math.multiplyWords yPow y
    let numerator := GoLean.Math.multiplyAddWords fused xPow x yp
    let u := GoLean.Math.divideWords numerator f
    let d := GoLean.Math.addWords sum u
    let f := GoLean.Math.multiplyWords (GoLean.Math.multiplyWords f (floatNat (n+3))) (floatNat (n+4))
    let yNext := GoLean.Math.multiplyWords yp y
    let numerator := GoLean.Math.multiplyAddWords fused xp (GoLean.Math.negateWord x) yNext
    let t := GoLean.Math.divideWords numerator f
    let d := GoLean.Math.addWords d t
    let relative := divideWordsIEEE t d
    if relative.any (fun word => magnitude word > 0x3ca0000000000000) then
      seriesLoop fused fuel x y (n+4) f (GoLean.Math.multiplyWords xp x) yNext d
    else d

/-- Go 1.27.0 src/math/cmplx/tan.go:221–258 on the finite cancellation
domain selected by Tan. The fuel bounds the rounded Taylor iteration. -/
def tanSeries (fused : Bool) (x y : Nat) : Nat :=
  let x := reducePi fused (magnitude x)
  let y := magnitude y
  seriesLoop fused 64 (GoLean.Math.multiplyWords x x) (GoLean.Math.multiplyWords y y) 0 one one one 0

private structure SeriesState where
  degree : Nat
  factorial : Nat
  realPower : Nat
  imagPower : Nat
  total : Nat

/-- Advance one Taylor term by two degrees. The signed real factor is
used for the numerator; the next power itself keeps its original sign. -/
private def addSeriesTerm (fused subtract : Bool) (x y : Nat) (state : SeriesState) :
    SeriesState × Nat :=
  let degree := state.degree + 2
  let factorial := GoLean.Math.multiplyWords
    (GoLean.Math.multiplyWords state.factorial (floatNat (state.degree + 1))) (floatNat degree)
  let realPower := GoLean.Math.multiplyWords state.realPower x
  let imagPower := GoLean.Math.multiplyWords state.imagPower y
  let factor := if subtract then GoLean.Math.negateWord x else x
  let numerator := GoLean.Math.multiplyAddWords fused state.realPower factor imagPower
  let term := GoLean.Math.divideWords numerator factorial
  (⟨degree, factorial, realPower, imagPower, GoLean.Math.addWords state.total term⟩, term)

/-- Go stops for a NaN ratio or an absolute rounded ratio at most 2^-53. -/
private def seriesSignificant (term total : Nat) : Bool :=
  match divideWordsIEEE term total with
  | none => false
  | some ratio => decide (magnitude ratio > 0x3ca0000000000000)

private def seriesPairs (fused : Bool) (x y : Nat) : Nat → SeriesState → Nat
  | 0, state => state.total
  | fuel + 1, state =>
    let (afterSum, _) := addSeriesTerm fused false x y state
    let (afterDifference, term) := addSeriesTerm fused true x y afterSum
    if seriesSignificant term afterDifference.total then
      seriesPairs fused x y fuel afterDifference
    else afterDifference.total

private theorem seriesLoop_pairs (fused : Bool) (x y fuel : Nat) (state : SeriesState) :
    seriesLoop fused fuel x y state.degree state.factorial state.realPower state.imagPower
      state.total = seriesPairs fused x y fuel state := by
  induction fuel generalizing state with
  | zero => rfl
  | succ fuel ih =>
    simp only [seriesLoop, seriesPairs, addSeriesTerm, seriesSignificant, ite_true, ite_false,
      Bool.false_eq_true]
    have agrees (ratio : Option Nat) :
        (ratio.any fun word => decide (magnitude word > 0x3ca0000000000000)) =
          (match ratio with
           | none => false
           | some word => decide (magnitude word > 0x3ca0000000000000)) := by
      cases ratio <;> rfl
    simp only [agrees, Nat.add_assoc, Nat.reduceAdd]
    rw [← ih]

/-- Starting with unit powers and factorial, apply paired sum and difference
terms and test the rounded ratio immediately after each pair. The identity
covers the entire modeled iteration, including the fuel boundary. -/
theorem tanSeries_pairs (fused : Bool) (x y : Nat) :
    tanSeries fused x y =
      let reduced := reducePi fused (magnitude x)
      let absImag := magnitude y
      seriesPairs fused (GoLean.Math.multiplyWords reduced reduced)
        (GoLean.Math.multiplyWords absImag absImag) 64 ⟨0, one, one, one, 0⟩ :=
  seriesLoop_pairs fused (GoLean.Math.multiplyWords (reducePi fused (magnitude x))
    (reducePi fused (magnitude x))) (GoLean.Math.multiplyWords (magnitude y) (magnitude y)) 64
      ⟨0, one, one, one, 0⟩

set_option exponentiation.threshold 4096 in
/-- For nonzero input below the cutoff, convert the rounded quotient plus
    one-half to an integer before applying all three signed Pi parts. The
    fold fixes the subtraction order and preserves the selected FMA mode. -/
theorem reducePi_codyWaite (fused : Bool) (x : Nat)
    (nonzero : x % 2^63 ≠ 0) (small : x % 2^63 < 0x41d0000000000000) :
    reducePi fused x =
      let scaled := GoLean.Math.signedUnits
        (GoLean.Math.addWords (GoLean.Math.divideWords x 0x400921fb54442d18)
          0x3fe0000000000000)
      let count := GoLean.Math.roundSigned ((scaled.tdiv (2^1074)) * 2^1074) 1
      [0xc00921fb40000000, 0xbe84442d00000000, 0xbd08469898cc5170].foldl
        (fun remainder part => GoLean.Math.multiplyAddWords fused count part remainder) x := by
  simp [reducePi, magnitude, pi, nonzero, small]

/-- Express the retained two words of the Payne–Hanek product without
    explicit carry. The product of the low window word contributes only
    above the low 64 discarded bits. -/
private theorem reducePi_product (p0 p1 p2 : Nat) :
    let lo := limb p1 + (p2 >>> 64)
    let hi := limb (p0 + (p1 >>> 64) + (lo >>> 64))
    let product := p0 * 2^64 + p1 + p2 / 2^64
    limb lo = product % 2^64 ∧ hi = (product / 2^64) % 2^64 := by
  simp only [limb, Nat.shiftRight_eq_div_pow]
  omega

set_option maxRecDepth 4096 in
/-- At or above the cutoff, select the three overlapping inverse-Pi
    windows, take the middle two words of their mantissa product, recover
    its binary64 fraction and center fractions above one-half. -/
theorem reducePi_payneHanek (fused : Bool) (x : Nat)
    (large : 0x41d0000000000000 ≤ x % 2^63) :
    reducePi fused x =
      let exponent := (x / 2^52) % 2048 - 1011
      let digit := exponent / 64
      let shift := exponent % 64
      let window := fun i =>
        ((inversePiWords[i]! <<< shift) % 2^64) |||
          (inversePiWords[i+1]! >>> (64 - shift))
      let mantissa := x % 2^52 + 2^52
      let product := window digit * mantissa * 2^64 + window (digit + 1) * mantissa +
        (window (digit + 2) * mantissa) / 2^64
      let lo := product % 2^64
      let hi := (product / 2^64) % 2^64
      let zeros := if hi = 0 then 64 else 63 - hi.log2
      let significand :=
        (hi <<< (zeros + 1)) % 2^64 ||| (if zeros < 64 then lo >>> (63 - zeros) else 0)
      let fraction := (significand >>> 12) ||| ((1022 - zeros) <<< 52)
      GoLean.Math.multiplyWords 0x400921fb54442d18
        (if fraction ≤ 0x3fe0000000000000 then fraction
         else GoLean.Math.subtractWords fraction 0x3ff0000000000000) := by
  have nonzero : x % 2^63 ≠ 0 := by omega
  have notSmall := Nat.not_lt_of_ge large
  let exponent := (x / 2^52) % 2048 - 1011
  let shift := exponent % 64
  let digit := exponent / 64
  let mantissa := x % 2^52 + 2^52
  obtain ⟨low, high⟩ := reducePi_product
    (inversePiWindow digit shift * mantissa)
    (inversePiWindow (digit + 1) shift * mantissa)
    (inversePiWindow (digit + 2) shift * mantissa)
  simp only [reducePi, magnitude, nonzero, notSmall, ite_false, Nat.shiftRight_eq_div_pow x]
  dsimp [exponent, shift, digit, mantissa] at low high
  rw [high, low]
  have center (word : Nat) :
      (if word > 0x3fe0000000000000 then GoLean.Math.subtractWords word one else word) =
        (if word ≤ 0x3fe0000000000000 then word
         else GoLean.Math.subtractWords word 0x3ff0000000000000) := by
    by_cases small : word ≤ 0x3fe0000000000000
    · simp [small, Nat.not_lt_of_ge small]
    · simp [small, Nat.lt_of_not_ge small, one]
  rw [center]
  rfl

def doubleWord (x : Nat) : Nat :=
  (multiplyWordsIEEE x 0x4000000000000000).getD (signWord x + 0x7ff8000000000001)

set_option exponentiation.threshold 4096 in
set_option maxRecDepth 4096 in
theorem reducePi_zero (fused : Bool) : reducePi fused 0 = 0 := by
  cases fused <;> decide

set_option exponentiation.threshold 4096 in
set_option maxRecDepth 4096 in
theorem reducePi_negativeZero (fused : Bool) :
    reducePi fused 0x8000000000000000 = 0x8000000000000000 := by
  cases fused <;> decide

set_option exponentiation.threshold 4096 in
set_option maxRecDepth 4096 in
theorem reducePi_belowHalfPi (fused : Bool) :
    reducePi fused 0x3fd0000000000000 = 0x3fd0000000000000 := by
  cases fused <;> decide

set_option exponentiation.threshold 4096 in
set_option maxRecDepth 4096 in
theorem reducePi_largeCutoff (fused : Bool) :
    reducePi fused 0x41d0000000000000 = 0xbfe54a767d1830ef := by
  cases fused <;> decide

set_option exponentiation.threshold 4096 in
set_option maxRecDepth 4096 in
theorem tanSeries_zero (fused : Bool) : tanSeries fused 0 0 = 0 := by
  cases fused <;> decide

theorem tanSeries_signIndependent (fused : Bool) (x y x' y' : Nat)
    (sameX : x % 2^63 = x' % 2^63) (sameY : y % 2^63 = y' % 2^63) :
    tanSeries fused x y = tanSeries fused x' y' := by
  simp [tanSeries, magnitude, sameX, sameY]

set_option exponentiation.threshold 4096 in
set_option maxRecDepth 4096 in
theorem tanSeries_imaginaryEighth (fused : Bool) :
    tanSeries fused 0 0x3fd0000000000000 = 0x3fa01560b94c28bd := by
  cases fused <;> decide

private def tangent (hyperbolic : Bool) (arm64 expFused trigFused : Bool)
    (xWord yWord : Nat) : ComplexWords :=
  let x := magnitude xWord
  let y := magnitude yWord
  -- In this common ordering x is the circular argument and y the hyperbolic argument.
  let components := fun re im => if hyperbolic then (im, re) else (re, im)
  if y = infinity then
    let circularSign := if x ≥ infinity then signWord xWord else
      (GoLean.Math.sinWord arm64 trigFused (BitVec.ofNat 64 (doubleWord xWord))).map signWord |>.getD 0
    components (some circularSign) (some (signWord yWord + one))
  else if x = 0 ∧ y > infinity then components (some xWord) none
  else
    let doubledX := BitVec.ofNat 64 (doubleWord xWord)
    let doubledY := BitVec.ofNat 64 (doubleWord yWord)
    match GoLean.Math.cosWord arm64 trigFused doubledX, GoLean.Math.coshWord arm64 expFused doubledY with
    | some c, some ch =>
      let sum := if ch = infinity then infinity else GoLean.Math.addWords c ch
      let d := if !hyperbolic && magnitude sum < 0x3fd0000000000000 then
        tanSeries (arm64 || trigFused) doubledX.toNat doubledY.toNat
        else sum
      if magnitude d = 0 then (some infinity, some infinity)
      else
        components ((GoLean.Math.sinWord arm64 trigFused doubledX).bind (divideWordsIEEE · d))
          ((GoLean.Math.sinhWord arm64 trigFused expFused doubledY).bind (divideWordsIEEE · d))
    | _, _ => (none, none)

/-- Go 1.27.0 src/math/cmplx/tan.go:62–81. -/
def tan (arm64 expFused trigFused : Bool) (re im : BitVec 64) : ComplexWords :=
  tangent false arm64 expFused trigFused re.toNat im.toNat

/-- Go 1.27.0 src/math/cmplx/tan.go:96–112. Unlike Tan, this wrapper
does not refine the denominator when it approaches zero. -/
def tanh (arm64 expFused trigFused : Bool) (re im : BitVec 64) : ComplexWords :=
  tangent true arm64 expFused trigFused im.toNat re.toNat

/-- Go 1.27.0 src/math/cmplx/tan.go:288–297. The shared Taylor
series refines the subtraction near multiples of pi. -/
def cot (arm64 expFused trigFused : Bool) (re im : BitVec 64) : ComplexWords :=
  let x := BitVec.ofNat 64 (doubleWord re.toNat)
  let y := BitVec.ofNat 64 (doubleWord im.toNat)
  match GoLean.Math.coshWord arm64 expFused y, GoLean.Math.cosWord arm64 trigFused x with
  | some ch, some c =>
    let difference := if ch = infinity then infinity else GoLean.Math.subtractWords ch c
    let d := if magnitude difference < 0x3fd0000000000000 then
      tanSeries (arm64 || trigFused) x.toNat y.toNat
      else difference
    if magnitude d = 0 then (some infinity, some infinity)
    else
      ((GoLean.Math.sinWord arm64 trigFused x).bind (divideWordsIEEE · d),
        (GoLean.Math.sinhWord arm64 trigFused expFused y).bind
          (fun word => divideWordsIEEE (GoLean.Math.negateWord word) d))
  | _, _ => (none, none)

set_option exponentiation.threshold 4096 in
set_option maxRecDepth 4096 in
theorem cot_zero (arm64 expFused trigFused : Bool) :
    cot arm64 expFused trigFused 0 0 = (some infinity, some infinity) := by
  cases arm64 <;> cases expFused <;> cases trigFused <;> decide

theorem tan_nanImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (zero : re.toNat % 2^63 = 0) (nan : 0x7ff0000000000000 < im.toNat % 2^63) :
    tan arm64 expFused trigFused re im = (some re.toNat, none) := by
  simp [tan, tangent, infinity, magnitude, zero, Nat.ne_of_gt nan, nan]

theorem tanh_nanReal (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (zero : im.toNat % 2^63 = 0) (nan : 0x7ff0000000000000 < re.toNat % 2^63) :
    tanh arm64 expFused trigFused re im = (none, some im.toNat) := by
  simp [tanh, tangent, infinity, magnitude, zero, Nat.ne_of_gt nan, nan]


/-- Outside the infinity and zero-NaN shortcuts, when both scalars are available, the model
selects the same rounded denominator and output order as Go Tan. The raw
sum, rather than either summand, determines whether to use the Taylor path. -/
theorem tan_scalarQuotients (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (c ch : Nat) (notInfinite : im.toNat % 2^63 ≠ 0x7ff0000000000000)
    (notZeroNaN : ¬ (re.toNat % 2^63 = 0 ∧ 0x7ff0000000000000 < im.toNat % 2^63))
    (cosine : GoLean.Math.cosWord arm64 trigFused (BitVec.ofNat 64 (doubleWord re.toNat)) = some c)
    (cosh : GoLean.Math.coshWord arm64 expFused (BitVec.ofNat 64 (doubleWord im.toNat)) = some ch) :
    tan arm64 expFused trigFused re im =
      let sum := if ch = 0x7ff0000000000000 then ch else GoLean.Math.addWords c ch
      let d := if sum % 2^63 < 0x3fd0000000000000 then
        tanSeries (arm64 || trigFused) (doubleWord re.toNat % 2^64) (doubleWord im.toNat % 2^64)
        else sum
      if d % 2^63 = 0 then (some 0x7ff0000000000000, some 0x7ff0000000000000)
      else
        ((GoLean.Math.sinWord arm64 trigFused (BitVec.ofNat 64 (doubleWord re.toNat))).bind
          (divideWordsIEEE · d),
         (GoLean.Math.sinhWord arm64 trigFused expFused (BitVec.ofNat 64 (doubleWord im.toNat))).bind
          (divideWordsIEEE · d)) := by
  by_cases overflow : ch = 0x7ff0000000000000
  · subst ch
    simp [tan, tangent, magnitude, infinity, notInfinite, notZeroNaN,
      cosine, cosh]
  · simp [tan, tangent, magnitude, infinity, notInfinite, notZeroNaN,
      cosine, cosh, overflow, BitVec.toNat_ofNat]

/-- Unlike Tan, Tanh divides by the original rounded sum, even near poles.
The model's first quotient uses Sinh of the doubled real component. -/
theorem tanh_scalarQuotients (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (c ch : Nat) (notInfinite : re.toNat % 2^63 ≠ 0x7ff0000000000000)
    (notZeroNaN : ¬ (im.toNat % 2^63 = 0 ∧ 0x7ff0000000000000 < re.toNat % 2^63))
    (cosine : GoLean.Math.cosWord arm64 trigFused (BitVec.ofNat 64 (doubleWord im.toNat)) = some c)
    (cosh : GoLean.Math.coshWord arm64 expFused (BitVec.ofNat 64 (doubleWord re.toNat)) = some ch) :
    tanh arm64 expFused trigFused re im =
      let d := if ch = 0x7ff0000000000000 then ch else GoLean.Math.addWords c ch
      if d % 2^63 = 0 then (some 0x7ff0000000000000, some 0x7ff0000000000000)
      else
        ((GoLean.Math.sinhWord arm64 trigFused expFused (BitVec.ofNat 64 (doubleWord re.toNat))).bind
          (divideWordsIEEE · d),
         (GoLean.Math.sinWord arm64 trigFused (BitVec.ofNat 64 (doubleWord im.toNat))).bind
          (divideWordsIEEE · d)) := by
  by_cases overflow : ch = 0x7ff0000000000000
  · subst ch
    simp [tanh, tangent, magnitude, infinity, notInfinite, notZeroNaN,
      cosine, cosh]
  · simp [tanh, tangent, magnitude, infinity, notInfinite, notZeroNaN,
      cosine, cosh, overflow]

/-- Cot uses a difference, refines it below the cutoff, and negates the
hyperbolic numerator before the rounded division. -/
theorem cot_quotients (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (ch c : Nat)
    (cosh : GoLean.Math.coshWord arm64 expFused (BitVec.ofNat 64 (doubleWord im.toNat)) = some ch)
    (cosine : GoLean.Math.cosWord arm64 trigFused (BitVec.ofNat 64 (doubleWord re.toNat)) = some c) :
    cot arm64 expFused trigFused re im =
      let difference := if ch = 0x7ff0000000000000 then ch else GoLean.Math.subtractWords ch c
      let d := if difference % 2^63 < 0x3fd0000000000000 then
        tanSeries (arm64 || trigFused) (doubleWord re.toNat % 2^64) (doubleWord im.toNat % 2^64)
        else difference
      if d % 2^63 = 0 then (some 0x7ff0000000000000, some 0x7ff0000000000000)
      else
        ((GoLean.Math.sinWord arm64 trigFused (BitVec.ofNat 64 (doubleWord re.toNat))).bind
          (divideWordsIEEE · d),
         (GoLean.Math.sinhWord arm64 trigFused expFused (BitVec.ofNat 64 (doubleWord im.toNat))).bind
          (fun word => divideWordsIEEE (GoLean.Math.negateWord word) d)) := by
  by_cases overflow : ch = 0x7ff0000000000000
  · subst ch
    simp [cot, magnitude, infinity, cosh, cosine]
  · simp [cot, magnitude, infinity, cosh, cosine, overflow, BitVec.toNat_ofNat]

theorem tan_infiniteImag_unit (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (infiniteIm : im.toNat % 2^63 = 0x7ff0000000000000) :
    (tan arm64 expFused trigFused re im).2 =
      some (im.toNat - im.toNat % 2^63 + 0x3ff0000000000000) := by
  simp [tan, tangent, magnitude, infinity, infiniteIm, signWord, one]

theorem tanh_infiniteReal_unit (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (infiniteRe : re.toNat % 2^63 = 0x7ff0000000000000) :
    (tanh arm64 expFused trigFused re im).1 =
      some (re.toNat - re.toNat % 2^63 + 0x3ff0000000000000) := by
  simp [tanh, tangent, magnitude, infinity, infiniteRe, signWord, one]


theorem tan_infiniteImag_nonfiniteReal (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (infiniteIm : im.toNat % 2^63 = 0x7ff0000000000000)
    (nonfiniteRe : 0x7ff0000000000000 ≤ re.toNat % 2^63) :
    tan arm64 expFused trigFused re im =
      (some (re.toNat - re.toNat % 2^63),
       some (im.toNat - im.toNat % 2^63 + 0x3ff0000000000000)) := by
  simp [tan, tangent, magnitude, infinity, infiniteIm, nonfiniteRe, signWord, one]

theorem tanh_infiniteReal_nonfiniteImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (infiniteRe : re.toNat % 2^63 = 0x7ff0000000000000)
    (nonfiniteIm : 0x7ff0000000000000 ≤ im.toNat % 2^63) :
    tanh arm64 expFused trigFused re im =
      (some (re.toNat - re.toNat % 2^63 + 0x3ff0000000000000),
       some (im.toNat - im.toNat % 2^63)) := by
  simp [tanh, tangent, magnitude, infinity, infiniteRe, nonfiniteIm, signWord, one]

/-- With a finite circular argument, the zero sign comes from Sine of the
doubled circular argument. Sine returns a positive NaN on doubled overflow. -/
theorem tan_infiniteImag_finiteReal (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (infiniteIm : im.toNat % 2^63 = 0x7ff0000000000000)
    (finiteRe : re.toNat % 2^63 < 0x7ff0000000000000) :
    tan arm64 expFused trigFused re im =
      (some (match GoLean.Math.sinWord arm64 trigFused (BitVec.ofNat 64 (doubleWord re.toNat)) with
        | some sine => sine - sine % 2^63
        | none => 0),
       some (im.toNat - im.toNat % 2^63 + 0x3ff0000000000000)) := by
  simp [tan, tangent, magnitude, infinity, infiniteIm, Nat.not_le_of_lt finiteRe, signWord, one]
  cases GoLean.Math.sinWord arm64 trigFused (BitVec.ofNat 64 (doubleWord re.toNat)) <;>
    simp [signWord, magnitude]

theorem tanh_infiniteReal_finiteImag (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (infiniteRe : re.toNat % 2^63 = 0x7ff0000000000000)
    (finiteIm : im.toNat % 2^63 < 0x7ff0000000000000) :
    tanh arm64 expFused trigFused re im =
      (some (re.toNat - re.toNat % 2^63 + 0x3ff0000000000000),
       some (match GoLean.Math.sinWord arm64 trigFused (BitVec.ofNat 64 (doubleWord im.toNat)) with
        | some sine => sine - sine % 2^63
        | none => 0)) := by
  simp [tanh, tangent, magnitude, infinity, infiniteRe, Nat.not_le_of_lt finiteIm, signWord, one]
  cases GoLean.Math.sinWord arm64 trigFused (BitVec.ofNat 64 (doubleWord im.toNat)) <;>
    simp [signWord, magnitude]

/-- Outside the shortcuts, a NaN cosine or hyperbolic cosine is a NaN
denominator, so both results are NaNs. -/
theorem tan_unavailableDenominator (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (notInfinite : im.toNat % 2^63 ≠ 0x7ff0000000000000)
    (notZeroNaN : ¬ (re.toNat % 2^63 = 0 ∧ 0x7ff0000000000000 < im.toNat % 2^63))
    (unavailable :
      GoLean.Math.cosWord arm64 trigFused (BitVec.ofNat 64 (doubleWord re.toNat)) = none ∨
      GoLean.Math.coshWord arm64 expFused (BitVec.ofNat 64 (doubleWord im.toNat)) = none) :
    tan arm64 expFused trigFused re im = (none, none) := by
  rcases unavailable with cosine | cosh
  · simp [tan, tangent, magnitude, infinity, notInfinite, notZeroNaN, cosine]
  · simp [tan, tangent, magnitude, infinity, notInfinite, notZeroNaN, cosh]

theorem tanh_unavailableDenominator (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (notInfinite : re.toNat % 2^63 ≠ 0x7ff0000000000000)
    (notZeroNaN : ¬ (im.toNat % 2^63 = 0 ∧ 0x7ff0000000000000 < re.toNat % 2^63))
    (unavailable :
      GoLean.Math.cosWord arm64 trigFused (BitVec.ofNat 64 (doubleWord im.toNat)) = none ∨
      GoLean.Math.coshWord arm64 expFused (BitVec.ofNat 64 (doubleWord re.toNat)) = none) :
    tanh arm64 expFused trigFused re im = (none, none) := by
  rcases unavailable with cosine | cosh
  · simp [tanh, tangent, magnitude, infinity, notInfinite, notZeroNaN, cosine]
  · simp [tanh, tangent, magnitude, infinity, notInfinite, notZeroNaN, cosh]

theorem cot_unavailableDenominator (arm64 expFused trigFused : Bool) (re im : BitVec 64)
    (unavailable :
      GoLean.Math.coshWord arm64 expFused (BitVec.ofNat 64 (doubleWord im.toNat)) = none ∨
      GoLean.Math.cosWord arm64 trigFused (BitVec.ofNat 64 (doubleWord re.toNat)) = none) :
    cot arm64 expFused trigFused re im = (none, none) := by
  rcases unavailable with cosh | cosine
  · simp [cot, cosh]
  · simp [cot, cosine]

end GoLean.Math.Cmplx
