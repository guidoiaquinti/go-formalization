import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRune

namespace GoLean.Encoding.Csv

/-- Go 1.27.0, src/encoding/csv/reader.go:98–100. -/
def validDelim (rune : Int) : Bool :=
  rune > 0 && rune ≤ 0x10ffff && !(0xd800 ≤ rune && rune ≤ 0xdfff) &&
    !([34, 13, 10, 0xfffd] : List Int).contains rune

/-- Go 1.27.0, src/encoding/csv/reader.go:284–289. -/
def lengthNL (bytes : List Nat) : Nat := if bytes.getLast? == some 10 then 1 else 0

/-- Go 1.27.0, src/encoding/csv/reader.go:292–295. -/
def nextRune (bytes : List Nat) : Nat := (GoLean.Unicode.Utf8.decodeRune bytes).1

private def containsRune (rune : Nat) (bytes : List Nat) : Nat → Bool
  | 0 => false
  | fuel + 1 =>
    if bytes.isEmpty then false
    else
      let (value, width) := GoLean.Unicode.Utf8.decodeRune bytes
      value == rune || containsRune rune (bytes.drop width) fuel

/-- Go 1.27.0, src/encoding/csv/writer.go:160–184.
The signed delimiter includes direct calls with invalid writer settings. -/
def fieldNeedsQuotes (comma : Int) (bytes : List Nat) : Bool :=
  if bytes.isEmpty then false
  else if bytes == [92, 46] then true
  else
    let delimiter := if comma < 128 then bytes.contains (comma % 256).toNat
      else containsRune comma.toNat bytes bytes.length
    delimiter || bytes.any (fun byte => [10, 13, 34].contains byte) ||
      GoLean.Unicode.Classification.isSpace (Int.ofNat (nextRune bytes))

theorem validDelim_replacement : validDelim 0xfffd = false := rfl
theorem lengthNL_empty : lengthNL [] = 0 := rfl
theorem nextRune_empty : nextRune [] = 0xfffd := rfl
theorem fieldNeedsQuotes_terminator (comma : Int) : fieldNeedsQuotes comma [92, 46] = true := rfl

end GoLean.Encoding.Csv
