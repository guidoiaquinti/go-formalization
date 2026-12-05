import Init.Data.BitVec.Basic
import Init.Data.Array.Lemmas
import Init.Data.List.Range

namespace GoLean.Index.Suffixarray

/-- Process the remaining indices from high to low, as in the Go loop. -/
private def packRange : Nat → Nat → Array (BitVec width) → Array (BitVec width)
  | 0, _, backing => backing
  | i + 1, write, backing =>
    let id := backing[i]?.getD 0
    if id.toInt > 0 then
      packRange i (write - 1) (backing.set! (write - 1) (id - 1))
    else packRange i write backing

private def packLms (length : Nat) (backing : Array (BitVec width)) :
    Option (Array (BitVec width)) :=
  if length = 0 then none
  else some (packRange (length / 2 + 1) length backing)

private def retainedId (id : BitVec width) : Option (BitVec width) :=
  if id.toInt > 0 then some (id - 1) else none

private def retainedLms (count : Nat) (backing : Array (BitVec width)) :
    List (BitVec width) :=
  (List.range count).filterMap fun index => retainedId (backing[index]?.getD 0)

private theorem retainedLms_succ (n : Nat) (backing : Array (BitVec width)) :
    retainedLms (n + 1) backing =
      retainedLms n backing ++ (retainedId (backing[n]?.getD 0)).toList := by
  rw [retainedLms, List.range_succ, List.filterMap_append]
  cases h : retainedId (backing[n]?.getD 0#width) <;> simp [retainedLms, h]

private theorem retainedLms_short (n : Nat) (backing : Array (BitVec width)) :
    (retainedLms n backing).length ≤ n := by
  simpa only [retainedLms, List.length_range] using
    List.length_filterMap_le (fun index => retainedId (backing[index]?.getD 0)) (List.range n)

private theorem retainedLms_set_above (n j : Nat) (backing : Array (BitVec width))
    (value : BitVec width) (above : n ≤ j) :
    retainedLms n (backing.set! j value) = retainedLms n backing := by
  induction n with
  | zero => rfl
  | succ n ih =>
    rw [retainedLms_succ, retainedLms_succ, ih (by omega)]
    rw [Array.set!_eq_setIfInBounds, Array.getElem?_setIfInBounds_ne (by omega)]

/-- The scan replaces exactly one contiguous interval. A write may coincide
with the current read, but its destination lies above all unread indices. -/
private theorem packRange_spec (count write : Nat) (backing : Array (BitVec width))
    (ordered : count ≤ write) (fits : write ≤ backing.size) :
    let ids := retainedLms count backing
    let out := packRange count write backing
    out.size = backing.size ∧ ∀ k : Nat,
      out[k]? = if write - ids.length ≤ k ∧ k < write
        then ids[k - (write - ids.length)]? else backing[k]? := by
  induction count generalizing write backing with
  | zero =>
    refine ⟨rfl, ?_⟩
    intro k
    have outside : ¬ (write ≤ k ∧ k < write) := by omega
    simp [packRange, retainedLms, outside]
  | succ n ih =>
    let id := backing[n]?.getD 0
    by_cases keep : id.toInt > 0
    · let dest := write - 1
      let altered := backing.set! dest (id - 1)
      have destFits : dest < backing.size := by dsimp [dest]; omega
      have size : altered.size = backing.size := Array.size_set! ..
      obtain ⟨len, pointwise⟩ := ih dest altered
        (by dsimp [dest]; omega) (by rw [size]; dsimp [dest]; omega)
      have unchangedIds := retainedLms_set_above n dest backing (id - 1) (by dsimp [dest]; omega)
      have out : packRange (n + 1) write backing = packRange n dest altered := by
        change (if id.toInt > 0 then packRange n dest altered else packRange n write backing) = _
        rw [ite_eq_left keep]
      have ids : retainedLms (n + 1) backing = retainedLms n backing ++ [id - 1] := by
        rw [retainedLms_succ]
        change retainedLms n backing ++ (retainedId id).toList = _
        simp [retainedId, keep]
      have start : write - (retainedLms (n + 1) backing).length =
          dest - (retainedLms n backing).length := by
        rw [ids]
        simp only [List.length_append, List.length_singleton]
        dsimp [dest]
        omega
      rw [out]
      refine ⟨len.trans size, ?_⟩
      intro k
      rw [pointwise, unchangedIds, start, ids]
      have bound := retainedLms_short n backing
      by_cases last : k = dest
      · subst k
        have before : ¬ (dest - (retainedLms n backing).length ≤ dest ∧ dest < dest) := by omega
        have inside : dest - (retainedLms n backing).length ≤ dest ∧ dest < write := by
          dsimp [dest]; omega
        have offset : dest - (dest - (retainedLms n backing).length) =
            (retainedLms n backing).length := by dsimp [dest]; omega
        simp only [ite_eq_right before, ite_eq_left inside, offset]
        rw [show altered = backing.set! dest (id - 1) from rfl,
          Array.set!_eq_setIfInBounds, Array.getElem?_setIfInBounds_self_of_lt destFits,
          List.getElem?_append_right (Nat.le_refl _)]
        simp
      · by_cases inside : dest - (retainedLms n backing).length ≤ k ∧ k < dest
        · have also : dest - (retainedLms n backing).length ≤ k ∧ k < write := by
            dsimp [dest] at inside ⊢
            omega
          simp only [ite_eq_left inside, ite_eq_left also]
          rw [List.getElem?_append_left (by dsimp [dest] at inside ⊢; omega)]
        · have outside : ¬ (dest - (retainedLms n backing).length ≤ k ∧ k < write) := by
            dsimp [dest] at inside last ⊢
            omega
          simp only [ite_eq_right inside, ite_eq_right outside]
          exact Array.getElem?_setIfInBounds_ne (Ne.symm last)
    · have out : packRange (n + 1) write backing = packRange n write backing := by
        change (if id.toInt > 0 then packRange n (write - 1)
          (backing.set! (write - 1) (id - 1)) else packRange n write backing) = _
        rw [ite_eq_right keep]
      have ids : retainedLms (n + 1) backing = retainedLms n backing := by
        rw [retainedLms_succ]
        change retainedLms n backing ++ (retainedId id).toList = _
        simp [retainedId, keep]
      rw [out, ids]
      exact ih write backing (by omega) fits

/-- Go 1.27.0 src/index/suffixarray/sais.go:638–646. Scan the low half
    through its midpoint, compacting positive IDs into the high end. -/
def mapLms32 (length : Nat) (backing : Array (BitVec 32)) (_numLMS : Int) :
    Option (Array (BitVec 32)) :=
  packLms length backing

/-- Go 1.27.0 src/index/suffixarray/sais2.go:1176–1184. The count parameter is unused. -/
def mapLms64 (length : Nat) (backing : Array (BitVec 64)) (_numLMS : Int) :
    Option (Array (BitVec 64)) :=
  packLms length backing

/-- Empty input faults. Otherwise every retained ID is written in original
order at the high end of the visible slice, and all other backing cells
(including spare capacity) keep their original values. -/
def IsLmsCompaction (length : Nat) (backing : Array (BitVec width))
    (result : Option (Array (BitVec width))) : Prop :=
  if length = 0 then result = none
  else
    let ids := retainedLms (length / 2 + 1) backing
    ∃ out, result = some out ∧ out.size = backing.size ∧
      ∀ k : Nat, out[k]? =
        if length - ids.length ≤ k ∧ k < length
        then ids[k - (length - ids.length)]? else backing[k]?

private theorem packLms_spec (length : Nat) (backing : Array (BitVec width))
    (legal : length ≤ backing.size) : IsLmsCompaction length backing (packLms length backing) := by
  by_cases empty : length = 0
  · simp [IsLmsCompaction, packLms, empty]
  · simp only [IsLmsCompaction, packLms, ite_eq_right empty]
    exact ⟨_, rfl, packRange_spec _ _ _ (by omega) legal⟩

theorem mapLms32_spec (length : Nat) (backing : Array (BitVec 32)) (count : Int)
    (legal : length ≤ backing.size) :
    IsLmsCompaction length backing (mapLms32 length backing count) :=
  packLms_spec length backing legal

theorem mapLms64_spec (length : Nat) (backing : Array (BitVec 64)) (count : Int)
    (legal : length ≤ backing.size) :
    IsLmsCompaction length backing (mapLms64 length backing count) :=
  packLms_spec length backing legal

theorem mapLms32_ignoresCount (length : Nat) (backing : Array (BitVec 32)) (x y : Int) :
    mapLms32 length backing x = mapLms32 length backing y := rfl

theorem mapLms32_compacts :
    mapLms32 6 #[4, 0, 5, 8, 19, 21, 99] (-8) =
      some #[4, 0, 5, 3, 4, 7, 99] := rfl

theorem mapLms64_ignoresCount (length : Nat) (backing : Array (BitVec 64)) (x y : Int) :
    mapLms64 length backing x = mapLms64 length backing y := rfl

theorem mapLms64_compacts :
    mapLms64 6 #[4, 0, 5, 8, 19, 21, 99] 3 =
      some #[4, 0, 5, 3, 4, 7, 99] := rfl

theorem mapLms32_empty (backing : Array (BitVec 32)) (count : Int) :
    mapLms32 0 backing count = none := rfl

end GoLean.Index.Suffixarray
