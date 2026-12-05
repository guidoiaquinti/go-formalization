import GoLean.Sort.SearchInterval
import GoLean.Unicode.CaseConversion
import GoLean.Unicode.SimpleFoldTables

namespace GoLean.Unicode

private def OrderedKeys (table : Array (Int × Int)) : Prop :=
  ∀ (i j : Nat) (left : i < table.size) (right : j < table.size),
    i < j → (table[i]'left).1 < (table[j]'right).1

set_option maxRecDepth 8192 in
set_option maxHeartbeats 3000000 in
private theorem caseOrbit_ordered : OrderedKeys caseOrbit := by
  have pairwise : caseOrbit.toList.Pairwise (fun a b : Int × Int => a.1 < b.1) := by
    decide +kernel
  intro i j ib jb before
  exact List.pairwise_iff_getElem.mp pairwise i j (by simpa using ib) (by simpa using jb) before

private def lookupOrbit (r : Int) : Option Int :=
  let cut := GoLean.Sort.searchInterval (fun i => decide (r ≤ caseOrbit[i]!.1)) 0 caseOrbit.size
  match caseOrbit[cut]? with
  | some (source, next) => if source = r then some next else none
  | none => none

private theorem lookupOrbit_hit (r next : Int) (i : Nat) (bounded : i < caseOrbit.size)
    (entry : caseOrbit[i] = (r, next)) : lookupOrbit r = some next := by
  have partition (j : Nat) (_lo : 0 ≤ j) (hi : j < caseOrbit.size) :
      decide (r ≤ caseOrbit[j]!.1) = true ↔ i ≤ j := by
    rw [getElem!_pos caseOrbit j hi, decide_eq_true_eq]
    have key : caseOrbit[i].1 = r := congrArg Prod.fst entry
    by_cases earlier : j < i
    · have h := caseOrbit_ordered j i hi bounded earlier
      omega
    · by_cases later : i < j
      · have h := caseOrbit_ordered i j bounded hi later
        omega
      · have equal : j = i := by omega
        subst j
        simp [key]
  have cut := GoLean.Sort.searchInterval_partition _ 0 caseOrbit.size i (Nat.zero_le _)
    (Nat.le_of_lt bounded) partition
  simp [lookupOrbit, cut, getElem?_pos caseOrbit i bounded, entry]

private theorem lookupOrbit_miss (r : Int)
    (absent : ∀ i (valid : i < caseOrbit.size), (caseOrbit[i]'valid).1 ≠ r) :
    lookupOrbit r = none := by
  unfold lookupOrbit
  let cut := GoLean.Sort.searchInterval (fun i => decide (r ≤ caseOrbit[i]!.1)) 0 caseOrbit.size
  change (match caseOrbit[cut]? with
    | some (source, next) => if source = r then some next else none
    | none => none) = none
  by_cases present : cut < caseOrbit.size
  · rw [getElem?_pos caseOrbit cut present]
    cases entry : caseOrbit[cut] with
    | mk source next =>
      have different := absent cut present
      rw [entry] at different
      simp [different]
  · simp [getElem?_neg caseOrbit cut present]

/-- Go 1.27.0 unicode/letter.go:354–388.
The orbit search uses the source rune as the key. If absent, the
default case-range mapping prefers a changed lowercase rune. -/
def simpleFold (r : Int) : Int :=
  if r < 0 ∨ 0x10ffff < r then r
  else
    match asciiFold[r.toNat]? with
    | some next => next
    | none =>
      match lookupOrbit r with
      | some next => next
      | none =>
        let lower := CaseConversion.toLower r
        if lower != r then lower else CaseConversion.toUpper r

theorem simpleFold_outside (r : Int) (outside : r < 0 ∨ 0x10ffff < r) :
    simpleFold r = r := by
  unfold simpleFold
  split
  · rfl
  · contradiction

theorem simpleFold_ascii (r : Nat) (ascii : r < 128) :
    simpleFold r = asciiFold[r]'(by change r < 128; exact ascii) := by
  have within : ¬ ((r : Int) < 0 ∨ (0x10ffff : Int) < (r : Int)) := by omega
  have index : r < asciiFold.size := ascii
  simp [simpleFold, within, getElem?_pos asciiFold r index]

theorem simpleFold_special (r next : Int) (nonASCII : 128 ≤ r) (valid : r ≤ 0x10ffff)
    (i : Nat) (bounded : i < caseOrbit.size) (entry : caseOrbit[i] = (r, next)) :
    simpleFold r = next := by
  have within : ¬ (r < 0 ∨ 0x10ffff < r) := by omega
  have nonindex : ¬ r.toNat < asciiFold.size := by
    change ¬ r.toNat < 128
    omega
  simp [simpleFold, within, getElem?_neg asciiFold r.toNat nonindex,
    lookupOrbit_hit r next i bounded entry]

theorem simpleFold_default (r : Int) (nonASCII : 128 ≤ r) (valid : r ≤ 0x10ffff)
    (absent : ∀ i (inTable : i < caseOrbit.size), (caseOrbit[i]'inTable).1 ≠ r) :
    simpleFold r =
      if CaseConversion.toLower r ≠ r then CaseConversion.toLower r else CaseConversion.toUpper r := by
  have within : ¬ (r < 0 ∨ 0x10ffff < r) := by omega
  have nonindex : ¬ r.toNat < asciiFold.size := by
    change ¬ r.toNat < 128
    omega
  simp [simpleFold, within, getElem?_neg asciiFold r.toNat nonindex, lookupOrbit_miss r absent]

theorem simpleFold_default_identity (r : Int) (nonASCII : 128 ≤ r) (valid : r ≤ 0x10ffff)
    (absent : ∀ i (inTable : i < caseOrbit.size), (caseOrbit[i]'inTable).1 ≠ r)
    (lower : CaseConversion.toLower r = r) (upper : CaseConversion.toUpper r = r) :
    simpleFold r = r := by
  simp [simpleFold_default r nonASCII valid absent, lower, upper]

/-- The modeled cycle, starting at its requested member and stopping at
the first return. The four-entry bound is certified over the pinned support. -/
def foldOrbit (start : Int) : Nat → Int → Option (List Int)
  | 0, _ => none
  | fuel + 1, current =>
    let next := simpleFold current
    if next = start then some [current]
    else (foldOrbit start fuel next).map (current :: ·)

/-- Select the least member greater than r, or wrap to the least member.
The default r makes this total even if the supplied list is empty. -/
def orbitSuccessor (members : List Int) (r : Int) : Int :=
  match members.filter (fun x => r < x) with
  | [] => members.foldl min r
  | first :: rest => rest.foldl min first

private def orderedCycle (r : Int) : Bool :=
  match foldOrbit r 4 r with
  | some members => members.all (fun member => simpleFold member == orbitSuccessor members member)
  | none => false

private theorem orderedCycle_spec (r : Int) (checked : orderedCycle r = true) :
    ∃ members, foldOrbit r 4 r = some members ∧
      ∀ member ∈ members, simpleFold member = orbitSuccessor members member := by
  cases orbit : foldOrbit r 4 r with
  | none => simp [orderedCycle, orbit] at checked
  | some members =>
    refine ⟨members, rfl, ?_⟩
    simp [orderedCycle, orbit] at checked
    exact checked

private theorem foldOrbit_head (start current : Int) (fuel : Nat) (members : List Int)
    (observed : foldOrbit start fuel current = some members) : current ∈ members := by
  cases fuel with
  | zero => simp [foldOrbit] at observed
  | succ fuel =>
    simp only [foldOrbit] at observed
    split at observed
    · simp only [Option.some.injEq] at observed
      rw [← observed]
      simp
    · cases tail : foldOrbit start fuel (simpleFold current) with
      | none => simp [tail] at observed
      | some rest =>
        simp only [tail, Option.map_some, Option.some.injEq] at observed
        rw [← observed]
        simp

private def spanRunes (span : CaseConversion.CaseRange) : List Int :=
  (List.range (span.hi - span.lo + 1).toNat).map (fun i => span.lo + Int.ofNat i)

private theorem mem_spanRunes (span : CaseConversion.CaseRange) (r : Int)
    (inside : span.lo ≤ r ∧ r ≤ span.hi) : r ∈ spanRunes span := by
  simp only [spanRunes, List.mem_map, List.mem_range]
  refine ⟨(r - span.lo).toNat, by omega, ?_⟩
  have nonnegative : 0 ≤ r - span.lo := by omega
  change span.lo + ((r - span.lo).toNat : Int) = r
  rw [Int.toNat_of_nonneg nonnegative]
  omega

set_option maxRecDepth 8192 in
set_option maxHeartbeats 6000000 in
private theorem asciiOrdered : (List.range 128).all (fun n => orderedCycle n) = true := by
  decide +kernel

set_option maxRecDepth 8192 in
set_option maxHeartbeats 6000000 in
private theorem specialOrdered : caseOrbit.toList.all (fun entry => orderedCycle entry.1) = true := by
  decide +kernel

set_option maxRecDepth 8192 in
set_option maxHeartbeats 6000000 in
private theorem caseRangeOrdered : CaseConversion.caseRanges.toList.all
    (fun span => (spanRunes span).all orderedCycle) = true := by
  decide +kernel

private theorem orderedCycle_of_identity (r : Int) (identity : simpleFold r = r) :
    orderedCycle r = true := by
  simp [orderedCycle, foldOrbit, identity, orbitSuccessor]

private theorem orderedCycle_all (r : Int) : orderedCycle r = true := by
  by_cases outside : r < 0 ∨ 0x10ffff < r
  · exact orderedCycle_of_identity r (simpleFold_outside r outside)
  by_cases ascii : r < 128
  · have within : r.toNat < 128 := by omega
    simpa [Int.toNat_of_nonneg (show 0 ≤ r by omega)] using
      List.all_eq_true.mp asciiOrdered r.toNat (List.mem_range.mpr within)
  by_cases known : ∃ entry ∈ caseOrbit.toList, entry.1 = r
  · obtain ⟨entry, present, key⟩ := known
    rw [← key]
    exact List.all_eq_true.mp specialOrdered entry present
  by_cases range : ∃ span ∈ CaseConversion.caseRanges, span.lo ≤ r ∧ r ≤ span.hi
  · obtain ⟨span, present, inside⟩ := range
    have checked := List.all_eq_true.mp caseRangeOrdered span (Array.mem_toList_iff.mpr present)
    exact List.all_eq_true.mp checked r (mem_spanRunes span r inside)
  have noOrbit (i : Nat) (bounded : i < caseOrbit.size) : (caseOrbit[i]'bounded).1 ≠ r :=
    fun key => known ⟨caseOrbit[i], Array.getElem_mem_toList bounded, key⟩
  have noRange : CaseConversion.defaultCaseRange r = none :=
    (CaseConversion.defaultCaseRange_miss r).mpr (fun span present inside => range ⟨span, present, inside⟩)
  apply orderedCycle_of_identity
  exact simpleFold_default_identity r (by omega) (by omega) noOrbit
    (CaseConversion.toLower_of_range_miss r (by omega) noRange)
    (CaseConversion.toUpper_of_range_miss r (by omega) noRange)

/-- Every signed input closes a cycle within four steps. At each member, the
result is the least strictly greater member or the minimum at wraparound. -/
theorem simpleFold_orderedOrbit (r : Int) :
    ∃ members, foldOrbit r 4 r = some members ∧ r ∈ members ∧
      ∀ member ∈ members, simpleFold member = orbitSuccessor members member := by
  obtain ⟨members, seen, correct⟩ := orderedCycle_spec r (orderedCycle_all r)
  exact ⟨members, seen, foldOrbit_head r r 4 members seen, correct⟩

theorem simpleFold_singleton (r : Int) (orbit : foldOrbit r 4 r = some [r]) :
    simpleFold r = r := by
  obtain ⟨members, seen, _, correct⟩ := simpleFold_orderedOrbit r
  rw [orbit] at seen
  have same : [r] = members := Option.some.inj seen
  subst members
  simpa [orbitSuccessor] using correct r (by simp)

set_option maxRecDepth 8192 in
theorem simpleFold_KelvinCycle :
    simpleFold 0x4b = 0x6b ∧ simpleFold 0x6b = 0x212a ∧ simpleFold 0x212a = 0x4b := by
  decide +kernel

set_option maxRecDepth 8192 in
theorem simpleFold_orbitOverrides :
    simpleFold 0x130 = 0x130 ∧ simpleFold 0x131 = 0x131 ∧
    simpleFold 0x1c4 = 0x1c5 ∧ simpleFold 0x1c5 = 0x1c6 ∧ simpleFold 0x1c6 = 0x1c4 := by
  decide +kernel

set_option maxRecDepth 8192 in
theorem simpleFold_defaultPair :
    simpleFold 0x10400 = 0x10428 ∧ simpleFold 0x10428 = 0x10400 ∧ simpleFold 0xd800 = 0xd800 := by
  decide +kernel

end GoLean.Unicode
