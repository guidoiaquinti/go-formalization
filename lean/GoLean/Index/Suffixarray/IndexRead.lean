import GoLean.Index.Suffixarray.ReadSlice

namespace GoLean.Index.Suffixarray

open GoLean.Encoding.Binary (varint)

abbrev IndexBytes := List (BitVec 8)

inductive IndexReadWidth where
  | empty | narrow | wide
  deriving DecidableEq

structure IndexReadResult where
  reused : Bool
  width : IndexReadWidth
  data : IndexBytes
  offsets : List Nat
  unread : Nat

private def targetWidth (threshold size : Nat) : IndexReadWidth :=
  if size ≤ threshold then .narrow else .wide

private def allocate (capacity threshold size : Nat) (width : IndexReadWidth) : Bool :=
  decide (2 * size < capacity ∨ capacity < size ∨
    width = .narrow ∧ threshold < size ∨ width = .wide ∧ size ≤ threshold)

private def readIndexChunks (size : Nat) :
    Nat → List Nat → IndexBytes → Option (List Nat × Nat)
  | _, [], rest => some ([], rest.length)
  | 0, _ :: _, _ => none
  | fuel + 1, slot :: slots, rest => do
    let length := (varint (rest.take 10)).1.toNat
    let chunk := rest.take length
    let (count, written) := readSlice chunk (slot :: slots) size
    if count = 0 then none
    else
      let (tail, unread) ← readIndexChunks size fuel (written.drop count) (rest.drop length)
      return (written.take count ++ tail, unread)

/-- Successful canonical streams. On this scope a chunk writes at least one
    entry, so the declared suffix count bounds the number of iterations. -/
def indexRead (capacity threshold : Nat) (width : IndexReadWidth) (input : IndexBytes) :
    Option IndexReadResult := do
  let size := (varint (input.take 10)).1.toNat
  let fresh := allocate capacity threshold size width
  let data := (input.drop 10).take size
  let (offsets, unread) ← readIndexChunks size size (List.replicate size 0) (input.drop (10 + size))
  return ⟨!fresh, if fresh then targetWidth threshold size else width, data, offsets, unread⟩

theorem indexRead_empty (capacity threshold : Nat) (width : IndexReadWidth) (input : IndexBytes)
    (size : (varint (input.take 10)).1 = 0) :
    indexRead capacity threshold width input =
      some ⟨capacity == 0 && width != .wide,
        if capacity == 0 && width != .wide then width else .narrow, [], [], (input.drop 10).length⟩ := by
  cases width <;> cases capacity <;> simp [indexRead, size, allocate, targetWidth, readIndexChunks]

theorem indexRead_allocation (capacity threshold : Nat) (width : IndexReadWidth) (input : IndexBytes)
    (r : IndexReadResult) (success : indexRead capacity threshold width input = some r)
    (size : (varint (input.take 10)).1.toNat = r.data.length)
    (fresh : 2 * r.data.length < capacity ∨ capacity < r.data.length ∨
      width = .narrow ∧ threshold < r.data.length ∨ width = .wide ∧ r.data.length ≤ threshold) :
    r.reused = false ∧ r.width = if r.data.length ≤ threshold then .narrow else .wide := by
  unfold indexRead at success
  rw [size] at success
  simp only [allocate, decide_eq_true fresh, targetWidth, Bool.not_true, ite_true] at success
  cases h : readIndexChunks r.data.length r.data.length (List.replicate r.data.length 0)
      (input.drop (10 + r.data.length)) with
  | none => simp [h] at success
  | some result =>
    rcases result with ⟨offsets, unread⟩
    simp [h] at success
    exact ⟨congrArg IndexReadResult.reused success.symm,
      congrArg IndexReadResult.width success.symm⟩

theorem indexRead_reuse (capacity threshold : Nat) (width : IndexReadWidth) (input : IndexBytes)
    (r : IndexReadResult) (success : indexRead capacity threshold width input = some r)
    (size : (varint (input.take 10)).1.toNat = r.data.length)
    (keep : ¬ (2 * r.data.length < capacity ∨ capacity < r.data.length ∨
      width = .narrow ∧ threshold < r.data.length ∨ width = .wide ∧ r.data.length ≤ threshold)) :
    r.reused = true ∧ r.width = width := by
  unfold indexRead at success
  rw [size] at success
  simp only [allocate, decide_eq_false keep, Bool.not_false, Bool.false_eq_true, ite_false] at success
  cases h : readIndexChunks r.data.length r.data.length (List.replicate r.data.length 0)
      (input.drop (10 + r.data.length)) with
  | none => simp [h] at success
  | some result =>
    rcases result with ⟨offsets, unread⟩
    simp [h] at success
    exact ⟨congrArg IndexReadResult.reused success.symm,
      congrArg IndexReadResult.width success.symm⟩

end GoLean.Index.Suffixarray
