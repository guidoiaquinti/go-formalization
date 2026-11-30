import GoLean.Go.Types.NameRuneRanges
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Types.ValidName

open NameRuneRanges (letters digits)

private def inRanges (ranges : Array (Nat × Nat × Nat)) (rune : Nat) :
    Nat → Nat → Nat → Bool
  | 0, _, _ => false
  | fuel + 1, left, right =>
    if left ≥ right then false
    else
      let median := (left + right) / 2
      let (lo, hi, stride) := ranges[median]?.getD (0,0,1)
      if rune < lo then inRanges ranges rune fuel left median
      else if rune > hi then inRanges ranges rune fuel (median + 1) right
      else (rune - lo) % stride == 0

private def contained (ranges : Array (Nat × Nat × Nat)) (rune : Nat) : Bool :=
  inRanges ranges rune (ranges.size + 1) 0 ranges.size

private def validRune (rune : Nat) (first : Bool) : Bool :=
  if rune < 128 then
    rune == 95 || decide (65 ≤ rune ∧ rune ≤ 90) || decide (97 ≤ rune ∧ rune ≤ 122) ||
      (!first && decide (48 ≤ rune ∧ rune ≤ 57))
  else contained letters rune || (!first && contained digits rune)

private def validRunes : Nat → Bool → List Nat → Bool
  | _, _, [] => true
  | 0, _, _ => false
  | fuel + 1, first, bytes =>
    let (rune, width) := Unicode.Utf8.decodeRuneInString bytes
    validRune rune first && validRunes fuel false (bytes.drop width)

/-- Go 1.27.0 src/go/types/predicates.go:572–579. The loop accepts the
    empty name and uses Go's bytewise replacement rule for malformed UTF-8. -/
def isValidName (bytes : List Nat) : Bool := validRunes bytes.length true bytes

theorem isValidName_empty : isValidName [] = true := rfl
theorem isValidName_digit_first :
    isValidName [57] = false ∧ isValidName [95,57] = true := by decide

end GoLean.Go.Types.ValidName
