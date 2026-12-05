import GoLean.Index.Suffixarray.LmsLengthUnmap

namespace GoLean.Index.Suffixarray

private abbrev AssignState (width : Nat) := Nat × BitVec width × Nat × Array (BitVec width)

private def assignStep (text : List Nat) (len : Nat) :
    AssignState width → Nat → AssignState width
  | (id, lastLength, lastPos, state), pos =>
    let currentLength := state[pos / 2]!
    let n := currentLength.toNat
    let equalLength := currentLength == lastLength
    let equalText := n ≥ len || (text.drop pos).take n == (text.drop lastPos).take n
    if equalLength && equalText then (id,lastLength,lastPos,state.set! (pos / 2) (BitVec.ofNat width id))
    else (id+1,currentLength,pos,state.set! (pos / 2) (BitVec.ofNat width (id+1)))

private def assign (text : List Nat) (len : Nat) (order : List Nat)
    (sa : Array (BitVec width)) : Nat × Array (BitVec width) :=
  let (id, _, _, state) := order.foldl (assignStep text len) (0, (-1 : BitVec width), 0, sa)
  (id,state)

private abbrev LmsKey (width : Nat) := BitVec width × List Nat

/-- An encoded word already identifies the substring. A plain length needs
the corresponding symbol span to distinguish equal-length substrings. -/
private def lmsKey (text : List Nat) (len : Nat) (word : BitVec width) (pos : Nat) :
    LmsKey width :=
  (word, if len ≤ word.toNat then [] else (text.drop pos).take word.toNat)

private def names : Option (LmsKey width) → Nat → List (Nat × LmsKey width) →
    Nat × List (Nat × Nat)
  | _, id, [] => (id, [])
  | previous, id, (cell, key) :: rest =>
    let id := if previous == some key then id else id + 1
    let (total, writes) := names (some key) id rest
    (total, (cell, id) :: writes)

private def applyNames (sa : Array (BitVec width)) (writes : List (Nat × Nat)) :=
  writes.foldl (fun cells (cell, id) => cells.set! cell (BitVec.ofNat width id)) sa

private def originalKeys (text : List Nat) (len : Nat) (initial : Array (BitVec width))
    (order : List Nat) : List (Nat × LmsKey width) :=
  order.map fun pos => (pos / 2, lmsKey text len initial[pos / 2]! pos)

private theorem lmsKey_eq (text : List Nat) (len : Nat) (a b : BitVec width) (i j : Nat) :
    lmsKey text len a i = lmsKey text len b j ↔
      a = b ∧ (len ≤ a.toNat ∨ (text.drop i).take a.toNat = (text.drop j).take a.toNat) := by
  constructor
  · intro equality
    have same := congrArg Prod.fst equality
    change a = b at same
    subst b
    have contents := congrArg Prod.snd equality
    by_cases encoded : len ≤ a.toNat
    · exact ⟨rfl, Or.inl encoded⟩
    · exact ⟨rfl, Or.inr (by simpa [lmsKey, encoded] using contents)⟩
  · rintro ⟨rfl, equal⟩
    rcases equal with encoded | equal <;> simp [lmsKey, *]

private theorem applyNames_outside (sa : Array (BitVec width)) (writes : List (Nat × Nat))
    (k : Nat) (outside : k ∉ writes.map Prod.fst) :
    (applyNames sa writes)[k]? = sa[k]? := by
  induction writes generalizing sa with
  | nil => rfl
  | cons entry rest ih =>
    have diff : entry.1 ≠ k := fun eq => outside (by simp [eq])
    have restOutside : k ∉ rest.map Prod.fst := fun mem => outside (by simp [mem])
    unfold applyNames
    rw [List.foldl_cons]
    change (applyNames _ rest)[k]? = _
    rw [ih _ restOutside]
    change (sa.set! entry.1 (BitVec.ofNat width entry.2))[k]? = _
    rw [Array.set!_eq_setIfInBounds, Array.getElem?_setIfInBounds_ne diff]

private theorem assign_run (text : List Nat) (len : Nat) (initial : Array (BitVec width))
    (order : List Nat) (state : Array (BitVec width))
    (id : Nat) (lastLength : BitVec width) (lastPos : Nat) (previous : Option (LmsKey width))
    (distinct : (order.map (· / 2)).Nodup)
    (unread : ∀ pos ∈ order, state[pos / 2]! = initial[pos / 2]!)
    (lastKey : previous = some (lmsKey text len lastLength lastPos) ∨
      (previous = none ∧ ∀ pos ∈ order, initial[pos / 2]! ≠ lastLength)) :
    let actual := order.foldl (assignStep text len) (id,lastLength,lastPos,state)
    let expected := names previous id (originalKeys text len initial order)
    (actual.1, actual.2.2.2) = (expected.1, applyNames state expected.2) := by
  induction order generalizing state id lastLength lastPos previous with
  | nil => rfl
  | cons pos tail ih =>
    let word := initial[pos / 2]!
    let key := lmsKey text len word pos
    have readWord := unread pos (by simp)
    have passes :
        (word == lastLength && (len ≤ word.toNat ||
          (text.drop pos).take word.toNat == (text.drop lastPos).take word.toNat)) = true ↔
        previous = some key := by
      rcases lastKey with known | ⟨empty, unseen⟩
      · have orientation : lmsKey text len lastLength lastPos = key ↔
            key = lmsKey text len lastLength lastPos := eq_comm
        rw [known, Option.some_inj, orientation]
        simp [lmsKey_eq, key, beq_iff_eq]
      · simp [empty, beq_iff_eq, word, unseen pos (by simp)]
    have distinctTail : (tail.map (· / 2)).Nodup := (List.nodup_cons.mp distinct).2
    have different (q : Nat) (mem : q ∈ tail) : pos / 2 ≠ q / 2 := by
      intro eq
      have member : q / 2 ∈ tail.map (· / 2) := List.mem_map_of_mem mem
      exact (List.nodup_cons.mp distinct).1 (by simpa only [eq] using member)
    have nextUnread (number q : Nat) (mem : q ∈ tail) :
        (state.set! (pos / 2) (BitVec.ofNat width number))[q / 2]! = initial[q / 2]! := by
      rw [Array.getElem!_set!_ne _ _ _ _ (different q mem)]
      exact unread q (by simp [mem])
    by_cases same : previous = some key
    · have kept : (word == lastLength && (len ≤ word.toNat ||
          (text.drop pos).take word.toNat == (text.drop lastPos).take word.toNat)) = true :=
        passes.mpr same
      have known : previous = some (lmsKey text len lastLength lastPos) := by
        rcases lastKey with h | ⟨h, _⟩
        · exact h
        · rw [h] at same
          contradiction
      have previousKey : some key = some (lmsKey text len lastLength lastPos) := same.symm.trans known
      have result := ih (state.set! (pos / 2) (BitVec.ofNat width id)) id lastLength lastPos
        (some key) distinctTail (nextUnread id) (Or.inl previousKey)
      have goStep : assignStep text len (id,lastLength,lastPos,state) pos =
          (id,lastLength,lastPos,state.set! (pos / 2) (BitVec.ofNat width id)) := by
        simp only [assignStep, readWord]
        exact ite_eq_left kept
      have referenceStep : names previous id (originalKeys text len initial (pos :: tail)) =
          let (total, writes) := names (some key) id (originalKeys text len initial tail)
          (total, (pos / 2, id) :: writes) := by
        change names previous id ((pos / 2, key) :: originalKeys text len initial tail) = _
        simp [names, same]
      simp only [List.foldl_cons, goStep, referenceStep]
      generalize h : names (some key) id (originalKeys text len initial tail) = expected at result ⊢
      cases expected
      exact result
    · have changed : (word == lastLength && (len ≤ word.toNat ||
          (text.drop pos).take word.toNat == (text.drop lastPos).take word.toNat)) = false :=
        Bool.eq_false_iff.mpr (fun h => same (passes.mp h))
      have result := ih (state.set! (pos / 2) (BitVec.ofNat width (id + 1))) (id + 1) word pos
        (some key) distinctTail (nextUnread (id + 1)) (Or.inl rfl)
      have goStep : assignStep text len (id,lastLength,lastPos,state) pos =
          (id+1,word,pos,state.set! (pos / 2) (BitVec.ofNat width (id+1))) := by
        simp only [assignStep, readWord]
        exact ite_eq_right (by rw [changed]; decide)
      have referenceStep : names previous id (originalKeys text len initial (pos :: tail)) =
          let (total, writes) := names (some key) (id+1) (originalKeys text len initial tail)
          (total, (pos / 2, id+1) :: writes) := by
        change names previous id ((pos / 2, key) :: originalKeys text len initial tail) = _
        have unequal : (previous == some key) = false :=
          Bool.eq_false_iff.mpr (fun h => same (beq_iff_eq.mp h))
        simp [names, unequal]
      simp only [List.foldl_cons, goStep, referenceStep]
      generalize h : names (some key) (id + 1) (originalKeys text len initial tail) = expected at result ⊢
      cases expected
      exact result

def assignIDByte32 (text : List Nat) (order : List Nat) (sa : Array (BitVec 32)) :=
  assign text text.length order sa

def assignIDByte64 (text : List Nat) (order : List Nat) (sa : Array (BitVec 64)) :=
  assign text text.length order sa

def assignID32 (text : List Nat) (order : List Nat) (sa : Array (BitVec 32)) :=
  assign text text.length order sa

def assignID64 (text : List Nat) (order : List Nat) (sa : Array (BitVec 64)) :=
  assign text text.length order sa

private theorem names_cells (entries : List (Nat × LmsKey width))
    (previous : Option (LmsKey width)) (id : Nat) :
    (names previous id entries).2.map Prod.fst = entries.map Prod.fst := by
  induction entries generalizing previous id with
  | nil => rfl
  | cons entry rest ih =>
    obtain ⟨cell, key⟩ := entry
    simp [names, ih]

private theorem applyNames_size (sa : Array (BitVec width)) (writes : List (Nat × Nat)) :
    (applyNames sa writes).size = sa.size := by
  induction writes generalizing sa with
  | nil => rfl
  | cons entry rest ih =>
    obtain ⟨cell, id⟩ := entry
    simp [applyNames] at ih
    simpa [applyNames, Array.size_set! _ _ _] using ih (sa.set! cell (BitVec.ofNat width id))

/-- The expected IDs are formed from the immutable length words in tail
order. A changed key starts the next group, and other backing cells retain
their values, including spare capacity. -/
def IsLmsNameAssignment (text : List Nat) (order : List Nat) (sa : Array (BitVec width))
    (result : Nat × Array (BitVec width)) : Prop :=
  let expected := names none 0 (originalKeys text text.length sa order)
  result = (expected.1, applyNames sa expected.2) ∧ result.2.size = sa.size ∧
  ∀ k : Nat, k ∉ order.map (· / 2) → result.2[k]? = sa[k]?

private theorem assign_spec (text : List Nat) (order : List Nat) (sa : Array (BitVec width))
    (distinct : (order.map (· / 2)).Nodup)
    (noSentinel : ∀ i ∈ order, sa[i / 2]! ≠ -1) :
    IsLmsNameAssignment text order sa (assign text text.length order sa) := by
  let keys := originalKeys text text.length sa order
  let expected := names none 0 keys
  have runs : assign text text.length order sa = (expected.1, applyNames sa expected.2) :=
    assign_run text text.length sa order sa 0 (-1) 0 none distinct
      (fun _ _ => rfl) (Or.inr ⟨rfl, noSentinel⟩)
  have positions : expected.2.map Prod.fst = order.map (· / 2) := by
    change (names none 0 keys).2.map Prod.fst = _
    rw [names_cells]
    simp [keys, originalKeys, List.map_map, Function.comp_def]
  change assign text text.length order sa = (expected.1, applyNames sa expected.2) ∧ _
  refine ⟨runs, ?_⟩
  rw [runs]
  exact ⟨applyNames_size _ _, fun k outside => applyNames_outside _ _ k (positions ▸ outside)⟩

theorem assignIDByte32_spec (text : List Nat) (order : List Nat) (sa : Array (BitVec 32))
    (distinct : (order.map (· / 2)).Nodup) (noSentinel : ∀ i ∈ order, sa[i / 2]! ≠ -1) :
    IsLmsNameAssignment text order sa (assignIDByte32 text order sa) :=
  assign_spec text order sa distinct noSentinel

theorem assignIDByte64_spec (text : List Nat) (order : List Nat) (sa : Array (BitVec 64))
    (distinct : (order.map (· / 2)).Nodup) (noSentinel : ∀ i ∈ order, sa[i / 2]! ≠ -1) :
    IsLmsNameAssignment text order sa (assignIDByte64 text order sa) :=
  assign_spec text order sa distinct noSentinel

theorem assignID32_spec (text : List Nat) (order : List Nat) (sa : Array (BitVec 32))
    (distinct : (order.map (· / 2)).Nodup) (noSentinel : ∀ i ∈ order, sa[i / 2]! ≠ -1) :
    IsLmsNameAssignment text order sa (assignID32 text order sa) :=
  assign_spec text order sa distinct noSentinel

theorem assignID64_spec (text : List Nat) (order : List Nat) (sa : Array (BitVec 64))
    (distinct : (order.map (· / 2)).Nodup) (noSentinel : ∀ i ∈ order, sa[i / 2]! ≠ -1) :
    IsLmsNameAssignment text order sa (assignID64 text order sa) :=
  assign_spec text order sa distinct noSentinel

theorem assignIDByte32_empty (text : List Nat) (sa : Array (BitVec 32)) :
    assignIDByte32 text [] sa = (0,sa) := rfl

theorem assignIDByte64_empty (text : List Nat) (sa : Array (BitVec 64)) :
    assignIDByte64 text [] sa = (0,sa) := rfl

theorem assignID32_empty (text : List Nat) (sa : Array (BitVec 32)) :
    assignID32 text [] sa = (0,sa) := rfl

theorem assignID64_empty (text : List Nat) (sa : Array (BitVec 64)) :
    assignID64 text [] sa = (0,sa) := rfl

end GoLean.Index.Suffixarray
