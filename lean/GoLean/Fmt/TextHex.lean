import GoLean.Fmt.TextPadding

namespace GoLean.Fmt

private def hexByte (upper : Bool) (byte : Nat) : List Nat :=
  let digit := fun n : Nat => if n < 10 then 48+n else (if upper then 65 else 97)+n-10
  [digit (byte/16), digit (byte%16)]

/-- Go 1.27.0 fmt/format.go:369–432. The two digit tables are the ones
used by fmt. A present empty byte slice still takes precedence over the string. -/
def fmtSbx (opts : TextOptions) (sharp spaced upper : Bool)
    (s : List Nat) (b : Option (List Nat)) : List Nat :=
  let data := b.getD s
  let data := opts.precision.elim data fun n => data.take n.toNat
  let marker := if sharp && !data.isEmpty then [48, if upper then 88 else 120] else []
  let body := if spaced then ((data.map fun byte => marker ++ hexByte upper byte).intersperse [32]).flatten
    else marker ++ data.flatMap (hexByte upper)
  let pad := (writePadding opts [] 0 (opts.width.getD 0 - (body.length : Int))).1
  if opts.left then body ++ pad else pad ++ body

/-- Go 1.27.0 fmt/format.go:435–437. -/
def fmtSx (opts : TextOptions) (sharp spaced upper : Bool) (s : List Nat) : List Nat :=
  fmtSbx opts sharp spaced upper s none

/-- Go 1.27.0 fmt/format.go:440–442. -/
def fmtBx (opts : TextOptions) (sharp spaced upper : Bool) (b : Option (List Nat)) : List Nat :=
  fmtSbx opts sharp spaced upper [] b

theorem fmtSbx_slice_precedence (opts : TextOptions) (sharp spaced upper : Bool)
    (s : List Nat) (b : List Nat) :
    fmtSbx opts sharp spaced upper s (some b) = fmtSbx opts sharp spaced upper [] (some b) :=
  rfl

theorem fmtSx_zero_precision (opts : TextOptions) (sharp spaced upper : Bool) (s : List Nat) :
    fmtSx { opts with precision := some 0 } sharp spaced upper s =
      (writePadding opts [] 0 (opts.width.getD 0)).1 := by
  cases opts with
  | mk width precision left zero =>
    cases left <;> cases spaced <;> simp [fmtSx, fmtSbx, writePadding] <;> rfl

theorem fmtBx_nil_empty (opts : TextOptions) (sharp spaced upper : Bool) :
    fmtBx opts sharp spaced upper none = fmtBx opts sharp spaced upper (some []) :=
  rfl

end GoLean.Fmt
