namespace GoLean.Math.Big.IntDivide

inductive Mode where
  | nearestEven | truncation | floor | ceil | unsupported

/-- Go 1.27.0 Divide, with the active lengths and reuse of native word slices.
    The short and smaller-dividend paths can share the low word between outputs. -/
def divideNative (x y : Int) (mode : Mode) (wordBits quotientCap remainderCap : Nat)
    (shared divisorIsRemainder : Bool) : Except String (Int × Int) := do
  if y == 0 then throw "division by zero"
  let base := 2 ^ wordBits
  let words := fun n : Nat => if n == 0 then 0 else (n.log2 / wordBits) + 1
  let q := x.natAbs / y.natAbs
  let r := x.natAbs % y.natAbs
  let xLen := words x.natAbs
  let yLen := words y.natAbs
  let short := yLen == 1
  let smallDividend := x.natAbs < y.natAbs
  let remWritesQ := short && shared && xLen <= quotientCap
  let qLen := words q
  let qView := if r != 0 && qLen != 0 && remWritesQ then q / base * base + r else q
  let yOverwritten := divisorIsRemainder &&
    (short && r != 0 || !short && (smallDividend || xLen + 1 <= remainderCap))
  let keepHigh := !short && smallDividend && xLen < yLen
  let lowBase := base ^ xLen
  let yView := if !yOverwritten then y.natAbs
    else if keepHigh then y.natAbs / lowBase * lowBase + r
    else r
  let cmpDouble := (compare (words (2*r)) yLen).then (compare (2*r) yView)
  let neg := (x < 0) != (y < 0)
  let signed := fun (n : Nat) (negative : Bool) =>
    if negative then -Int.ofNat n else Int.ofNat n
  if r == 0 then return (signed q neg, 0)
  let (adjust, remNeg) ← match mode with
    | .truncation => pure (false, decide (x < 0))
    | .floor => pure (neg, decide (y < 0))
    | .ceil => pure (!neg, !decide (y < 0))
    | .nearestEven =>
      let step := cmpDouble == .gt || (cmpDouble == .eq && qView % 2 == 1)
      pure (step, decide (x < 0) != step)
    | .unsupported => throw "unsupported rounding mode"
  if !adjust then return (signed qView neg, signed r remNeg)
  let qRounded := qView + 1
  let sharedStorage := remWritesQ ||
    (!short && smallDividend && shared && xLen <= quotientCap)
  let qReusesR := sharedStorage && qLen + 1 <= quotientCap
  let rView := if qReusesR then r / base * base + qRounded % base else r
  let currentY := if yOverwritten && qReusesR then rView else yView
  if currentY < rView then throw "underflow"
  let rRounded := currentY - rView
  let qFinal := if qReusesR && words qRounded != 0 then qRounded / base * base + rRounded % base
    else qRounded
  return (signed qFinal neg, signed rRounded remNeg)

theorem divide_zero (x : Int) (mode : Mode) (width qCap rCap : Nat)
    (shared aliasesDivisor : Bool) :
    divideNative x 0 mode width qCap rCap shared aliasesDivisor =
      .error "division by zero" := rfl

theorem divide_multiword_shared_floor :
    divideNative (-5) 18446744073709551617 .floor 64 1 6 true false =
      .ok (0, 18446744073709551616) := rfl

theorem divide_word_shared_tie :
    divideNative (-5) 2 .nearestEven 64 1 1 true false = .ok (-2,1) := rfl

theorem divide_word_divisor_overwrite :
    divideNative 1 2 .nearestEven 64 0 1 false true = .ok (1,0) := rfl

end GoLean.Math.Big.IntDivide
