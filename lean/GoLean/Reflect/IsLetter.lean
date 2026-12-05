import GoLean.Encoding.Json.IsLetterOrDigit

namespace GoLean.Reflect.IsLetter

open GoLean.Encoding.Json (isTagLetter)

def asciiLetter (r : Int) : Bool :=
  (65 ≤ r && r ≤ 90) || (97 ≤ r && r ≤ 122) || r == 95

/-- Go 1.27.0, src/reflect/type.go:2181–2183. ASCII letters
and underscore are recognized locally; other nonnegative runes use
the existing pinned Unicode Letter range classifier. -/
def isLetter (r : Int) : Bool :=
  if r < 128 then asciiLetter r else isTagLetter r.toNat

theorem isLetter_ascii (r : Int) (ascii : r < 128) :
    isLetter r = asciiLetter r := by
  simp [isLetter, ascii]

theorem isLetter_unicode (r : Int) (nonascii : 128 ≤ r) :
    isLetter r = isTagLetter r.toNat := by
  simp [isLetter, Int.not_lt.mpr nonascii]

theorem isLetter_negative (r : Int) (negative : r < 0) : isLetter r = false := by
  have belowA : ¬ 65 ≤ r := by omega
  have belowa : ¬ 97 ≤ r := by omega
  have notUnderscore : r ≠ 95 := by omega
  rw [isLetter_ascii r (by omega)]
  simp [asciiLetter, belowA, belowa, notUnderscore]

theorem isLetter_boundaries :
    isLetter 64 = false ∧ isLetter 65 = true ∧ isLetter 90 = true ∧
      isLetter 91 = false ∧ isLetter 95 = true ∧ isLetter 96 = false ∧
      isLetter 97 = true ∧ isLetter 122 = true ∧ isLetter 123 = false := by decide

end GoLean.Reflect.IsLetter
