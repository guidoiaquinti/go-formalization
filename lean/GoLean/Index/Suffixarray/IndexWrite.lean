import GoLean.Encoding.Binary.VarintPut

namespace GoLean.Index.Suffixarray

open GoLean.Encoding.Binary (putVarint uvarintBytes)

private def packed (available : Nat) : List Nat → List (BitVec 8) × List Nat
  | [] => ([],[])
  | x :: rest =>
    if available < 10 then ([],x :: rest)
    else
      let value := uvarintBytes x
      let (tail,remaining) := packed (available-value.length) rest
      (value ++ tail,remaining)

private def header (carry : List (BitVec 8)) (n : Nat) : List (BitVec 8) :=
  (putVarint (BitVec.ofNat 64 n) 10 carry).2

private def emit : Nat → List (BitVec 8) → List Nat → List (List (BitVec 8))
  | 0, _, _ | _, _, [] => []
  | fuel+1, carry, offsets =>
    let (body,rest) := packed (16384-10) offsets
    let next := header carry (10+body.length)
    (next ++ body) :: emit fuel next rest

structure WriteTrace where
  failed : Bool
  offered : List (List (BitVec 8))

/-- Go 1.27.0 index/suffixarray/suffixarray.go:213–235. The
    data and offsets are those of a constructed valid suffix index. -/
def indexWrite (data : List (BitVec 8)) (offsets : List Nat) (failureCall : Nat) : WriteTrace :=
  let first := header (List.replicate 10 0) data.length
  let offers := first :: data :: emit offsets.length first offsets
  if failureCall > 0 && failureCall ≤ offers.length then ⟨true,offers.take failureCall⟩
  else ⟨false,offers⟩

private theorem uvarint_length (width word : Nat) (fits : word < 128 ^ (width + 1)) :
    (uvarintBytes word).length ≤ width + 1 := by
  induction width generalizing word with
  | zero =>
    have small : word < 128 := by simpa using fits
    rw [uvarintBytes, ite_eq_left small]
    simp
  | succ width ih =>
    rw [uvarintBytes]
    split
    · simp
    · have rest : word / 128 < 128 ^ (width + 1) := by
        apply (Nat.div_lt_iff_lt_mul (by decide : 0 < 128)).mpr
        simpa [Nat.pow_succ] using fits
      simpa using Nat.succ_le_succ (ih _ rest)

private theorem uvarint_fits (word : Nat) (fits : word < 2 ^ 64) :
    (uvarintBytes word).length ≤ 10 :=
  uvarint_length 9 word (Nat.lt_of_lt_of_le fits (by decide))

private theorem packed_spec (available : Nat) (offsets : List Nat)
    (fits : ∀ n ∈ offsets, n < 2 ^ 64) :
    let (body, remaining) := packed available offsets
    ∃ used, offsets = used ++ remaining ∧ body = used.flatMap uvarintBytes ∧
      body.length ≤ available ∧ (remaining = [] ∨ available < body.length + 10) ∧
      (∀ i, i < used.length → ((used.take i).flatMap uvarintBytes).length + 10 ≤ available) := by
  induction offsets generalizing available with
  | nil => exact ⟨[], rfl, rfl, Nat.zero_le _, .inl rfl, by simp⟩
  | cons offset tail ih =>
    by_cases short : available < 10
    · simp only [packed, short, ite_true]
      exact ⟨[], rfl, rfl, Nat.zero_le _, .inr short, by simp⟩
    · have room : (uvarintBytes offset).length ≤ available :=
        Nat.le_trans (uvarint_fits offset (fits offset (by simp))) (Nat.le_of_not_gt short)
      obtain ⟨used, parts, bytes, bound, stop, reserved⟩ :=
        ih (available - (uvarintBytes offset).length) (fun n mem => fits n (by simp [mem]))
      simp only [packed, short, ite_false]
      refine ⟨offset :: used, congrArg (offset :: ·) parts, ?_, ?_, ?_, ?_⟩
      · simp only [List.flatMap_cons, bytes]
      · simp only [List.length_append]; omega
      · rcases stop with done | full
        · exact .inl done
        · apply Or.inr
          simp only [List.length_append]
          omega
      · intro i inside
        cases i with
        | zero => simpa using Nat.le_of_not_gt short
        | succ i =>
          have previous := reserved i (by simpa using inside)
          simp only [List.take_succ_cons, List.flatMap_cons, List.length_append]
          omega

private theorem packed_progress (available offset : Nat) (tail : List Nat) (room : 10 ≤ available) :
    (packed available (offset :: tail)).2.length < (offset :: tail).length := by
  have bound : ∀ (size : Nat) (items : List Nat), (packed size items).2.length ≤ items.length := by
    intro size items
    induction items generalizing size with
    | nil => simp [packed]
    | cons x xs ih =>
      by_cases short : size < 10
      · simp [packed, short]
      · simpa only [packed, short, ite_false, List.length_cons] using
          Nat.le_trans (ih (size - (uvarintBytes x).length)) (Nat.le_succ xs.length)
  simpa only [packed, Nat.not_lt.mpr room, ite_false, List.length_cons] using
    Nat.lt_succ_of_le (bound (available - (uvarintBytes offset).length) tail)

private def headerPayload (n : Nat) : List (BitVec 8) :=
  uvarintBytes (GoLean.Encoding.Binary.signedVarintWord (BitVec.ofNat 64 n))

def retainedIndexHeader (carry : List (BitVec 8)) (n : Nat) : List (BitVec 8) :=
  headerPayload n ++ carry.drop (headerPayload n).length

private theorem header_spec (carry : List (BitVec 8)) (n : Nat) :
    header carry n = retainedIndexHeader carry n := by
  have bound : GoLean.Encoding.Binary.signedVarintWord (BitVec.ofNat 64 n) < 2 ^ 64 := by
    unfold GoLean.Encoding.Binary.signedVarintWord
    split <;> exact BitVec.isLt _
  have size := uvarint_fits _ bound
  simp only [header, GoLean.Encoding.Binary.putVarint_backing, retainedIndexHeader, headerPayload]
  rw [List.take_of_length_le size, Nat.min_eq_right size]

/-- Every frame encodes a nonempty prefix of the remaining entries. The
    maximum-width reservation can stop a frame before the next value would
    exhaust the actual byte capacity. -/
inductive IndexFrames : List (BitVec 8) → List Nat → List (List (BitVec 8)) → Prop
  | done (carry) : IndexFrames carry [] []
  | next {carry used remaining body chunks} :
      used ≠ [] → body = used.flatMap uvarintBytes → body.length ≤ 16374 →
      (remaining = [] ∨ 16374 < body.length + 10) →
      (∀ i, i < used.length → ((used.take i).flatMap uvarintBytes).length + 10 ≤ 16374) →
      IndexFrames (retainedIndexHeader carry (10 + body.length)) remaining chunks →
      IndexFrames carry (used ++ remaining) ((retainedIndexHeader carry (10 + body.length) ++ body) :: chunks)

private theorem emit_spec (fuel : Nat) (carry : List (BitVec 8)) (offsets : List Nat)
    (enough : offsets.length ≤ fuel) (fits : ∀ n ∈ offsets, n < 2 ^ 64) :
    IndexFrames carry offsets (emit fuel carry offsets) := by
  induction fuel generalizing carry offsets with
  | zero =>
    have done : offsets = [] := List.length_eq_zero_iff.mp (Nat.eq_zero_of_le_zero enough)
    subst offsets
    exact .done carry
  | succ fuel ih =>
    cases offsets with
    | nil => exact .done carry
    | cons off tail =>
      obtain ⟨used, parts, bytes, bound, stop, reserved⟩ := packed_spec 16374 (off :: tail) fits
      have progress := packed_progress 16374 off tail (by decide)
      have nonempty : used ≠ [] := by
        intro empty
        simp [empty] at parts
        have same : (off :: tail) = (packed 16374 (off :: tail)).2 := parts
        exact (Nat.ne_of_lt progress) (congrArg List.length same).symm
      have length : (packed 16374 (off :: tail)).2.length ≤ fuel := by omega
      have restFits : ∀ n ∈ (packed 16374 (off :: tail)).2, n < 2 ^ 64 := by
        intro n mem
        exact fits n (by rw [parts]; exact List.mem_append_right _ mem)
      change IndexFrames carry (off :: tail)
        ((header carry (10 + (packed 16374 (off :: tail)).1.length) ++
          (packed 16374 (off :: tail)).1) :: _)
      have suffix := ih (header carry (10 + (packed 16374 (off :: tail)).1.length))
        (packed 16374 (off :: tail)).2 length restFits
      rw [header_spec] at suffix
      have next := IndexFrames.next nonempty bytes bound stop reserved suffix
      simp only [header_spec]
      simpa only [← parts, show 16384 - 10 = 16374 by decide, packed,
        show ¬ (16374 < 10) by decide, ite_false] using next

theorem indexWrite_spec (data : List (BitVec 8)) (offsets : List Nat) (failureCall : Nat)
    (fits : ∀ n ∈ offsets, n < 2 ^ 64) :
    let first := retainedIndexHeader (List.replicate 10 0) data.length
    ∃ chunks, IndexFrames first offsets chunks ∧
      let offers := first :: data :: chunks
      (indexWrite data offsets failureCall).failed =
        decide (0 < failureCall ∧ failureCall ≤ offers.length) ∧
      (indexWrite data offsets failureCall).offered =
        if 0 < failureCall ∧ failureCall ≤ offers.length then offers.take failureCall else offers := by
  dsimp
  rw [← header_spec]
  refine ⟨emit offsets.length (header (List.replicate 10 0) data.length) offsets,
    emit_spec _ _ _ (Nat.le_refl _) fits, ?_⟩
  simp only [indexWrite, Bool.and_eq_true, decide_eq_true_eq]
  split <;> simp_all <;> omega

theorem indexWrite_empty :
    (indexWrite [] [] 0).offered = [List.replicate 10 0,[]] := by
  simp [indexWrite, header, putVarint, GoLean.Encoding.Binary.signedVarintWord, uvarintBytes, emit]
  rfl

end GoLean.Index.Suffixarray
