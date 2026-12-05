import GoLean.Index.Suffixarray.Accessors
import GoLean.Encoding.Binary.VarintPut
import GoLean.Encoding.Binary.VarintDecode

namespace GoLean.Index.Suffixarray

open GoLean.Encoding.Binary (putVarint putUvarint varint)

structure IntegerWrite where
  status : String
  count : Nat
  backing : List (BitVec 8)
  offered : Option (Nat × Nat × List (BitVec 8))

private def writeOffer (capacity count : Nat) (writer : String) (backing : List (BitVec 8))
    (size : Nat) : IntegerWrite :=
  if backing.length < size then ⟨"bounds", 0, backing, none⟩
  else if writer = "nilIO" then ⟨"nilIO", 0, backing, none⟩
  else ⟨writer, count, backing, some (size, capacity, backing.take size)⟩

/-- Go 1.27.0 src/index/suffixarray/suffixarray.go:89–93. Write the whole
    ten-byte header, including retained padding, and return the writer error. -/
def writeInt (backing : List (BitVec 8)) (length : Nat) (value : BitVec 64)
    (writer : String) : IntegerWrite :=
  let (written, updated) := putVarint value length backing
  if written.isNone then ⟨"bounds", 0, updated, none⟩
  else writeOffer backing.length 0 writer updated 10

structure IntegerRead where
  status : String
  value : Int
  backing : List (BitVec 8)
  requests : List Nat

private def readRequests (readLimit : Nat) : Nat → Nat → Nat → List Nat
  | 0, _, _ => []
  | fuel + 1, needed, available =>
    if needed = 0 then []
    else
      let read := min (min needed readLimit) available
      needed :: (if read = available then []
        else readRequests readLimit fuel (needed - read) (available - read))

/-- Go 1.27.0 src/index/suffixarray/suffixarray.go:96–100. ReadFull writes
    through a capacity-checked ten-byte view, then Varint reads the original
    visible buffer even when ReadFull returned an error. -/
def readInt (backing : List (BitVec 8)) (length : Nat) (source : List (BitVec 8))
    (readLimit : Nat) (terminal : String) : IntegerRead :=
  if backing.length < 10 then ⟨"bounds", 0, backing, []⟩
  else if terminal = "nilIO" then ⟨"nilIO", 0, backing, []⟩
  else
    let count := min 10 source.length
    let updated := source.take count ++ backing.drop count
    let status := if count = 10 then "ok"
      else if terminal = "eof" && count ≠ 0 then "unexpected" else terminal
    ⟨status, (varint (updated.take length)).1, updated,
      readRequests (max 1 readLimit) 11 10 source.length⟩

private def packSlice (data : Ints) (length : Nat) :
    Nat → Nat → Nat → List (BitVec 8) → Option (Nat × Nat) × List (BitVec 8)
  | 0, count, pos, backing => (some (count, pos), backing)
  | fuel + 1, count, pos, backing =>
    if length < pos + 10 then (some (count, pos), backing)
    else
      match intsGet (some data) (Int.ofNat count) with
      | .error _ => (none, backing)
      | .ok value =>
        let (written, output) := putUvarint (BitVec.ofInt 64 value) (length - pos) (backing.drop pos)
        let backing := backing.take pos ++ output
        match written with
        | none => (none, backing)
        | some n => packSlice data length fuel (count + 1) (pos + n) backing

/-- Go 1.27.0 src/index/suffixarray/suffixarray.go:104–120. Reserve ten
    bytes for the size and require room for a full word before each entry. -/
def writeSlice (backing : List (BitVec 8)) (length : Nat) (data : Ints)
    (writer : String) : IntegerWrite :=
  let entries := (intsLen (some data)).toOption.getD 0
  let (packed, updated) := packSlice data length entries 0 10 backing
  match packed with
  | none => ⟨"bounds", 0, updated, none⟩
  | some (count, size) =>
    let (head, final) := putVarint (BitVec.ofNat 64 size) length updated
    if head.isNone then ⟨"bounds", 0, final, none⟩
    else writeOffer backing.length count writer final size

/-- The frame includes the existing padding. Bounds faults after encoding
still expose the prefix already written, including when the writer is absent. -/
theorem writeInt_spec (backing : List (BitVec 8)) (length : Nat) (value : BitVec 64)
    (writer : String) (legal : length ≤ backing.length) :
    let payload := GoLean.Encoding.Binary.uvarintBytes (GoLean.Encoding.Binary.signedVarintWord value)
    writeInt backing length value writer =
      if length < payload.length then
        ⟨"bounds", 0, payload.take length ++ backing.drop length, none⟩
      else
        let updated := payload ++ backing.drop payload.length
        if backing.length < 10 then ⟨"bounds", 0, updated, none⟩
        else if writer = "nilIO" then ⟨"nilIO", 0, updated, none⟩
        else ⟨writer, 0, updated, some (10, backing.length, updated.take 10)⟩ := by
  let payload := GoLean.Encoding.Binary.uvarintBytes (GoLean.Encoding.Binary.signedVarintWord value)
  by_cases fits : payload.length ≤ length
  · have size : (payload ++ backing.drop payload.length).length = backing.length := by
      simp only [List.length_append, List.length_drop]
      omega
    have whole := List.take_of_length_le fits
    have clipped := Nat.min_eq_right fits
    have notShort := Nat.not_lt.mpr fits
    dsimp [payload] at fits size whole clipped notShort
    simp only [writeInt, GoLean.Encoding.Binary.putVarint_result,
      GoLean.Encoding.Binary.putVarint_backing, fits, clipped, whole, notShort,
      Option.isNone_some, Bool.false_eq_true, ite_false, ite_true, writeOffer, size]
  · have short : length < payload.length := by omega
    have clipped := Nat.min_eq_left (Nat.le_of_lt short)
    dsimp [payload] at fits short clipped
    simp only [writeInt, GoLean.Encoding.Binary.putVarint_result,
      GoLean.Encoding.Binary.putVarint_backing, fits, clipped, short,
      Option.isNone_none, ite_false, ite_true]

theorem readInt_bounds (backing : List (BitVec 8)) (length : Nat) (source : List (BitVec 8))
    (readLimit : Nat) (terminal : String) (short : backing.length < 10) :
    readInt backing length source readLimit terminal = ⟨"bounds", 0, backing, []⟩ := by
  simp [readInt, short]

theorem readInt_nilReader (backing : List (BitVec 8)) (length : Nat) (source : List (BitVec 8))
    (readLimit : Nat) (enough : 10 ≤ backing.length) :
    readInt backing length source readLimit "nilIO" = ⟨"nilIO", 0, backing, []⟩ := by
  simp [readInt, Nat.not_lt.mpr enough]

/-- Every available byte, up to ten, replaces the corresponding backing cell.
Decode still uses the original visible length, independently of read status. -/
theorem readInt_frame (backing : List (BitVec 8)) (length : Nat) (source : List (BitVec 8))
    (readLimit : Nat) (terminal : String) (enough : 10 ≤ backing.length)
    (readerPresent : terminal ≠ "nilIO") :
    let result := readInt backing length source readLimit terminal
    result.backing = source.take 10 ++ backing.drop (min 10 source.length) ∧
    result.value = (varint ((source.take 10 ++ backing.drop (min 10 source.length)).take length)).1 ∧
    result.status =
      if 10 ≤ source.length then "ok"
      else if terminal = "eof" ∧ source ≠ [] then "unexpected" else terminal := by
  have take : source.take (min 10 source.length) = source.take 10 := by
    by_cases fits : 10 ≤ source.length
    · simp [Nat.min_eq_left fits]
    · simp [Nat.min_eq_right (by omega : source.length ≤ 10),
        List.take_of_length_le (by omega : source.length ≤ 10)]
  have full : min 10 source.length = 10 ↔ 10 ≤ source.length := by omega
  have empty : min 10 source.length = 0 ↔ source = [] := by
    rw [← List.length_eq_zero_iff]
    omega
  simp [readInt, Nat.not_lt.mpr enough, readerPresent, take, full, empty, Bool.and_eq_true]

theorem writeInt_keepsPadding :
    writeInt (List.replicate 12 99) 1 (BitVec.ofInt 64 (-1)) "other" =
      ⟨"other", 0, 1 :: List.replicate 11 99, some (10, 12, 1 :: List.replicate 9 99)⟩ := by
  simp [writeInt, putVarint, GoLean.Encoding.Binary.signedVarintWord,
    GoLean.Encoding.Binary.uvarintBytes]
  rfl

theorem readInt_staleAfterError :
    readInt (List.replicate 10 1) 10 [] 3 "eof" =
      ⟨"eof", -1, List.replicate 10 1, [10]⟩ := rfl

theorem readInt_shortView :
    readInt (List.replicate 10 99) 0 [14] 1 "eof" =
      ⟨"unexpected", 0, 14 :: List.replicate 9 99, [10]⟩ := rfl

theorem writeSlice_wordRoom :
    let data : Ints := ⟨⟨some [1], 1⟩, ⟨none, 0⟩⟩
    (writeSlice (List.replicate 20 99) 19 data "ok").count = 0 := by
  let header := putVarint (BitVec.ofNat 64 10) 19 (List.replicate 20 99)
  change (if header.1.isNone then IntegerWrite.mk "bounds" 0 header.2 none
    else writeOffer 20 0 "ok" header.2 10).count = 0
  split
  · rfl
  · unfold writeOffer
    split <;> rfl

end GoLean.Index.Suffixarray
