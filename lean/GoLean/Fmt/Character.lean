import GoLean.Fmt.TextPadding
import GoLean.Strconv.QuoteRune
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Fmt

private def characterRune (value : UInt64) : Int :=
  if value.toNat > 0x10ffff then 0xfffd else value.toNat

/-- Go 1.27.0 fmt/format.go:463–473. The range guard precedes use
of the narrowed rune. AppendRune handles surrogate code points. -/
def fmtC (opts : TextOptions) (value : UInt64) : List Nat :=
  pad opts (GoLean.Unicode.Utf8.appendRune [] (characterRune value))

theorem fmtC_overflow (opts : TextOptions) (value : UInt64)
    (outOfRange : value.toNat > 0x10ffff) : fmtC opts value = fmtC opts 0xfffd := by
  simp only [fmtC, characterRune, outOfRange, ite_true]
  rfl

/-- Go 1.27.0 fmt/format.go:476–487. The plus flag selects ASCII-only quoting. -/
def fmtQc (opts : TextOptions) (plus : Bool) (value : UInt64) : List Nat :=
  let r := characterRune value
  pad opts (if plus then GoLean.Strconv.QuoteRune.appendQuoteRuneToASCII [] r
    else GoLean.Strconv.QuoteRune.appendQuoteRune [] r)

theorem fmtQc_overflow (opts : TextOptions) (plus : Bool) (value : UInt64)
    (outOfRange : value.toNat > 0x10ffff) : fmtQc opts plus value = fmtQc opts plus 0xfffd := by
  simp only [fmtQc, characterRune, outOfRange, ite_true]
  rfl

end GoLean.Fmt
