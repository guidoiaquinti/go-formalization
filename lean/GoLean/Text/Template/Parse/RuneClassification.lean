import GoLean.Unicode.Classification

namespace GoLean.Text.Template.Parse

/-- Go 1.27.0, text/template/parse/lex.go:672–674. -/
def isSpace (r : Int) : Bool :=
  r == 32 || r == 9 || r == 13 || r == 10

theorem isSpace_spec (r : Int) :
    isSpace r = true ↔ r = 9 ∨ r = 10 ∨ r = 13 ∨ r = 32 := by
  simp [isSpace, or_left_comm, or_comm]

/-- Go 1.27.0, text/template/parse/lex.go:677–679. The delegated predicates
use the pinned Unicode Letter and Decimal Digit tables. -/
def isAlphaNumeric (r : Int) : Bool :=
  r == 95 || GoLean.Unicode.Classification.isLetter r ||
    GoLean.Unicode.Classification.isDigit r

theorem isAlphaNumeric_spec (r : Int) :
    isAlphaNumeric r = true ↔ r = 95 ∨ GoLean.Unicode.Classification.isLetter r = true ∨
      GoLean.Unicode.Classification.isDigit r = true := by
  simp [isAlphaNumeric, or_assoc]

theorem isAlphaNumeric_outside (r : Int) (outside : r < 0 ∨ 0x10ffff < r) :
    isAlphaNumeric r = false := by
  have notUnderscore : r ≠ 95 := by rcases outside with h | h <;> omega
  simp [isAlphaNumeric, notUnderscore, GoLean.Unicode.Classification.isLetter_outside r outside,
    GoLean.Unicode.Classification.isDigit_outside r outside]

end GoLean.Text.Template.Parse
