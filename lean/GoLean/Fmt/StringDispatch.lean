import GoLean.Fmt.TextHex
import GoLean.Fmt.TextQuote

namespace GoLean.Fmt

/-- Go 1.27.0 fmt/print.go:481–499. The diagnostic models a concrete
string argument. The caller has already normalized plus and sharp for v. -/
def ppFmtString (opts : TextOptions) (verb : Char) (sharp plus space sharpV : Bool)
    (data : List Nat) : List Nat :=
  match verb with
  | 'v' => if sharpV then fmtQ opts sharp plus data else fmtS opts data
  | 's' => fmtS opts data
  | 'x' => fmtSx opts sharp space false data
  | 'X' => fmtSx opts sharp space true data
  | 'q' => fmtQ opts sharp plus data
  | other =>
    let start := ("%!" ++ String.singleton other ++ "(string=").toUTF8
    start.data.toList.map UInt8.toNat ++
      (if sharpV then fmtQ opts sharp plus data else fmtS opts data) ++ [41]

theorem ppFmtString_sharp_default (opts : TextOptions) (space : Bool) (data : List Nat) :
    ppFmtString opts 'v' false false space true data =
      ppFmtString opts 'q' false false space false data :=
  rfl

end GoLean.Fmt
