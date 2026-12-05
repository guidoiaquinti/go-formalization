import GoLean.Math.Cmplx.Words

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000
private def magnitude (word : Nat) : Nat := word % 2^63
private def scalarSqrt (word : Nat) : Option Nat := GoLean.Math.sqrtWord (BitVec.ofNat 64 word)
private def sign (word : Nat) : Nat := word / 2^63 * 2^63
private def halfWord : Nat := 0x3fe0000000000000

private def sqrtOffAxes (hypotFused sqrtFused : Bool) (re im : Nat) : ComplexWords :=
  let large := (magnitude re ≤ infinity ∧ 0x4010000000000000 < magnitude re) ∨
    (magnitude im ≤ infinity ∧ 0x4010000000000000 < magnitude im)
  let factor := if large then 0x3fd0000000000000 else 0x4350000000000000
  let scale := if large then 0x4000000000000000 else 0x3e40000000000000
  match multiplyWordsIEEE re factor, multiplyWordsIEEE im factor with
  | some a, some b =>
    let negativeB := 2^63 ≤ b ∧ magnitude b ≠ 0
    if magnitude a = infinity then
      if a < 2^63 then (some infinity, some (if negativeB then 2^63 else 0))
      else (some 0, some (if negativeB then 2^63 + infinity else infinity))
    else
      match GoLean.Math.hypotWords hypotFused (BitVec.ofNat 64 a) (BitVec.ofNat 64 b) with
      | none => (none, none)
      | some r =>
        let positiveA := a < 2^63 ∧ a ≠ 0
        let halfA := GoLean.Math.multiplyWords halfWord (magnitude a)
        let radicand := GoLean.Math.multiplyAddWords sqrtFused halfWord r halfA
        match scalarSqrt radicand with
        | none => (none, none)
        | some root =>
          let major := GoLean.Math.multiplyWords root scale
          let minor := GoLean.Math.multiplyWords scale (GoLean.Math.divideWords
            (GoLean.Math.multiplyWords halfWord (magnitude b)) root)
          let (t, r) := if positiveA then (major, minor) else (minor, major)
          (some t, some (if negativeB then r + 2^63 else r))
  | some a, none =>
    if magnitude a = infinity then
      if a < 2^63 then (some infinity, none) else (none, some infinity)
    else (none, none)
  | _, _ => (none, none)

/-- Go 1.27.0 src/math/cmplx/sqrt.go:58–107.
The axial shortcuts precede scaling. The general formula chooses the larger
component from the sign of the scaled real input. -/
def sqrt (hypotFused sqrtFused : Bool) (re im : BitVec 64) : ComplexWords :=
  let a := re.toNat
  let b := im.toNat
  if magnitude b = 0 then
    if magnitude a = 0 then (some 0, some b)
    else if 2^63 ≤ a ∧ magnitude a ≤ infinity then
      (some 0, (scalarSqrt (magnitude a)).map (fun r => r + sign b))
    else (scalarSqrt a, some b)
  else if magnitude b = infinity then (some infinity, some b)
  else if magnitude a = 0 then
    let r := (multiplyWordsIEEE halfWord (magnitude b)).bind scalarSqrt
    (r, r.map (fun v => v + sign b))
  else sqrtOffAxes hypotFused sqrtFused a b

theorem sqrt_zero (hypotFused sqrtFused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imZero : im.toNat % 2^63 = 0) :
    sqrt hypotFused sqrtFused re im = (some 0, some im.toNat) := by
  simp [sqrt, magnitude, reZero, imZero]

theorem sqrt_infiniteImag (hypotFused sqrtFused : Bool) (re im : BitVec 64)
    (infinite : im.toNat % 2^63 = 0x7ff0000000000000) :
    sqrt hypotFused sqrtFused re im = (some 0x7ff0000000000000, some im.toNat) := by
  simp [sqrt, magnitude, infinity, infinite]


theorem sqrt_realAxis (hypotFused sqrtFused : Bool) (re im : BitVec 64)
    (imZero : im.toNat % 2^63 = 0) (reNonzero : re.toNat % 2^63 ≠ 0) :
    sqrt hypotFused sqrtFused re im =
      if 2^63 ≤ re.toNat ∧ re.toNat % 2^63 ≤ 0x7ff0000000000000 then
        (some 0, (GoLean.Math.sqrtWord (BitVec.ofNat 64 (re.toNat % 2^63))).map
          (fun root => root + im.toNat / 2^63 * 2^63))
      else (GoLean.Math.sqrtWord (BitVec.ofNat 64 re.toNat), some im.toNat) := by
  simp [sqrt, magnitude, infinity, sign, scalarSqrt, imZero, reNonzero]

theorem sqrt_imaginaryAxis (hypotFused sqrtFused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imNonzero : im.toNat % 2^63 ≠ 0)
    (imNotInfinite : im.toNat % 2^63 ≠ 0x7ff0000000000000) :
    sqrt hypotFused sqrtFused re im =
      let half := multiplyWordsIEEE 0x3fe0000000000000 (im.toNat % 2^63)
      let root := half.bind (GoLean.Math.sqrtWord ∘ BitVec.ofNat 64)
      (root, root.map (fun word => word + im.toNat / 2^63 * 2^63)) := by
  have scalar : scalarSqrt = GoLean.Math.sqrtWord ∘ BitVec.ofNat 64 := rfl
  simp [sqrt, magnitude, infinity, halfWord, scalar, sign, reZero, imNonzero, imNotInfinite]

/-- Specify scaling and both result components away from the axes.
The sign test uses the scaled imaginary word, including its rounding to zero. -/
theorem sqrt_general_components (hypotFused sqrtFused : Bool) (re im : BitVec 64)
    (reNonzero : re.toNat % 2^63 ≠ 0) (imNonzero : im.toNat % 2^63 ≠ 0)
    (imNotInfinite : im.toNat % 2^63 ≠ 0x7ff0000000000000) :
    sqrt hypotFused sqrtFused re im =
      let large := (re.toNat % 2^63 ≤ 0x7ff0000000000000 ∧ 0x4010000000000000 < re.toNat % 2^63) ∨
        (im.toNat % 2^63 ≤ 0x7ff0000000000000 ∧ 0x4010000000000000 < im.toNat % 2^63)
      let inputScale := if large then 0x3fd0000000000000 else 0x4350000000000000
      let outputScale := if large then 0x4000000000000000 else 0x3e40000000000000
      match multiplyWordsIEEE re.toNat inputScale, multiplyWordsIEEE im.toNat inputScale with
      | some a, some b =>
        let negativeImag := 2^63 ≤ b ∧ b % 2^63 ≠ 0
        if a % 2^63 = 0x7ff0000000000000 then
          if a < 2^63 then (some 0x7ff0000000000000, some (if negativeImag then 2^63 else 0))
          else (some 0, some (if negativeImag then 0xfff0000000000000 else 0x7ff0000000000000))
        else
          let unscaledRoot := (GoLean.Math.hypotWords hypotFused (BitVec.ofNat 64 a) (BitVec.ofNat 64 b)).bind
            (fun radius => GoLean.Math.sqrtWord (BitVec.ofNat 64
              (GoLean.Math.multiplyAddWords sqrtFused 0x3fe0000000000000 radius
                (GoLean.Math.multiplyWords 0x3fe0000000000000 (a % 2^63)))))
          match unscaledRoot with
          | none => (none, none)
          | some root =>
            let primary := GoLean.Math.multiplyWords root outputScale
            let secondary := GoLean.Math.multiplyWords outputScale (GoLean.Math.divideWords
              (GoLean.Math.multiplyWords 0x3fe0000000000000 (b % 2^63)) root)
            if a < 2^63 ∧ a ≠ 0 then
              (some primary, some (if negativeImag then secondary + 2^63 else secondary))
            else (some secondary, some (if negativeImag then primary + 2^63 else primary))
      | some a, none =>
        if a % 2^63 = 0x7ff0000000000000 then
          if a < 2^63 then (some 0x7ff0000000000000, none) else (none, some 0x7ff0000000000000)
        else (none, none)
      | none, _ => (none, none) := by
  by_cases large :
      re.toNat % 2^63 ≤ 0x7ff0000000000000 ∧ 0x4010000000000000 < re.toNat % 2^63 ∨
      im.toNat % 2^63 ≤ 0x7ff0000000000000 ∧ 0x4010000000000000 < im.toNat % 2^63 <;>
    simp [sqrt, magnitude, infinity, reNonzero, imNonzero, imNotInfinite, sqrtOffAxes, halfWord,
      scalarSqrt, large]
  case' pos =>
    generalize multiplyWordsIEEE re.toNat 0x3fd0000000000000 = a
    generalize multiplyWordsIEEE im.toNat 0x3fd0000000000000 = b
  case' neg =>
    generalize multiplyWordsIEEE re.toNat 0x4350000000000000 = a
    generalize multiplyWordsIEEE im.toNat 0x4350000000000000 = b
  all_goals
    rcases a with _ | a <;> rcases b with _ | b
    all_goals try rfl
    by_cases infinite : a % 2^63 = 0x7ff0000000000000
    · by_cases positive : a < 2^63 <;>
        by_cases negativeImag : 2^63 ≤ b ∧ b % 2^63 ≠ 0 <;> simp [infinite, positive, negativeImag]
    · simp only [infinite, ite_false]
      rcases GoLean.Math.hypotWords hypotFused (BitVec.ofNat 64 a) (BitVec.ofNat 64 b) with _ | radius
      · rfl
      · simp only [Option.bind_some]
        rcases GoLean.Math.sqrtWord (BitVec.ofNat 64
          (GoLean.Math.multiplyAddWords sqrtFused 0x3fe0000000000000 radius
            (GoLean.Math.multiplyWords 0x3fe0000000000000 (a % 0x8000000000000000)))) with _ | root
        · rfl
        · by_cases positive : a < 2^63 ∧ a ≠ 0 <;>
            by_cases negativeImag : 2^63 ≤ b ∧ b % 2^63 ≠ 0 <;> simp [positive, negativeImag]

end GoLean.Math.Cmplx
