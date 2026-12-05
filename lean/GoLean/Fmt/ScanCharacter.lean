import GoLean.Unicode.Utf8.DecodeRuneInString
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Fmt

/-- Go 1.27.0 fmt/scan.go:601–611. A string-backed scanner first checks
for EOF, then consumes a rune and checks its signed width. Outcome tags
denote success, direct EOF and scanError, respectively. -/
def ssScanRune (data : List Nat) (width : Nat) (permitted : Bool) :
    Nat × Nat × List Nat × Bool :=
  if !permitted then (1, 0, data, false)
  else if data.isEmpty then (1, 0, data, true)
  else
    let (rune, consumed) := GoLean.Unicode.Utf8.decodeRuneInString data
    (if rune < 2^(width-1) then 0 else 2, rune, data.drop consumed, false)

theorem ssScanRune_limit (data : List Nat) (width : Nat) :
    ssScanRune data width false = (1, 0, data, false) := rfl

end GoLean.Fmt
