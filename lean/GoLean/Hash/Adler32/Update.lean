import GoLean.Hash.Adler32.State
import Init.Data.UInt.Lemmas

namespace GoLean.Hash.Adler32

private def wordMod : Nat := 2 ^ 32
private def laneMod : Nat := 65521
private def chunkSize : Nat := 5552

private def addByte (lanes : Nat × Nat) (byte : UInt8) : Nat × Nat :=
  let low := (lanes.1 + byte.toNat) % wordMod
  (low, (lanes.2 + low) % wordMod)

/-- Go processes four bytes in order, then drains the one-to-three byte
remainder. Both accumulators model uint32 arithmetic. -/
private def addChunk (lanes : Nat × Nat) : List UInt8 → Nat × Nat
  | a :: b :: c :: d :: rest =>
    addChunk (addByte (addByte (addByte (addByte lanes a) b) c) d) rest
  | tail => tail.foldl addByte lanes

private def chunks : Nat → (Nat × Nat) → List UInt8 → Nat × Nat
  | 0, lanes, _ => lanes
  | _, lanes, [] => lanes
  | fuel + 1, lanes, bytes =>
    let (low, high) := addChunk lanes (bytes.take chunkSize)
    chunks fuel (low % laneMod, high % laneMod) (bytes.drop chunkSize)

/-- Go 1.27.0, src/hash/adler32/adler32.go:87–114. The input word supplies
the raw sixteen-bit lanes, even when either is above the checksum modulus. -/
def updateWord (word : UInt32) (bytes : List UInt8) : UInt32 :=
  match bytes with
  | [] => word
  | _ :: _ =>
    let (low, high) := chunks bytes.length (word.toNat % 65536, word.toNat / 65536) bytes
    UInt32.ofNat (high * 65536 + low)

/-- Go 1.27.0, src/hash/adler32/adler32.go:116–119. An absent result
represents a panic before any receiver assignment. -/
def digestWrite (state : Digest) (bytes : List UInt8) : Option (UInt32 × Nat) :=
  state.map fun word => (updateWord word bytes, bytes.length)

/-- Go 1.27.0, src/hash/adler32/adler32.go:129. -/
def checksum (bytes : List UInt8) : UInt32 := updateWord 1 bytes

private def reduceLanes (lanes : Nat × Nat) : Nat × Nat :=
  (lanes.1 % laneMod, lanes.2 % laneMod)

private def rawByte (lanes : Nat × Nat) (byte : UInt8) : Nat × Nat :=
  let low := lanes.1 + byte.toNat
  (low, lanes.2 + low)

/-- Specification used by the native differential oracle: both lanes are
reduced after each individual byte, regardless of Go's chunk boundaries. -/
private def perByte (lanes : Nat × Nat) (byte : UInt8) : Nat × Nat :=
  let low := (lanes.1 + byte.toNat) % laneMod
  (low, (lanes.2 + low) % laneMod)

private theorem addChunk_fold (lanes : Nat × Nat) (bytes : List UInt8) :
    addChunk lanes bytes = bytes.foldl addByte lanes := by
  fun_induction addChunk lanes bytes <;> simp_all

private def maxLow (n : Nat) : Nat := 65535 + 255 * n

/-- A raw digest can start at 65535 in either lane, even though reduced
lanes are strictly below 65521. Bound the very first chunk too. -/
private def maxHigh : Nat → Nat
  | 0 => 65535
  | n + 1 => maxHigh n + maxLow (n + 1)

private theorem maxHigh_mono {n k : Nat} (h : n ≤ k) : maxHigh n ≤ maxHigh k := by
  induction h with
  | refl => exact Nat.le_refl _
  | step h ih => exact Nat.le_trans ih (Nat.le_add_right _ _)

private theorem maxHigh_chunk : maxHigh chunkSize < wordMod := by
  decide +kernel

private theorem raw_step_bound (lanes : Nat × Nat) (byte : UInt8) (n : Nat)
    (low : lanes.1 ≤ maxLow n) (high : lanes.2 ≤ maxHigh n) :
    (rawByte lanes byte).1 ≤ maxLow (n + 1) ∧ (rawByte lanes byte).2 ≤ maxHigh (n + 1) := by
  have b := UInt8.toNat_lt byte
  constructor
  · simp only [rawByte, maxLow] at *
    omega
  · simp only [rawByte, maxHigh, maxLow] at *
    omega

private theorem addByte_raw (lanes : Nat × Nat) (byte : UInt8) (n : Nat)
    (low : lanes.1 ≤ maxLow n) (high : lanes.2 ≤ maxHigh n)
    (within : n + 1 ≤ chunkSize) : addByte lanes byte = rawByte lanes byte := by
  obtain ⟨stepLow, stepHigh⟩ := raw_step_bound lanes byte n low high
  have bound := Nat.lt_of_le_of_lt (maxHigh_mono within) maxHigh_chunk
  have highFits := Nat.lt_of_le_of_lt stepHigh bound
  have lowFits : (rawByte lanes byte).1 < wordMod := by
    simp only [rawByte] at *
    omega
  change (((lanes.1 + byte.toNat) % wordMod),
    (lanes.2 + (lanes.1 + byte.toNat) % wordMod) % wordMod) = rawByte lanes byte
  simp only [rawByte] at lowFits highFits ⊢
  rw [Nat.mod_eq_of_lt lowFits, Nat.mod_eq_of_lt highFits]

private theorem wrappedFold_raw (lanes : Nat × Nat) (bytes : List UInt8) (n : Nat)
    (low : lanes.1 ≤ maxLow n) (high : lanes.2 ≤ maxHigh n)
    (within : n + bytes.length ≤ chunkSize) :
    bytes.foldl addByte lanes = bytes.foldl rawByte lanes := by
  induction bytes generalizing lanes n with
  | nil => rfl
  | cons byte tail ih =>
    simp only [List.foldl_cons]
    rw [addByte_raw lanes byte n low high (by simp at within; omega)]
    obtain ⟨stepLow, stepHigh⟩ := raw_step_bound lanes byte n low high
    exact ih _ (n + 1) stepLow stepHigh (by simp at within; omega)

private theorem reduction_step (lanes : Nat × Nat) (byte : UInt8) :
    reduceLanes (rawByte lanes byte) = perByte (reduceLanes lanes) byte := by
  simp [reduceLanes, rawByte, perByte]

private theorem reduction_fold (lanes : Nat × Nat) (bytes : List UInt8) :
    reduceLanes (bytes.foldl rawByte lanes) = bytes.foldl perByte (reduceLanes lanes) := by
  induction bytes generalizing lanes with
  | nil => rfl
  | cons byte tail ih =>
    simp only [List.foldl_cons, ih, reduction_step]

private theorem reduce_idempotent (lanes : Nat × Nat) :
    reduceLanes (reduceLanes lanes) = reduceLanes lanes := by
  simp [reduceLanes]

private theorem chunk_reference (lanes : Nat × Nat) (bytes : List UInt8)
    (low : lanes.1 ≤ 65535) (high : lanes.2 ≤ 65535) (within : bytes.length ≤ chunkSize) :
    reduceLanes (addChunk lanes bytes) = bytes.foldl perByte (reduceLanes lanes) := by
  rw [addChunk_fold, wrappedFold_raw lanes bytes 0 low high (by simpa), reduction_fold]

private theorem reducedLaneBound (value : Nat) : value % laneMod ≤ 65535 :=
  Nat.le_trans (Nat.le_of_lt (Nat.mod_lt value (by decide))) (by decide)

private theorem chunks_reference (fuel : Nat) (lanes : Nat × Nat) (bytes : List UInt8)
    (low : lanes.1 ≤ 65535) (high : lanes.2 ≤ 65535) (enough : bytes.length ≤ fuel) :
    reduceLanes (chunks fuel lanes bytes) = bytes.foldl perByte (reduceLanes lanes) := by
  induction fuel generalizing lanes bytes with
  | zero =>
    have empty : bytes = [] := List.length_eq_zero_iff.mp (by omega)
    simp [chunks, empty]
  | succ fuel ih =>
    cases bytes with
    | nil => rfl
    | cons byte tail =>
      let bytes := byte :: tail
      let chunk := bytes.take chunkSize
      let next := reduceLanes (addChunk lanes chunk)
      have nextLow : next.1 ≤ 65535 := reducedLaneBound _
      have nextHigh : next.2 ≤ 65535 := reducedLaneBound _
      have chunkFits : chunk.length ≤ chunkSize := by
        simpa only [chunk, List.length_take] using Nat.min_le_left chunkSize bytes.length
      have remaining : (bytes.drop chunkSize).length ≤ fuel := by
        simp only [List.length_drop, bytes, List.length_cons] at *
        unfold chunkSize
        omega
      change reduceLanes (chunks fuel next (bytes.drop chunkSize)) = _
      rw [ih _ _ nextLow nextHigh remaining]
      change (bytes.drop chunkSize).foldl perByte (reduceLanes next) =
        bytes.foldl perByte (reduceLanes lanes)
      rw [reduce_idempotent, chunk_reference lanes chunk low high chunkFits]
      rw [← List.foldl_append, List.take_append_drop]

private theorem chunks_keep_reduction (fuel : Nat) (lanes : Nat × Nat) (bytes : List UInt8)
    (reduced : reduceLanes lanes = lanes) :
    reduceLanes (chunks fuel lanes bytes) = chunks fuel lanes bytes := by
  induction fuel generalizing lanes bytes with
  | zero => exact reduced
  | succ fuel ih =>
    cases bytes with
    | nil => exact reduced
    | cons byte tail =>
      exact ih (reduceLanes (addChunk lanes ((byte :: tail).take chunkSize)))
        ((byte :: tail).drop chunkSize) (reduce_idempotent _)

private theorem perByte_reduce (lanes : Nat × Nat) (byte : UInt8) :
    perByte (reduceLanes lanes) byte = perByte lanes byte := by
  simp [perByte, reduceLanes]

/-- The nonempty case matches the byte-wise recurrence over all uint32
starting words and all finite inputs. Empty input retains raw lane bits. -/
def referenceUpdate (word : UInt32) (bytes : List UInt8) : UInt32 :=
  let (low, high) := bytes.foldl perByte (word.toNat % 65536, word.toNat / 65536)
  UInt32.ofNat (high * 65536 + low)

theorem updateWord_reference (word : UInt32) (bytes : List UInt8) :
    updateWord word bytes = referenceUpdate word bytes := by
  let lanes : Nat × Nat := (word.toNat % 65536, word.toNat / 65536)
  have bound := UInt32.toNat_lt word
  have low : lanes.1 ≤ 65535 := by dsimp [lanes]; omega
  have high : lanes.2 ≤ 65535 := by dsimp [lanes]; omega
  cases bytes with
  | nil =>
    change word = UInt32.ofNat (word.toNat / 65536 * 65536 + word.toNat % 65536)
    have packed : word.toNat / 65536 * 65536 + word.toNat % 65536 = word.toNat := by omega
    rw [packed]
    simp
  | cons byte tail =>
    let bytes := byte :: tail
    let next := reduceLanes (addChunk lanes (bytes.take chunkSize))
    have normalized : reduceLanes (chunks bytes.length lanes bytes) =
        chunks bytes.length lanes bytes := by
      change reduceLanes (chunks tail.length next (bytes.drop chunkSize)) =
        chunks tail.length next (bytes.drop chunkSize)
      exact chunks_keep_reduction _ _ _ (reduce_idempotent _)
    have h := chunks_reference bytes.length lanes bytes low high (Nat.le_refl _)
    rw [normalized] at h
    change chunks bytes.length lanes bytes = (byte :: tail).foldl perByte (reduceLanes lanes) at h
    simp only [List.foldl_cons, perByte_reduce] at h
    change UInt32.ofNat ((chunks bytes.length lanes bytes).2 * 65536 +
      (chunks bytes.length lanes bytes).1) =
      UInt32.ofNat (((byte :: tail).foldl perByte lanes).2 * 65536 +
        ((byte :: tail).foldl perByte lanes).1)
    rw [List.foldl_cons, h]

theorem checksum_reference (bytes : List UInt8) :
    checksum bytes = referenceUpdate 1 bytes := updateWord_reference 1 bytes

theorem digestWrite_reference (state : Digest) (bytes : List UInt8) :
    digestWrite state bytes = state.map (fun word => (referenceUpdate word bytes, bytes.length)) := by
  cases state <;> simp [digestWrite, updateWord_reference]

theorem updateWord_empty (word : UInt32) : updateWord word [] = word := rfl

theorem updateWord_oneByte (word : UInt32) (byte : UInt8) :
    updateWord word [byte] =
      let low := word.toNat % 65536 + byte.toNat
      UInt32.ofNat (((word.toNat / 65536 + low) % 65521) * 65536 + low % 65521) := by
  have wordBound := UInt32.toNat_lt word
  have byteBound := UInt8.toNat_lt byte
  have lowBound : word.toNat % 65536 + byte.toNat < 2 ^ 32 := by omega
  have highBound : word.toNat / 65536 + (word.toNat % 65536 + byte.toNat) < 2 ^ 32 := by omega
  change UInt32.ofNat ((((word.toNat / 65536 +
    (word.toNat % 65536 + byte.toNat) % (2 ^ 32)) % (2 ^ 32)) % 65521) *
    65536 + ((word.toNat % 65536 + byte.toNat) % (2 ^ 32)) % 65521) = _
  rw [Nat.mod_eq_of_lt lowBound, Nat.mod_eq_of_lt highBound]

theorem digestWrite_nil (bytes : List UInt8) : digestWrite none bytes = none := rfl

theorem digestWrite_updatesAndCounts (word : UInt32) (bytes : List UInt8) :
    digestWrite (some word) bytes = some (updateWord word bytes, bytes.length) := rfl

theorem checksum_empty : checksum [] = 1 := rfl

theorem checksum_oneByte (byte : UInt8) :
    checksum [byte] = UInt32.ofNat ((1 + byte.toNat) * 65537) := by
  have byteBound := UInt8.toNat_lt byte
  have reduced : 1 + byte.toNat < 65521 := by omega
  rw [checksum, updateWord_oneByte]
  change UInt32.ofNat (((0 + (1 + byte.toNat)) % 65521) * 65536 +
    (1 + byte.toNat) % 65521) = _
  simp only [Nat.zero_add, Nat.mod_eq_of_lt reduced]
  congr 1

theorem checksum_wikipedia :
    checksum [87, 105, 107, 105, 112, 101, 100, 105, 97] = 0x11e60398 := by decide

end GoLean.Hash.Adler32
