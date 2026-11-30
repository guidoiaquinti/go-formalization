import GoLean.Net.Url.ErrorQuotePrint

namespace GoLean.Math.Big.ByteReader

private def runeDiagnostic (value : Nat) : String :=
  let hex := (Nat.toDigits 16 value).map Char.toUpper
  let unicode := "U+" ++ String.ofList (List.replicate (4-hex.length) '0' ++ hex)
  let printable := GoLean.Net.Url.goQuotePrintRanges.any (fun (low, high) => low <= value && value <= high)
  let literal := if printable then " '" ++ String.singleton (Char.ofNat value) ++ "'" else ""
  "invalid rune " ++ unicode ++ literal

/-- Go 1.27.0 math/big/intconv.go:234–240. The result uses the low
    byte of ReadRune's rune even when the latter reports an error. -/
def readByte (rune size : Nat) (error : Option String) : Nat × Option String :=
  (rune % 256, if size != 1 && error.isNone then some (runeDiagnostic rune) else error)

/-- Go 1.27.0 math/big/intconv.go:242–244. -/
def unreadByte (error : Option String) : Option String := error

theorem readByte_preserves_error (r n : Nat) (message : String) :
    readByte r n (some message) = (r % 256, some message) := by simp [readByte]

theorem readByte_one (r : Nat) : readByte r 1 none = (r % 256, none) := rfl

theorem unreadByte_preserves_error (message : String) :
    unreadByte (some message) = some message := rfl

end GoLean.Math.Big.ByteReader
