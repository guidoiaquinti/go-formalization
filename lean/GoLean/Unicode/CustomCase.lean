import GoLean.Unicode.CaseConversion

namespace GoLean.Unicode.CaseConversion

def lookupCaseRange (r : Int) (ranges : List CaseRange) : Option CaseRange :=
  ranges.find? fun span => span.lo ≤ r && r ≤ span.hi

def convertCase (selector r : Int) (span : Option CaseRange) : Option Int := do
  let value ← span
  let delta ← if selector = 0 then some value.upper
    else if selector = 1 then some value.lower
    else if selector = 2 then some value.title else none
  return if delta > 0x10ffff then
    value.lo + 2 * ((r - value.lo) / 2) + selector % 2
  else r + delta

def toWithRanges (selector r : Int) (ranges : List CaseRange) : Int × Bool :=
  if selector < 0 || 2 < selector then (0xfffd, false)
  else
    match convertCase selector r (lookupCaseRange r ranges) with
    | none => (r, false)
    | some mapped => (mapped, true)

def specialToUpper (ranges : List CaseRange) (r : Int) : Int :=
  let (mapped, found) := toWithRanges 0 r ranges
  if found then mapped else toUpper r

def specialToLower (ranges : List CaseRange) (r : Int) : Int :=
  let (mapped, found) := toWithRanges 1 r ranges
  if found then mapped else toLower r

def specialToTitle (ranges : List CaseRange) (r : Int) : Int :=
  let (mapped, found) := toWithRanges 2 r ranges
  if found then mapped else toTitle r

theorem lookupCaseRange_spec (r : Int) (ranges : List CaseRange) (span : CaseRange) :
    lookupCaseRange r ranges = some span ↔
      ∃ (before after : List CaseRange), ranges = before ++ span :: after ∧
        (∀ earlier ∈ before, ¬ (earlier.lo ≤ r ∧ r ≤ earlier.hi)) ∧
        span.lo ≤ r ∧ r ≤ span.hi := by
  simp [lookupCaseRange, List.find?_eq_some_iff_append]
  constructor
  · rintro ⟨hit, before, split, misses⟩
    exact ⟨before, split, fun earlier member lower => by
      rcases misses earlier member with h | h <;> omega, hit⟩
  · rintro ⟨before, split, misses, hit⟩
    refine ⟨hit, before, split, ?_⟩
    intro earlier member
    by_cases lower : earlier.lo ≤ r
    · exact Or.inr (misses earlier member lower)
    · exact Or.inl (by omega)

theorem convertCase_examples :
    convertCase 0 101 (some ⟨100, 103, 0x110000, 0x110000, 0x110000⟩) = some 100 ∧
    convertCase 1 101 (some ⟨100, 103, 0x110000, 0x110000, 0x110000⟩) = some 101 ∧
    convertCase 2 101 (some ⟨100, 103, 0, 0, -9⟩) = some 92 ∧
    convertCase 3 101 (some ⟨100, 103, 0, 0, 0⟩) = none ∧
    convertCase 0 101 none = none := by decide +kernel

theorem toWithRanges_invalid (selector r : Int) (ranges : List CaseRange)
    (invalid : selector < 0 ∨ 2 < selector) :
    toWithRanges selector r ranges = (0xfffd, false) := by
  rcases invalid with h | h <;> simp [toWithRanges, h]

theorem toWithRanges_valid (selector r : Int) (ranges : List CaseRange)
    (lo : 0 ≤ selector) (hi : selector ≤ 2) :
    toWithRanges selector r ranges =
      ((convertCase selector r (lookupCaseRange r ranges)).getD r,
        (convertCase selector r (lookupCaseRange r ranges)).isSome) := by
  simp only [toWithRanges, Int.not_lt.mpr lo, Int.not_lt.mpr hi, decide_false,
    Bool.false_or, Bool.false_eq_true, ite_false]
  cases convertCase selector r (lookupCaseRange r ranges) <;> rfl

theorem specialToUpper_empty (r : Int) : specialToUpper [] r = toUpper r := rfl
theorem specialToLower_empty (r : Int) : specialToLower [] r = toLower r := rfl
theorem specialToTitle_empty (r : Int) : specialToTitle [] r = toTitle r := rfl

theorem specialToUpper_identity : specialToUpper [⟨97, 97, 0, 0, 0⟩] 97 = 97 := rfl
theorem specialToLower_identity : specialToLower [⟨65, 65, 0, 0, 0⟩] 65 = 65 := rfl
theorem specialToTitle_identity : specialToTitle [⟨97, 97, 0, 0, 0⟩] 97 = 97 := rfl

theorem convertCase_nil (selector r : Int) :
    convertCase selector r none = none := rfl

theorem convertCase_invalid (selector r : Int) (span : CaseRange)
    (invalid : selector < 0 ∨ 2 < selector) :
    convertCase selector r (some span) = none := by
  have n0 : selector ≠ 0 := by omega
  have n1 : selector ≠ 1 := by omega
  have n2 : selector ≠ 2 := by omega
  simp [convertCase, n0, n1, n2]

theorem convertCase_selected (r : Int) (span : CaseRange) :
    convertCase 0 r (some span) =
      some (if span.upper > 0x10ffff then span.lo + 2 * ((r - span.lo) / 2)
        else r + span.upper) ∧
    convertCase 1 r (some span) =
      some (if span.lower > 0x10ffff then span.lo + 2 * ((r - span.lo) / 2) + 1
        else r + span.lower) ∧
    convertCase 2 r (some span) =
      some (if span.title > 0x10ffff then span.lo + 2 * ((r - span.lo) / 2)
        else r + span.title) := by
  simp [convertCase]

theorem specialToUpper_outcome (ranges : List CaseRange) (r : Int) :
    specialToUpper ranges r =
      (convertCase 0 r (lookupCaseRange r ranges)).getD (toUpper r) := by
  rw [specialToUpper, toWithRanges_valid 0 r ranges (by decide) (by decide)]
  cases convertCase 0 r (lookupCaseRange r ranges) <;> rfl

theorem specialToLower_outcome (ranges : List CaseRange) (r : Int) :
    specialToLower ranges r =
      (convertCase 1 r (lookupCaseRange r ranges)).getD (toLower r) := by
  rw [specialToLower, toWithRanges_valid 1 r ranges (by decide) (by decide)]
  cases convertCase 1 r (lookupCaseRange r ranges) <;> rfl

theorem specialToTitle_outcome (ranges : List CaseRange) (r : Int) :
    specialToTitle ranges r =
      (convertCase 2 r (lookupCaseRange r ranges)).getD (toTitle r) := by
  rw [specialToTitle, toWithRanges_valid 2 r ranges (by decide) (by decide)]
  cases convertCase 2 r (lookupCaseRange r ranges) <;> rfl

end GoLean.Unicode.CaseConversion
