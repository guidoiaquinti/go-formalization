import GoLean.Strconv.QuoteString
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Text.Scanner

/-- Go 1.27.0 text/scanner/scanner.go:75–107. The fallback composes the
rune-to-string conversion and Go's quoted string formatting. -/
def tokenString (token : Int) : List Nat :=
  match token with
  | -1 => [69,79,70]
  | -2 => [73,100,101,110,116]
  | -3 => [73,110,116]
  | -4 => [70,108,111,97,116]
  | -5 => [67,104,97,114]
  | -6 => [83,116,114,105,110,103]
  | -7 => [82,97,119,83,116,114,105,110,103]
  | -8 => [67,111,109,109,101,110,116]
  | r => GoLean.Strconv.QuoteString.quote (GoLean.Unicode.Utf8.appendRune [] r)

theorem tokenString_eof : tokenString (-1) = [69,79,70] := rfl

theorem tokenString_invalidNegative (r : Nat) :
    tokenString (-((r : Int)) - 9) = [34,239,191,189,34] := by
  have nonneg : 0 ≤ (r : Int) := Int.natCast_nonneg r
  have h : -((r : Int)) - 9 < -8 := by omega
  unfold tokenString
  split <;> try omega
  have invalid : GoLean.Unicode.Utf8.validRune (-((r : Int)) - 9) = false := by
    simp [GoLean.Unicode.Utf8.validRune]
    omega
  simp only [GoLean.Unicode.Utf8.appendRune, invalid, Bool.false_eq_true, ite_false, List.nil_append]
  decide +kernel

end GoLean.Text.Scanner
