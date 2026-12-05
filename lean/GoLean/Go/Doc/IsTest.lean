import GoLean.Strings.CutPrefix
import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc

private def acceptsSuffix : List (BitVec 8) → Bool
  | [] => true
  | first :: rest =>
    let rune := (GoLean.Unicode.Utf8.decodeRuneInString ((first :: rest).map BitVec.toNat)).1
    !GoLean.Unicode.Classification.isLower (Int.ofNat rune)

/-- Go 1.27.0, src/go/doc/example.go:142. Prefix matching uses
raw bytes before decoding the first rune of the remaining suffix. -/
def isTest (name pre : List (BitVec 8)) : Bool :=
  let (suffix, found) := GoLean.Strings.cutPrefix name pre
  found && acceptsSuffix suffix

theorem isTest_spec (name pre : List (BitVec 8)) :
    isTest name pre = true ↔
      ∃ suffix, name = pre ++ suffix ∧
        (suffix = [] ∨ GoLean.Unicode.Classification.isLower
          (Int.ofNat (GoLean.Unicode.Utf8.decodeRuneInString (suffix.map BitVec.toNat)).1) = false) := by
  have accepts (suffix : List (BitVec 8)) : acceptsSuffix suffix = true ↔
      suffix = [] ∨ GoLean.Unicode.Classification.isLower
        (Int.ofNat (GoLean.Unicode.Utf8.decodeRuneInString (suffix.map BitVec.toNat)).1) = false := by
    cases suffix <;> simp [acceptsSuffix]
  constructor
  · intro test
    rcases result : GoLean.Strings.cutPrefix name pre with ⟨suffix, found⟩
    cases found <;> simp [isTest, result] at test
    exact ⟨suffix, ((GoLean.Strings.cutPrefix_spec name pre).1 suffix).mp result, (accepts suffix).mp test⟩
  · rintro ⟨suffix, pieces, accepted⟩
    rw [isTest, ((GoLean.Strings.cutPrefix_spec name pre).1 suffix).mpr pieces]
    simp [(accepts suffix).mpr accepted]

end GoLean.Go.Doc
