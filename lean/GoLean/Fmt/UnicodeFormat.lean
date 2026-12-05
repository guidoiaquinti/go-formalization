import GoLean.Fmt.TextPadding
import GoLean.Strconv.PrintClassification
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Fmt

private def hexDigit (n : Nat) : Nat := if n < 10 then 48+n else 55+n

private def buildHex (value : Nat) (digits : List Nat) : Nat → List Nat
  | 0 => digits
  | fuel+1 =>
    let digits := hexDigit (value % 16) :: digits
    if value < 16 then digits else buildHex (value / 16) digits fuel

/-- Go 1.27.0 fmt/format.go:138–195. The result includes the restored zero flag.
The scratch buffer's capacity is abstracted by building the bytes in a list. -/
def fmtUnicode (opts : TextOptions) (sharp : Bool) (value : UInt64) : List Nat × Bool :=
  let n := value.toNat
  let digits := buildHex n [] 16
  let precision := max 4 (opts.precision.getD 0).toNat
  let suffix := if sharp && n ≤ 0x10ffff && GoLean.Strconv.PrintClassification.isPrint n then
    [32, 39] ++ GoLean.Unicode.Utf8.appendRune [] n ++ [39]
    else []
  let text := [85, 43] ++ List.replicate (precision - digits.length) 48 ++ digits ++ suffix
  (pad { opts with zero := false } text, opts.zero)

theorem fmtUnicode_ignores_zero (opts : TextOptions) (sharp : Bool) (value : UInt64) :
    (fmtUnicode opts sharp value).1 = (fmtUnicode { opts with zero := false } sharp value).1 :=
  rfl

theorem fmtUnicode_restores_zero (opts : TextOptions) (sharp : Bool) (value : UInt64) :
    (fmtUnicode opts sharp value).2 = opts.zero :=
  rfl

end GoLean.Fmt
