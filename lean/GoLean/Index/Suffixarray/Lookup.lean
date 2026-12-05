import GoLean.Index.Suffixarray.Accessors
import GoLean.Sort.Search
import Init.Data.List.Lex

namespace GoLean.Index.Suffixarray

private def suffixAt (s : IndexState) (i : Nat) : List (BitVec 8) :=
  match indexAt (some s) (Int.ofNat i) with
  | .ok v => (v.backing.getD []).take v.length
  | .error _ => []

private def rangeStart (s : IndexState) (needle : List (BitVec 8)) (length : Nat) : Nat :=
  GoLean.Sort.search (Int.ofNat length)
    (fun i => !(suffixAt s i).lex needle (fun a b => decide (a.toNat < b.toNat)))

private def rangeCount (s : IndexState) (needle : List (BitVec 8)) (lo length : Nat) : Nat :=
  GoLean.Sort.search (Int.ofNat (length - lo))
    (fun j => (suffixAt s (lo + j)).take needle.length != needle)

/-- Go 1.27.0 src/index/suffixarray/suffixarray.go:251–258. The model assumes a
    complete suffix index in lexicographic order. The two binary searches
    locate the first matching suffix and the first suffix beyond the group. -/
def lookupAll (receiver : Option IndexState) (needle : List (BitVec 8)) :
    Except AccessFailure Ints := do
  let .some s := receiver | throw .nilReceiver
  let length ← intsLen (some s.sa)
  let lo := rangeStart s needle length
  let hi := lo + rangeCount s needle lo length
  intsSlice (some s.sa) (Int.ofNat lo) (Int.ofNat hi)

/-- Go 1.27.0 src/index/suffixarray/suffixarray.go:265–285. Guards precede
    receiver access. A successful nonempty output is a fresh native-int list. -/
def indexLookup (width : Nat) (receiver : Option IndexState) (needle : List (BitVec 8))
    (limit : Int) : Except AccessFailure (Option (List Int)) := do
  if needle.isEmpty || limit = 0 then return none
  let located ← lookupAll receiver needle
  let length ← intsLen (some located)
  let count := if limit < 0 then length else min length limit.toNat
  if count = 0 then return none
  let found ← (List.range count).mapM fun i => intsGet (some located) (Int.ofNat i)
  return some (found.map fun i => (BitVec.ofInt width i).toInt)

/-- The suffix array partitions into suffixes below the needle, suffixes
with that prefix, and the remaining suffixes. -/
def IsPrefixPartition (s : IndexState) (needle : List (BitVec 8)) (lo hi : Nat) : Prop :=
  let length := s.sa.words32.length + s.sa.words64.length
  lo ≤ hi ∧ hi ≤ length ∧
  (∀ i < length, (suffixAt s i).lex needle (fun a b => decide (a.toNat < b.toNat)) = true ↔ i < lo) ∧
  (∀ i, lo ≤ i → i < length → ((suffixAt s i).take needle.length = needle ↔ i < hi))

private theorem take_lt_source (n : Nat) (left right : List (BitVec 8))
    (shorter : left.take n < right.take n) : left < right := by
  induction n generalizing left right with
  | zero => simp at shorter
  | succ n ih =>
    cases left <;> cases right
    · simp at shorter
    · simp
    · simp at shorter
    · simp only [List.take_succ_cons, List.cons_lt_cons_iff] at shorter ⊢
      rcases shorter with lt | ⟨eq, tails⟩
      · exact .inl lt
      · exact .inr ⟨eq, ih _ _ tails⟩

private theorem lt_needle_take (suffix needle : List (BitVec 8)) :
    suffix.take needle.length < needle ↔ suffix < needle := by
  induction needle generalizing suffix with
  | nil => simp
  | cons first rest ih =>
    cases suffix with
    | nil => simp
    | cons x xs =>
      simp only [List.length_cons, List.take_succ_cons, List.cons_lt_cons_iff, ih]

private theorem prefixCut (n : Nat) (p : Nat → Prop)
    (monotone : ∀ a b, a ≤ b → b < n → p a → p b) :
    ∃ cut, cut ≤ n ∧ ∀ i < n, p i ↔ cut ≤ i := by
  induction n with
  | zero => exact ⟨0, Nat.le_refl _, fun i inside => by omega⟩
  | succ n ih =>
    obtain ⟨cut, bound, cutAt⟩ := ih (fun a b le inside => monotone a b le (by omega))
    by_cases last : p n
    · refine ⟨cut, by omega, fun i inside => ?_⟩
      by_cases endIndex : i = n
      · subst i; simp [last, bound]
      · exact cutAt i (by omega)
    · refine ⟨n + 1, Nat.le_refl _, fun i inside => ?_⟩
      have absent : ¬ p i := fun hit => last (monotone i n (by omega) (by omega) hit)
      simp [absent, Nat.not_le.mpr inside]

/-- On sorted suffix views, the two partition points exist for every
needle, including an empty prefix or a prefix with no matches. -/
theorem prefixPartition_of_sorted (s : IndexState) (needle : List (BitVec 8))
    (sorted : ∀ a b, a ≤ b → b < s.sa.words32.length + s.sa.words64.length →
      suffixAt s a ≤ suffixAt s b) :
    ∃ lo hi, IsPrefixPartition s needle lo hi := by
  let length := s.sa.words32.length + s.sa.words64.length
  let key := fun i => (suffixAt s i).take needle.length
  obtain ⟨lo, loBound, loCut⟩ := prefixCut length (fun i => needle ≤ suffixAt s i)
    (fun a b le inside lower => List.le_trans lower (sorted a b le inside))
  have keysOrdered (a b : Nat) (le : a ≤ b) (inside : b < length) : key a ≤ key b :=
    fun reversed => sorted a b le inside (take_lt_source needle.length _ _ reversed)
  obtain ⟨hi, hiBound, hiCut⟩ := prefixCut length (fun i => needle < key i) (by
    intro a b le inside above
    exact Classical.byContradiction fun (absent : ¬ needle < key b) =>
      (List.le_trans (keysOrdered a b le inside) absent) above)
  have lowerAt i (inside : i < length) : (needle ≤ key i) ↔ lo ≤ i := by
    change (¬ key i < needle) ↔ lo ≤ i
    dsimp [key]
    rw [lt_needle_take]
    exact loCut i inside
  have ordered : lo ≤ hi := by
    by_cases inside : hi < length
    · exact (lowerAt hi inside).mp (List.le_of_lt ((hiCut hi inside).mpr (Nat.le_refl _)))
    · omega
  refine ⟨lo, hi, ordered, hiBound, ?_, ?_⟩
  · intro i inside
    change ((suffixAt s i).lex needle (fun a b => decide (a < b))) = true ↔ i < lo
    rw [List.lex_eq_true_iff_lt]
    constructor
    · intro less
      exact Nat.lt_of_not_ge (fun after => ((loCut i inside).mpr after) less)
    · intro before
      apply Classical.not_not.mp
      intro notLess
      exact Nat.not_le.mpr before ((loCut i inside).mp notLess)
  · intro i lower inside
    have le := (lowerAt i inside).mpr lower
    have matchPrefix : (key i = needle) ↔ ¬ needle < key i := by
      exact ⟨fun eq => eq ▸ List.lt_irrefl _, fun h => List.le_antisymm h le⟩
    exact matchPrefix.trans ((not_congr (hiCut i inside)).trans Nat.not_le)

theorem lookupAll_partition (s : IndexState) (needle : List (BitVec 8)) (lo hi : Nat)
    (partition : IsPrefixPartition s needle lo hi) :
    lookupAll (some s) needle = intsSlice (some s.sa) (Int.ofNat lo) (Int.ofNat hi) := by
  let length := s.sa.words32.length + s.sa.words64.length
  obtain ⟨ordered, bounded, below, prefixAt⟩ := partition
  have start : rangeStart s needle length = lo := by
    unfold rangeStart
    apply GoLean.Sort.search_spec
    · simpa using Nat.le_trans ordered bounded
    · intro i within
      change i < length at within
      rw [Bool.not_eq_true', Bool.eq_false_iff, ne_eq, below i within, Nat.not_lt]
  have count : rangeCount s needle lo length = hi - lo := by
    unfold rangeCount
    apply GoLean.Sort.search_spec
    · change hi - lo ≤ length - lo
      omega
    · intro j within
      change j < length - lo at within
      have inside : lo + j < length := by omega
      have direction : ¬ lo + j < hi ↔ hi - lo ≤ j := by omega
      have fromLo : lo ≤ lo + j := Nat.le_add_right _ _
      rw [bne_iff_ne, ne_eq, prefixAt (lo + j) fromLo inside]
      exact direction
  have endIndex : lo + (hi - lo) = hi := by omega
  simp only [lookupAll, intsLen_sum]
  change intsSlice (some s.sa) (Int.ofNat (rangeStart s needle length))
    (Int.ofNat (rangeStart s needle length + rangeCount s needle (rangeStart s needle length) length)) = _
  rw [start, count, endIndex]

theorem IsPrefixPartition.matches (s : IndexState) (needle : List (BitVec 8)) (lo hi i : Nat)
    (partition : IsPrefixPartition s needle lo hi)
    (inside : i < s.sa.words32.length + s.sa.words64.length) :
    (suffixAt s i).take needle.length = needle ↔ lo ≤ i ∧ i < hi := by
  obtain ⟨_, _, below, prefixAt⟩ := partition
  by_cases lower : lo ≤ i
  · rw [prefixAt i lower inside]
    simp [lower]
  · have less := (below i inside).mpr (Nat.lt_of_not_ge lower)
    change ((suffixAt s i).lex needle (fun a b => decide (a < b))) = true at less
    have order := (lt_needle_take (suffixAt s i) needle).mpr (List.lex_eq_true_iff_lt.mp less)
    constructor
    · intro same
      rw [same] at order
      exact (List.lt_irrefl _ order).elim
    · exact fun both => (lower both.1).elim

theorem lookupAll_view32 (s : IndexState) (needle : List (BitVec 8)) (lo hi : Nat)
    (partition : IsPrefixPartition s needle lo hi)
    (selected : s.sa.words32.backing.isSome = true) (inactive : s.sa.words64.length = 0)
    (legal : s.sa.words32.length ≤ s.sa.words32.capacity) :
    lookupAll (some s) needle =
      .ok ⟨⟨s.sa.words32.backing.map (·.drop lo), hi - lo⟩, ⟨none, 0⟩⟩ := by
  have bounds : lo ≤ hi ∧ hi ≤ s.sa.words32.capacity := by
    refine ⟨partition.1, ?_⟩
    exact Nat.le_trans (by simpa [inactive] using partition.2.1) legal
  rw [lookupAll_partition s needle lo hi partition, intsSlice_view32 _ _ _ selected]
  simp [Nat.not_lt.mpr bounds.1, Nat.not_lt.mpr bounds.2, Int.ofNat_lt] <;> rfl

theorem lookupAll_view64 (s : IndexState) (needle : List (BitVec 8)) (lo hi : Nat)
    (partition : IsPrefixPartition s needle lo hi)
    (selected : s.sa.words32.backing.isSome = false) (inactive : s.sa.words32.length = 0)
    (legal : s.sa.words64.length ≤ s.sa.words64.capacity) :
    lookupAll (some s) needle =
      .ok ⟨⟨none, 0⟩, ⟨s.sa.words64.backing.map (·.drop lo), hi - lo⟩⟩ := by
  have bounds : lo ≤ hi ∧ hi ≤ s.sa.words64.capacity := by
    refine ⟨partition.1, ?_⟩
    exact Nat.le_trans (by simpa [inactive] using partition.2.1) legal
  rw [lookupAll_partition s needle lo hi partition, intsSlice_view64 _ _ _ selected]
  simp [Nat.not_lt.mpr bounds.1, Nat.not_lt.mpr bounds.2, Int.ofNat_lt] <;> rfl

theorem lookupAll_nil (needle : List (BitVec 8)) :
    lookupAll none needle = .error .nilReceiver := rfl

theorem lookupAll_emptyNeedle (s : IndexState) :
    lookupAll (some s) [] =
      intsSlice (some s.sa) 0 (Int.ofNat (s.sa.words32.length + s.sa.words64.length)) := by
  let length := s.sa.words32.length + s.sa.words64.length
  apply lookupAll_partition s [] 0 length
  refine ⟨Nat.zero_le _, Nat.le_refl _, ?_, ?_⟩
  · intro i _
    simp
  · intro i _ inside
    simp [length, inside]

theorem indexLookup_empty (width : Nat) (receiver : Option IndexState) (limit : Int) :
    indexLookup width receiver [] limit = .ok none := by simp [indexLookup]; rfl

theorem indexLookup_zero (width : Nat) (receiver : Option IndexState)
    (needle : List (BitVec 8)) :
    indexLookup width receiver needle 0 = .ok none := by simp [indexLookup]; rfl

/-- The selected view contributes only visible words, even when its
backing slice has spare cells. -/
def visibleOffsets (view : Ints) : List Int :=
  if view.words32.backing.isSome then
    ((view.words32.backing.getD []).take view.words32.length).map BitVec.toInt
  else ((view.words64.backing.getD []).take view.words64.length).map BitVec.toInt

private theorem mapReads (view : Ints) (offsets : List Int) (indices : List Nat)
    (read : ∀ i ∈ indices, intsGet (some view) (Int.ofNat i) = .ok (offsets[i]?.getD 0)) :
    indices.mapM (fun i => intsGet (some view) (Int.ofNat i)) =
      .ok (indices.map (fun i => offsets[i]?.getD 0)) := by
  induction indices with
  | nil => rfl
  | cons i rest ih =>
    rw [List.mapM_cons, read i (by simp), ih (fun j hj => read j (by simp [hj]))]
    rfl

private theorem take_offsets (offsets : List Int) (count : Nat) (fits : count ≤ offsets.length) :
    (List.range count).map (fun i => offsets[i]?.getD 0) = offsets.take count := by
  apply List.ext_getElem?
  intro i
  by_cases inside : i < count
  · have existsOffset : i < offsets.length := Nat.lt_of_lt_of_le inside fits
    simp [inside,
      List.getElem?_eq_getElem existsOffset]
  · simp [List.getElem?_take, inside]

theorem indexLookup_view (width : Nat) (receiver : Option IndexState)
    (needle : List (BitVec 8)) (limit : Int) (view : Ints)
    (located : lookupAll receiver needle = .ok view)
    (needlePresent : needle ≠ []) (nonzero : limit ≠ 0)
    (legal32 : view.words32.length ≤ view.words32.capacity)
    (legal64 : view.words64.length ≤ view.words64.capacity)
    (inactive32 : view.words32.backing.isSome = false → view.words32.length = 0)
    (inactive64 : view.words32.backing.isSome = true → view.words64.length = 0) :
    let offsets := visibleOffsets view
    let picked := if limit < 0 then offsets else offsets.take limit.toNat
    indexLookup width receiver needle limit =
      .ok (if picked.isEmpty then none else
        some (picked.map (fun value => (BitVec.ofInt width value).toInt))) := by
  let offsets := visibleOffsets view
  have length : offsets.length = view.words32.length + view.words64.length := by
    cases selected : view.words32.backing.isSome
    · have room : view.words64.length ≤ (view.words64.backing.getD []).length := legal64
      simp [offsets, visibleOffsets, selected, inactive32 selected, Nat.min_eq_left room]
    · have room : view.words32.length ≤ (view.words32.backing.getD []).length := legal32
      simp [offsets, visibleOffsets, selected, inactive64 selected, Nat.min_eq_left room]
  have read (i : Nat) (inside : i < offsets.length) :
      intsGet (some view) (Int.ofNat i) = .ok (offsets[i]?.getD 0) := by
    cases selected : view.words32.backing.isSome
    · have h : i < view.words64.length := by simpa [length, inactive32 selected] using inside
      rw [intsGet_read64 view (Int.ofNat i) selected legal64 (Int.natCast_nonneg i) h]
      have cell : i < (view.words64.backing.getD []).length := Nat.lt_of_lt_of_le h legal64
      simp [offsets, visibleOffsets, selected, List.getElem?_map, h,
        List.getElem?_eq_getElem cell]
    · have h : i < view.words32.length := by simpa [length, inactive64 selected] using inside
      rw [intsGet_read32 view (Int.ofNat i) selected legal32 (Int.natCast_nonneg i) h]
      have cell : i < (view.words32.backing.getD []).length := Nat.lt_of_lt_of_le h legal32
      simp [offsets, visibleOffsets, selected, List.getElem?_map, h,
        List.getElem?_eq_getElem cell]
  have present : needle.isEmpty = false := by simpa using needlePresent
  let count := if limit < 0 then offsets.length else min offsets.length limit.toNat
  have fits : count ≤ offsets.length := by
    dsimp [count]
    split <;> omega
  have selectedValues :
      (List.range count).mapM (fun i => intsGet (some view) (Int.ofNat i)) =
        .ok (offsets.take count) := by
    rw [mapReads view offsets _ (fun i hi => read i (Nat.lt_of_lt_of_le (List.mem_range.mp hi) fits))]
    rw [take_offsets offsets count fits]
  have picked : (if limit < 0 then offsets else offsets.take limit.toNat) = offsets.take count := by
    by_cases negative : limit < 0
    · simp [count, negative]
    · simp only [count, negative, ite_false]
      rw [Nat.min_comm]
      exact List.take_eq_take_min
  have empty : (offsets.take count).isEmpty = true ↔ count = 0 := by
    simp [List.isEmpty_iff, ← List.length_eq_zero_iff, Nat.min_eq_left fits]
  dsimp only
  change _ = Except.ok (if (if limit < 0 then offsets else offsets.take limit.toNat).isEmpty
    then none else some _)
  rw [picked]
  simp only [empty]
  have guard : (needle.isEmpty || decide (limit = 0)) = false := by simp [present, nonzero]
  simp only [indexLookup, guard, Bool.false_eq_true, ite_false, located]
  change (do
    let size ← intsLen (some view)
    let remaining := if limit < 0 then size else min size limit.toNat
    if remaining = 0 then pure none else
    let found ← (List.range remaining).mapM (fun i => intsGet (some view) (Int.ofNat i))
    pure (some (found.map fun i => (BitVec.ofInt width i).toInt))) = _
  rw [intsLen_sum, ← length]
  change (if count = 0 then pure none else do
    let found ← (List.range count).mapM (fun i => intsGet (some view) (Int.ofNat i))
    pure (some (found.map fun i => (BitVec.ofInt width i).toInt))) = _
  rw [selectedValues]
  split <;> rfl

theorem indexLookup_nil (width : Nat) (needle : List (BitVec 8)) (limit : Int)
    (needlePresent : needle ≠ []) (nonzero : limit ≠ 0) :
    indexLookup width none needle limit = .error .nilReceiver := by
  have present : needle.isEmpty = false := by simpa using needlePresent
  simp [indexLookup, present, nonzero, lookupAll_nil] <;> rfl

private def bananaIndex : IndexState :=
  ⟨⟨some [98, 97, 110, 97, 110, 97], 6⟩,
    ⟨⟨some [5, 3, 1, 0, 4, 2, 99], 6⟩, ⟨none, 0⟩⟩⟩

private theorem lookupAll_bananaExact :
    lookupAll (some bananaIndex) [97, 110, 97] =
      .ok ⟨⟨some [3, 1, 0, 4, 2, 99], 2⟩, ⟨none, 0⟩⟩ := by
  have first : rangeStart bananaIndex [97, 110, 97] 6 = 1 := by
    unfold rangeStart
    apply GoLean.Sort.search_spec
    · decide
    · intro i h
      change i < 6 at h
      have cases : i = 0 ∨ i = 1 ∨ i = 2 ∨ i = 3 ∨ i = 4 ∨ i = 5 := by omega
      rcases cases with rfl | rfl | rfl | rfl | rfl | rfl <;> decide
  have second : rangeCount bananaIndex [97, 110, 97] 1 6 = 2 := by
    unfold rangeCount
    apply GoLean.Sort.search_spec
    · decide
    · intro i h
      change i < 5 at h
      have cases : i = 0 ∨ i = 1 ∨ i = 2 ∨ i = 3 ∨ i = 4 := by omega
      rcases cases with rfl | rfl | rfl | rfl | rfl <;> decide
  let firstSlot := rangeStart bananaIndex [97, 110, 97] 6
  change intsSlice (some bananaIndex.sa) (Int.ofNat firstSlot)
    (Int.ofNat (firstSlot + rangeCount bananaIndex [97, 110, 97] firstSlot 6)) = _
  have slot : firstSlot = 1 := first
  rw [slot, second]
  rfl

theorem lookupAll_banana :
    ((lookupAll (some bananaIndex) [97, 110, 97]).toOption.map
      (fun located => (located.words32.length, located.words32.backing))) =
      some (2, some [3, 1, 0, 4, 2, 99]) := by
  rw [lookupAll_bananaExact]
  rfl

theorem indexLookup_bananaLimited :
    (indexLookup 64 (some bananaIndex) [97, 110, 97] 1).toOption = some (some [3]) := by
  simp only [indexLookup, lookupAll_bananaExact]
  rfl

end GoLean.Index.Suffixarray
