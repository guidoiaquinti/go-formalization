import GoLean.Fmt.Character
import GoLean.Fmt.IntegerFormat
import GoLean.Fmt.UnicodeFormat

namespace GoLean.Fmt

/-- Go 1.27.0 fmt/print.go:414–440. Integers carry their concrete int64 or
uint64 type for the unsupported-verb diagnostic. Flags are passed in after
the caller's plusV and sharpV normalization for the default verb. -/
def ppFmtInteger (opts : TextOptions) (verb : Char)
    (signed plus space sharp sharpV : Bool) (value : UInt64) : List Nat :=
  let integer := fun radix => (fmtInteger opts radix signed plus space sharp value).1
  let defaultText := if sharpV && !signed then
    (ppFmt0x64 opts plus space sharp true value).1
    else integer 3
  match verb with
  | 'v' => defaultText
  | 'b' => integer 0
  | 'o' => integer 1
  | 'O' => integer 2
  | 'd' => integer 3
  | 'x' => integer 4
  | 'X' => integer 5
  | 'c' => fmtC opts value
  | 'q' => fmtQc opts plus value
  | 'U' => (fmtUnicode opts sharp value).1
  | other =>
    let typ := if signed then "int64" else "uint64"
    let prefixBytes := ("%!" ++ String.singleton other ++ "(" ++ typ ++ "=").toUTF8
    prefixBytes.data.toList.map UInt8.toNat ++ defaultText ++ [41]

theorem ppFmtInteger_sharp_unsigned (opts : TextOptions) (plus space sharp : Bool)
    (value : UInt64) :
    ppFmtInteger opts 'v' false plus space sharp true value =
      (ppFmt0x64 opts plus space sharp true value).1 :=
  rfl

end GoLean.Fmt
