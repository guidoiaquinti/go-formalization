import GoLean.Fmt.TextPadding
import GoLean.Fmt.ArgumentDiagnostics
import GoLean.Strconv.FloatFormat

namespace GoLean.Fmt

private def sharpFloat (body : List Nat) (verb : Nat) (precision : Int) : List Nat :=
  let isExp := fun b => b == 112 || b == 80 ||
    ((b == 101 || b == 69) && verb != 120 && verb != 88)
  let head := body.takeWhile (fun b => !isExp b)
  let tail := body.drop head.length
  let digits := if [118, 103, 71, 120].contains verb then
    (if precision == -1 then 6 else precision).toNat else 0
  let significant := ((head.filter (· != 46)).dropWhile (· == 48)).length
  let significant := if head == [48] then 1 else significant
  head ++ (if head.contains 46 then [] else [46]) ++ List.replicate (digits-significant) 48 ++ tail

/-- Go 1.27.0 fmt/format.go:491–600. This models output bytes and does
not expose temporary scratch allocations. -/
def fmtFloat (opts : TextOptions) (bits : BitVec 64) (size : Int) (verb : Nat)
    (defaultPrecision : Int) (plus space sharp : Bool) : List Nat :=
  let precision := opts.precision.getD defaultPrecision
  let raw := (GoLean.Strconv.FloatFormat.formatFloat bits verb precision size).toOption.getD []
  let hasSign := raw.head? == some 43 || raw.head? == some 45
  let sign := if hasSign then raw.head?.getD 43 else 43
  let sign := if sign == 43 && space && !plus then 32 else sign
  let body := if hasSign then raw.drop 1 else raw
  if body.head? == some 73 || body.head? == some 78 then
    let visible := if body.head? == some 78 && !space && !plus then body else sign :: body
    pad { opts with zero := false } visible
  else
    let body := if sharp && verb != 98 then sharpFloat body verb precision else body
    if plus || sign != 43 then
      let extra := opts.width.getD 0 - (body.length+1 : Nat)
      if opts.zero && !opts.left && extra > 0 then
        sign :: List.replicate extra.toNat 48 ++ body
      else pad opts (sign :: body)
    else pad opts body

theorem fmtFloat_inf_ignores_zero (opts : TextOptions) (plus space sharp : Bool) :
    fmtFloat opts 0x7ff0000000000000 64 103 (-1) plus space sharp =
      fmtFloat { opts with zero := false } 0x7ff0000000000000 64 103 (-1) plus space sharp := by
  simp [fmtFloat]
  rfl

/-- The normalized verb and default precision used by the printer. -/
def floatVerb (verb : Nat) : Option (Nat × Int) :=
  if verb == 118 then some (103, -1)
  else if verb == 70 then some (102, 6)
  else if [98, 103, 71, 120, 88].contains verb then some (verb, -1)
  else if [102, 101, 69].contains verb then some (verb, 6)
  else none

/-- Go 1.27.0 fmt/print.go:445–458. -/
def ppFmtFloat (opts : TextOptions) (bits : BitVec 64) (size : Int) (verb : Nat)
    (plus space sharp : Bool) : List Nat :=
  match floatVerb verb with
  | some (normalized, precision) => fmtFloat opts bits size normalized precision plus space sharp
  | none =>
    let name := if size == 32 then "float32" else "float64"
    (ppBadVerb [] verb (some (name, fmtFloat opts bits size 103 (-1) plus space sharp)) none).1

private def complexBody (opts : TextOptions) (real imag : BitVec 64) (size : Int)
    (verb : Nat) (plus space sharp : Bool) : List Nat :=
  [40] ++ ppFmtFloat opts real size verb plus space sharp ++
    ppFmtFloat opts imag size verb true space sharp ++ [105, 41]

/-- Go 1.27.0 fmt/print.go:463–479. The input size here is the component size.
The second returned field is the restored plus flag. -/
def ppFmtComplex (opts : TextOptions) (real imag : BitVec 64) (size : Int)
    (verb : Nat) (plus space sharp : Bool) : List Nat × Bool :=
  if (floatVerb verb).isSome then (complexBody opts real imag size verb plus space sharp, plus)
  else
    let name := if size == 32 then "complex64" else "complex128"
    let text := complexBody opts real imag size 118 plus space sharp
    ((ppBadVerb [] verb (some (name, text)) none).1, plus)

theorem ppFmtFloat_upper_F (opts : TextOptions) (bits : BitVec 64) (size : Int)
    (plus space sharp : Bool) :
    ppFmtFloat opts bits size 70 plus space sharp = ppFmtFloat opts bits size 102 plus space sharp :=
  rfl

theorem ppFmtComplex_restores_plus (opts : TextOptions) (real imag : BitVec 64) (size : Int)
    (verb : Nat) (plus space sharp : Bool) :
    (ppFmtComplex opts real imag size verb plus space sharp).2 = plus := by
  unfold ppFmtComplex
  split <;> rfl

end GoLean.Fmt
