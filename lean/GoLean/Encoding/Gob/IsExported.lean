import GoLean.Go.Types.ObjectUpperData
import GoLean.Unicode.Utf8.DecodeRuneInString
import Init.Data.Array.Lemmas

namespace GoLean.Encoding.Gob

open GoLean.Go.Types.ObjectID (upperRanges)

/-- Go 1.27.0 encoding/gob/type.go:572–575. Model the delegated
    unicode.IsUpper predicate as membership in the pinned Lu ranges. -/
def gobIsExported (name : List Nat) : Bool :=
  let rune := (GoLean.Unicode.Utf8.decodeRuneInString name).1
  upperRanges.toList.any fun range => decide (range.1 ≤ rune ∧ rune ≤ range.2)

theorem gobIsExported_uppercase (name : List Nat) :
    gobIsExported name = true ↔
      ∃ range ∈ upperRanges.toList,
        let rune := (GoLean.Unicode.Utf8.decodeRuneInString name).1
        range.1 ≤ rune ∧ rune ≤ range.2 := by
  simp only [gobIsExported, List.any_eq_true, decide_eq_true_eq]

theorem gobIsExported_firstRune (a b : List Nat)
    (same : (GoLean.Unicode.Utf8.decodeRuneInString a).1 =
      (GoLean.Unicode.Utf8.decodeRuneInString b).1) :
    gobIsExported a = gobIsExported b := by
  simp only [gobIsExported]
  rw [same]

set_option maxHeartbeats 6000000 in
set_option maxRecDepth 8192 in
theorem gobIsExported_ascii (lead : Nat) (suffix : List Nat) (ascii : lead < 128) :
    gobIsExported (lead :: suffix) = decide (65 ≤ lead ∧ lead ≤ 90) := by
  have checked : ((List.range 128).all fun byte =>
      gobIsExported [byte] == decide (65 ≤ byte ∧ byte ≤ 90)) = true := by decide
  have one := beq_iff_eq.mp (List.all_eq_true.mp checked lead (List.mem_range.mpr ascii))
  rw [← one]
  apply gobIsExported_firstRune
  rw [GoLean.Unicode.Utf8.decodeRuneInString_ascii lead suffix ascii,
    GoLean.Unicode.Utf8.decodeRuneInString_ascii lead [] ascii]

end GoLean.Encoding.Gob
