import GoLean.Unicode.CaseRanges
import Init.Data.Array.Find
import Init.Data.List.Nat.Range

namespace GoLean.Unicode.CaseConversion

inductive LetterCase where
  | upper | lower | title

private def findRange (r : Int) (lo hi : Nat) : Nat → Option CaseRange
  | 0 => none
  | fuel + 1 =>
    if lo < hi then
      let mid := (lo + hi) / 2
      match caseRanges[mid]? with
      | none => none
      | some span =>
        if r < span.lo then findRange r lo mid fuel
        else if span.hi < r then findRange r (mid + 1) hi fuel
        else some span
    else none

private def covers (r : Int) (span : CaseRange) : Bool :=
  decide (span.lo ≤ r ∧ r ≤ span.hi)

private def validRange (i : Nat) : Bool :=
  match caseRanges[i]? with
  | none => false
  | some span => decide (span.lo ≤ span.hi ∧ span.hi ≤ 0x10ffff)

private def orderedNeighbor (i : Nat) : Bool :=
  match caseRanges[i]?, caseRanges[i + 1]? with
  | some first, some second => decide (first.hi < second.lo)
  | _, _ => false

set_option maxRecDepth 8192 in
private theorem validRange_certificate : (List.range caseRanges.size).all validRange = true := by
  decide +kernel

set_option maxRecDepth 8192 in
private theorem orderedNeighbor_certificate :
    (List.range (caseRanges.size - 1)).all orderedNeighbor = true := by
  decide +kernel

section

set_option maxRecDepth 8192

attribute [local irreducible] caseRanges

private theorem spanBounds (i : Nat) (bound : i < caseRanges.size) :
    caseRanges[i].lo ≤ caseRanges[i].hi ∧ caseRanges[i].hi ≤ 0x10ffff := by
  have valid := List.all_eq_true.mp validRange_certificate i (List.mem_range.mpr bound)
  unfold validRange at valid
  rw [Array.getElem?_eq_getElem bound] at valid
  exact of_decide_eq_true valid

private theorem neighbor_lt (i : Nat) (bound : i + 1 < caseRanges.size) :
    (caseRanges[i]'(by omega)).hi < caseRanges[i + 1].lo := by
  have first : i < caseRanges.size := by omega
  have adjacent := List.all_eq_true.mp orderedNeighbor_certificate i (List.mem_range.mpr (by omega))
  unfold orderedNeighbor at adjacent
  rw [Array.getElem?_eq_getElem first, Array.getElem?_eq_getElem bound] at adjacent
  exact of_decide_eq_true adjacent

private theorem spanOrder (i j : Nat) (lt : i < j) (bound : j < caseRanges.size) :
    (caseRanges[i]'(by omega)).hi < caseRanges[j].lo := by
  induction j with
  | zero => omega
  | succ j ih =>
    by_cases next : i = j
    · subst i
      exact neighbor_lt j bound
    · have h := ih (by omega) (by omega)
      have valid := (spanBounds j (by omega)).1
      have adjacent := neighbor_lt j bound
      omega

private def intervalHit (r : Int) (lo hi : Nat) (span : CaseRange) : Prop :=
  ∃ (i : Nat) (bound : i < caseRanges.size),
    lo ≤ i ∧ i < hi ∧ caseRanges[i] = span ∧ covers r span = true

private theorem findRange_hit (r : Int) (fuel lo hi : Nat) (span : CaseRange)
    (within : hi ≤ caseRanges.size) (enough : hi - lo ≤ fuel) :
    findRange r lo hi fuel = some span ↔ intervalHit r lo hi span := by
  induction fuel generalizing lo hi with
  | zero =>
    change (none : Option CaseRange) = some span ↔ _
    constructor
    · intro impossible
      cases impossible
    · rintro ⟨i, bound, atLeast, below, found, hit⟩
      omega
  | succ fuel ih =>
    by_cases nonempty : lo < hi
    · let mid := (lo + hi) / 2
      have middle : lo ≤ mid ∧ mid < hi := by dsimp [mid]; omega
      have midBound : mid < caseRanges.size := by omega
      let current := caseRanges[mid]
      change
        (if lo < hi then
          match caseRanges[mid]? with
          | none => none
          | some current =>
            if r < current.lo then findRange r lo mid fuel
            else if current.hi < r then findRange r (mid + 1) hi fuel
            else some current
        else none) = some span ↔ _
      rw [ite_eq_left nonempty, Array.getElem?_eq_getElem midBound]
      change (if r < current.lo then findRange r lo mid fuel
        else if current.hi < r then findRange r (mid + 1) hi fuel
        else some current) = some span ↔ _
      by_cases left : r < current.lo
      · rw [ite_eq_left left, ih lo mid (by omega) (by omega)]
        constructor
        · rintro ⟨i, bound, low, high, found, hit⟩
          exact ⟨i, bound, low, by omega, found, hit⟩
        · rintro ⟨i, bound, low, high, found, hit⟩
          rw [← found, covers, decide_eq_true_eq] at hit
          have stays : i < mid := by
            by_cases same : i = mid
            · subst i
              change current.lo ≤ r ∧ r ≤ current.hi at hit
              omega
            · by_cases before : i < mid
              · exact before
              · have order := spanOrder mid i (by omega) bound
                have valid := (spanBounds mid midBound).1
                change current.hi < caseRanges[i].lo at order
                change current.lo ≤ current.hi at valid
                omega
          exact ⟨i, bound, low, stays, found, by rw [← found, covers, decide_eq_true_eq]; exact hit⟩
      · rw [ite_eq_right left]
        by_cases right : current.hi < r
        · rw [ite_eq_left right, ih (mid + 1) hi within (by omega)]
          constructor
          · rintro ⟨i, bound, low, high, found, hit⟩
            exact ⟨i, bound, by omega, high, found, hit⟩
          · rintro ⟨i, bound, low, high, found, hit⟩
            rw [← found, covers, decide_eq_true_eq] at hit
            have stays : mid + 1 ≤ i := by
              by_cases same : i = mid
              · subst i
                change current.lo ≤ r ∧ r ≤ current.hi at hit
                omega
              · by_cases beyond : mid + 1 ≤ i
                · exact beyond
                · have order := spanOrder i mid (by omega) midBound
                  have valid := (spanBounds mid midBound).1
                  change caseRanges[i].hi < current.lo at order
                  change current.lo ≤ current.hi at valid
                  omega
            exact ⟨i, bound, stays, high, found, by rw [← found, covers, decide_eq_true_eq]; exact hit⟩
        · rw [ite_eq_right right, Option.some.injEq]
          constructor
          · intro found
            exact ⟨mid, midBound, middle.1, middle.2, found, by
              rw [← found, covers, decide_eq_true_eq]
              exact ⟨Int.le_of_not_gt left, Int.le_of_not_gt right⟩⟩
          · rintro ⟨i, bound, _, _, found, hit⟩
            rw [← found, covers, decide_eq_true_eq] at hit
            have same : i = mid := by
              rcases Nat.lt_trichotomy i mid with before | same | beyond
              · have order := spanOrder i mid before midBound
                change caseRanges[i].hi < current.lo at order
                omega
              · exact same
              · have order := spanOrder mid i beyond bound
                change current.hi < caseRanges[i].lo at order
                omega
            subst i
            exact found
    · let mid := (lo + hi) / 2
      change
        (if lo < hi then
          match caseRanges[mid]? with
          | none => none
          | some current =>
            if r < current.lo then findRange r lo mid fuel
            else if current.hi < r then findRange r (mid + 1) hi fuel
            else some current
        else none) = some span ↔ _
      rw [ite_eq_right nonempty]
      constructor
      · intro impossible
        cases impossible
      · rintro ⟨i, bound, low, high, found, hit⟩
        omega

/-- Linear lookup specification over the pinned default table. -/
def defaultCaseRange (r : Int) : Option CaseRange :=
  caseRanges.find? (covers r)

theorem defaultCaseRange_miss (r : Int) :
    defaultCaseRange r = none ↔ ∀ span ∈ caseRanges, ¬ (span.lo ≤ r ∧ r ≤ span.hi) := by
  simp [defaultCaseRange, covers]

private theorem defaultCaseRange_hit (r : Int) (span : CaseRange) :
    defaultCaseRange r = some span ↔ intervalHit r 0 caseRanges.size span := by
  rw [defaultCaseRange, Array.find?_eq_some_iff_getElem]
  constructor
  · rintro ⟨hit, i, bound, found, _⟩
    exact ⟨i, bound, Nat.zero_le _, bound, found, hit⟩
  · rintro ⟨i, bound, _, _, found, hit⟩
    refine ⟨hit, i, bound, found, ?_⟩
    intro j before
    have order := spanOrder j i before bound
    rw [found] at order
    rw [covers, decide_eq_true_eq] at hit
    simp [covers, show ¬ (caseRanges[j].lo ≤ r ∧ r ≤ caseRanges[j].hi) by omega]

theorem findRange_default (r : Int) :
    findRange r 0 caseRanges.size caseRanges.size = defaultCaseRange r := by
  apply Option.ext
  intro span
  rw [findRange_hit r caseRanges.size 0 caseRanges.size span (Nat.le_refl _) (by simp),
    defaultCaseRange_hit]

private theorem defaultCaseRange_above (r : Int) (outside : 0x10ffff < r) :
    defaultCaseRange r = none := by
  apply (defaultCaseRange_miss r).2
  intro span member hit
  obtain ⟨i, bound, eq⟩ := Array.mem_iff_getElem.mp member
  have limits := (spanBounds i bound).2
  rw [eq] at limits
  omega

end

private def caseDelta (which : LetterCase) (span : CaseRange) : Int :=
  match which with
  | .upper => span.upper
  | .lower => span.lower
  | .title => span.title

private def caseParity (which : LetterCase) : Int :=
  match which with
  | .lower => 1
  | _ => 0

private def sourceMapping (which : LetterCase) (r : Int) (span : CaseRange) : Int :=
  let delta := caseDelta which span
  if delta > 0x10ffff then span.lo + 2 * ((r - span.lo) / 2) + caseParity which
  else r + delta

private def mapCase (which : LetterCase) (r : Int) : Int :=
  if 0x10ffff < r then r else
  (findRange r 0 caseRanges.size caseRanges.size).elim r (sourceMapping which r)

/-- For an alternating span, choose the adjustment to the original rune
from the desired parity and the input's parity relative to the span start. -/
private def specMapping (which : LetterCase) (r : Int) (span : CaseRange) : Int :=
  let delta := caseDelta which span
  if delta ≤ 0x10ffff then r + delta
  else r + (caseParity which - (r - span.lo) % 2)

def defaultMappedCase (which : LetterCase) (r : Int) : Int :=
  (defaultCaseRange r).elim r (specMapping which r)

private theorem sourceMapping_eq (which : LetterCase) (r : Int) (span : CaseRange) :
    sourceMapping which r span = specMapping which r span := by
  simp only [sourceMapping, specMapping]
  split <;> split <;> omega

private theorem defaultMappedCase_miss (which : LetterCase) (r : Int)
    (miss : defaultCaseRange r = none) : defaultMappedCase which r = r := by
  unfold defaultMappedCase
  rw [miss]
  rfl

private theorem mapCase_spec (which : LetterCase) (r : Int) :
    mapCase which r = defaultMappedCase which r := by
  by_cases outside : 0x10ffff < r
  · have shape : mapCase which r = r := by
      exact ite_eq_left outside
    exact shape.trans (defaultMappedCase_miss which r (defaultCaseRange_above r outside)).symm
  · have shape : mapCase which r =
        (findRange r 0 caseRanges.size caseRanges.size).elim r (sourceMapping which r) :=
      ite_eq_right outside
    rw [shape, findRange_default]
    exact congrArg (fun apply => (defaultCaseRange r).elim r apply)
      (funext (sourceMapping_eq which r))

/-- Go 1.27.0 unicode/letter.go:211–276. The ASCII branch also covers negative runes. -/
def toUpper (r : Int) : Int :=
  if r ≤ 0x7f then
    if 0x61 ≤ r ∧ r ≤ 0x7a then r - 32 else r
  else mapCase .upper r

/-- Go 1.27.0 unicode/letter.go:279–287. -/
def toLower (r : Int) : Int :=
  if r ≤ 0x7f then
    if 0x41 ≤ r ∧ r ≤ 0x5a then r + 32 else r
  else mapCase .lower r

/-- Go 1.27.0 unicode/letter.go:290–298. -/
def toTitle (r : Int) : Int :=
  if r ≤ 0x7f then
    if 0x61 ≤ r ∧ r ≤ 0x7a then r - 32 else r
  else mapCase .title r

theorem toUpper_ascii (r : Int) (h : r ≤ 0x7f) :
    toUpper r = if 0x61 ≤ r ∧ r ≤ 0x7a then r - 32 else r := by
  simp [toUpper, h]

theorem toLower_ascii (r : Int) (h : r ≤ 0x7f) :
    toLower r = if 0x41 ≤ r ∧ r ≤ 0x5a then r + 32 else r := by
  simp [toLower, h]

theorem toTitle_ascii (r : Int) (h : r ≤ 0x7f) :
    toTitle r = toUpper r := by
  simp [toTitle, toUpper, h]

theorem toUpper_spec (r : Int) :
    toUpper r = if r ≤ 0x7f then
      if 0x61 ≤ r ∧ r ≤ 0x7a then r - 32 else r
    else defaultMappedCase .upper r := by
  simp [toUpper, mapCase_spec]

theorem toLower_spec (r : Int) :
    toLower r = if r ≤ 0x7f then
      if 0x41 ≤ r ∧ r ≤ 0x5a then r + 32 else r
    else defaultMappedCase .lower r := by
  simp [toLower, mapCase_spec]

theorem toTitle_spec (r : Int) :
    toTitle r = if r ≤ 0x7f then
      if 0x61 ≤ r ∧ r ≤ 0x7a then r - 32 else r
    else defaultMappedCase .title r := by
  simp [toTitle, mapCase_spec]

theorem toUpper_of_range_miss (r : Int) (nonASCII : 0x7f < r)
    (miss : defaultCaseRange r = none) : toUpper r = r := by
  rw [toUpper_spec, ite_eq_right (Int.not_le.mpr nonASCII)]
  exact defaultMappedCase_miss .upper r miss

theorem toLower_of_range_miss (r : Int) (nonASCII : 0x7f < r)
    (miss : defaultCaseRange r = none) : toLower r = r := by
  rw [toLower_spec, ite_eq_right (Int.not_le.mpr nonASCII)]
  exact defaultMappedCase_miss .lower r miss

set_option maxRecDepth 8192 in
theorem toUpper_examples :
    toUpper 0x101 = 0x100 ∧ toUpper 0x1c5 = 0x1c4 ∧ toUpper 0x10428 = 0x10400 := by
  decide +kernel

set_option maxRecDepth 8192 in
theorem toLower_examples :
    toLower 0x100 = 0x101 ∧ toLower 0x1c5 = 0x1c6 ∧ toLower 0x10400 = 0x10428 := by
  decide +kernel

set_option maxRecDepth 8192 in
theorem toTitle_examples :
    toTitle 0x101 = 0x100 ∧ toTitle 0x1c4 = 0x1c5 ∧ toTitle 0x10428 = 0x10400 := by
  decide +kernel

/-- The public selector uses the default table and returns RuneError for invalid cases. -/
def to (selector r : Int) : Int :=
  if selector = 0 then mapCase .upper r
  else if selector = 1 then mapCase .lower r
  else if selector = 2 then mapCase .title r
  else 0xfffd

theorem to_invalid (selector r : Int) (invalid : selector < 0 ∨ 2 < selector) :
    to selector r = 0xfffd := by
  have n0 : selector ≠ 0 := by omega
  have n1 : selector ≠ 1 := by omega
  have n2 : selector ≠ 2 := by omega
  simp [to, n0, n1, n2]

theorem to_selectors (r : Int) :
    to 0 r = mapCase .upper r ∧ to 1 r = mapCase .lower r ∧
    to 2 r = mapCase .title r := ⟨rfl, rfl, rfl⟩

theorem to_spec (selector r : Int) :
    to selector r =
      if selector = 0 then defaultMappedCase .upper r
      else if selector = 1 then defaultMappedCase .lower r
      else if selector = 2 then defaultMappedCase .title r
      else 0xfffd := by
  simp [to, mapCase_spec]

set_option maxRecDepth 8192 in
theorem to_examples :
    to 0 0x61 = 0x41 ∧ to 1 0x41 = 0x61 ∧ to 2 0x1c4 = 0x1c5 ∧
    to 0 (-1) = -1 ∧ to 2 0x110000 = 0x110000 := by decide +kernel

end GoLean.Unicode.CaseConversion
