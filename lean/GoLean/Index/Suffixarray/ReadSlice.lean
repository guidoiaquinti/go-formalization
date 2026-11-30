import GoLean.Encoding.Binary.VarintDecode

namespace GoLean.Index.Suffixarray

open GoLean.Encoding.Binary (uvarint varint uvarint_one)

/-- Decode entries from the remaining chunk. On successful Go input, each
    reported width is positive, so the initial payload length bounds the loop. -/
private def readEntries (maxIndex : Nat) : Nat → List (BitVec 8) → List Nat → Nat × List Nat
  | fuel + 1, byte :: bytes, slot :: slots =>
    let (value, width) := uvarint (byte :: bytes)
    if width ≤ 0 ∨ maxIndex ≤ value.toNat then (0, slot :: slots)
    else
      let (count, rest) := readEntries maxIndex fuel ((byte :: bytes).drop width.toNat) slots
      (count + 1, value.toNat :: rest)
  | _, _, slots => (0, slots)

private theorem readEntries_suffix (maxIndex fuel : Nat) (bytes : List (BitVec 8))
    (slots : List Nat) :
    (readEntries maxIndex fuel bytes slots).2.drop (readEntries maxIndex fuel bytes slots).1 =
      slots.drop (readEntries maxIndex fuel bytes slots).1 := by
  induction fuel generalizing bytes slots with
  | zero => simp [readEntries]
  | succ fuel ih =>
    cases bytes with
    | nil => simp [readEntries]
    | cons byte bytes =>
      cases slots with
      | nil => simp [readEntries]
      | cons slot slots =>
        simp only [readEntries]
        split
        · rfl
        · simpa using ih ((byte :: bytes).drop (uvarint (byte :: bytes)).2.toNat) slots

/-- Successful reads of canonical chunks, starting with the ten-byte header.
    Destination entries are represented by their nonnegative stored values. -/
def readSlice (chunk : List (BitVec 8)) (slots : List Nat) (maxIndex : Nat) : Nat × List Nat :=
  let size := (varint (chunk.take 10)).1.toNat
  readEntries maxIndex (size - 10) ((chunk.drop 10).take (size - 10)) slots

theorem readSlice_suffix (chunk : List (BitVec 8)) (slots : List Nat) (maxIndex : Nat) :
    (readSlice chunk slots maxIndex).2.drop (readSlice chunk slots maxIndex).1 =
      slots.drop (readSlice chunk slots maxIndex).1 := by
  exact readEntries_suffix maxIndex _ _ slots

theorem readSlice_empty (header : List (BitVec 8)) (length : header.length = 10)
    (size : (varint header).1 = 10) (slots : List Nat) (maxIndex : Nat) :
    readSlice header slots maxIndex = (0, slots) := by
  simp [readSlice, ← length, size, readEntries]

theorem readSlice_single (header : List (BitVec 8)) (length : header.length = 10)
    (size : (varint header).1 = 11) (byte : BitVec 8) (terminal : byte.toNat < 128)
    (slot : Nat) (slots : List Nat) (maxIndex : Nat) (bound : byte.toNat < maxIndex) :
    readSlice (header ++ [byte]) (slot :: slots) maxIndex = (1, byte.toNat :: slots) := by
  have take : (header ++ [byte]).take 10 = header := by simp [← length]
  have drop : (header ++ [byte]).drop 10 = [byte] := by simp [← length]
  simp [readSlice, take, drop, size, readEntries, uvarint_one byte terminal,
    Nat.mod_eq_of_lt (Nat.lt_trans terminal (by decide : 128 < 18446744073709551616)),
    Nat.not_le.mpr bound]

end GoLean.Index.Suffixarray
