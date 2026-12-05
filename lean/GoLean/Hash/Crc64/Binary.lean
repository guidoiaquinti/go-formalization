import GoLean.Hash.Crc64.Digest
import GoLean.Hash.Crc64.Update
import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Hash.Crc64

open GoLean.Encoding.Binary

/-- Go 1.27.0 hash/crc64/crc64.go:202–212. A nil table contributes no bytes. -/
def tableSum (table : Option Table) : BitVec 64 :=
  let bytes := table.elim [] fun t => (List.finRange 256).flatMap fun i => wordBytes (t i)
  checksum bytes (makeTable iso)

private def magic : List (BitVec 8) := [99, 114, 99, 2]

/-- Go 1.27.0 hash/crc64/crc64.go:111–116. The table checksum is supplied
by the caller to keep the framing operation separate from table traversal. -/
def appendBinary (crc tableHash : BitVec 64) (initial : List (BitVec 8)) :
    List (BitVec 8) × Bool :=
  (initial ++ magic ++ wordBytes tableHash ++ wordBytes crc, false)

def marshalBinary (crc tableHash : BitVec 64) : List (BitVec 8) × Bool :=
  appendBinary crc tableHash []

def unmarshalBinary (crc tableHash : BitVec 64) (input : List (BitVec 8)) :
    Nat × BitVec 64 :=
  if input.length < 4 || input.take 4 != magic then (1, crc)
  else if input.length != 20 then (2, crc)
  else if bigUint64 (input.drop 4) != some tableHash.toNat then (3, crc)
  else (0, BitVec.ofNat 64 ((bigUint64 (input.drop 12)).getD 0))

theorem tableSum_nil : tableSum none = 0 := checksum_empty (makeTable iso)

theorem appendBinary_frame (crc tableHash : BitVec 64) (initial : List (BitVec 8)) :
    (appendBinary crc tableHash initial).1.take initial.length = initial ∧
    (appendBinary crc tableHash initial).1.length = initial.length + 20 ∧
    (appendBinary crc tableHash initial).2 = false := by
  simp [appendBinary, magic, wordBytes, List.append_assoc]

theorem marshalBinary_frame (crc tableHash : BitVec 64) :
    (marshalBinary crc tableHash).1.length = 20 ∧ (marshalBinary crc tableHash).2 = false := by
  have frame := appendBinary_frame crc tableHash []
  exact ⟨frame.2.1, frame.2.2⟩

theorem unmarshalBinary_preserve (crc tableHash : BitVec 64) (input : List (BitVec 8))
    (rejected : (unmarshalBinary crc tableHash input).1 ≠ 0) :
    (unmarshalBinary crc tableHash input).2 = crc := by
  unfold unmarshalBinary at *
  split <;> try rfl
  split <;> try rfl
  split
  · rfl
  · simp_all

/-- The table checksum uses ISO CRC-64 over all table entries in index
order, with each entry contributing eight base-256 digits. -/
theorem tableSum_bytes (table : Table) :
    tableSum (some table) =
      checksum ((List.finRange 256).flatMap fun i =>
        (List.range 8).map (fun j => BitVec.ofNat 8 ((table i).toNat / 256 ^ (7 - j))))
        (makeTable iso) := by
  simp [tableSum, wordBytes_digits]

theorem appendBinary_bytes (crc tableHash : BitVec 64) (initial : List (BitVec 8)) :
    appendBinary crc tableHash initial =
      (initial ++ [99, 114, 99, 2] ++ ([tableHash, crc].flatMap fun word =>
        (List.range 8).map (fun j => BitVec.ofNat 8 (word.toNat / 256 ^ (7 - j)))), false) := by
  simp [appendBinary, magic, wordBytes_digits, List.append_assoc]

theorem marshalBinary_bytes (crc tableHash : BitVec 64) :
    marshalBinary crc tableHash =
      ([99, 114, 99, 2] ++ ([tableHash, crc].flatMap fun word =>
        (List.range 8).map (fun j => BitVec.ofNat 8 (word.toNat / 256 ^ (7 - j)))), false) := by
  simpa [marshalBinary] using appendBinary_bytes crc tableHash []

private def positionalValue : List (BitVec 8) → Nat
  | [] => 0
  | byte :: rest => byte.toNat * 256 ^ rest.length + positionalValue rest

private theorem fold_positional (bytes : List (BitVec 8)) (initial : Nat) :
    bytes.foldl (fun value byte => 256 * value + byte.toNat) initial =
      initial * 256 ^ bytes.length + positionalValue bytes := by
  induction bytes generalizing initial with
  | nil => simp [positionalValue]
  | cons byte rest ih =>
    simp only [List.foldl_cons, ih, List.length_cons, positionalValue, Nat.pow_succ]
    simp [Nat.add_mul, Nat.mul_comm, Nat.mul_assoc, Nat.add_assoc]

private theorem bigUint64_positional (bytes : List (BitVec 8)) (enough : 8 ≤ bytes.length) :
    bigUint64 bytes = some (positionalValue (bytes.take 8)) := by
  simp [bigUint64, readWord, Nat.not_lt_of_ge enough, fold_positional]

/-- Reject an invalid marker before inspecting length or table. A valid
frame installs the final eight bytes interpreted by their positional weight. -/
theorem unmarshalBinary_spec (crc tableHash : BitVec 64) (input : List (BitVec 8)) :
    unmarshalBinary crc tableHash input =
      if input.take 4 ≠ [99#8, 114#8, 99#8, 2#8] then (1, crc)
      else if input.length ≠ 20 then (2, crc)
      else if positionalValue (input.drop 4 |>.take 8) ≠ tableHash.toNat then (3, crc)
      else (0, BitVec.ofNat 64 (positionalValue (input.drop 12 |>.take 8))) := by
  by_cases header : input.take 4 = [99#8, 114#8, 99#8, 2#8]
  · have length : 4 ≤ input.length := by
      have count := congrArg List.length header
      simp only [List.length_take, List.length_cons, List.length_nil] at count
      omega
    by_cases exactLength : input.length = 20
    · have tableFits : 8 ≤ (input.drop 4).length := by simp [exactLength]
      have crcFits : 8 ≤ (input.drop 12).length := by simp [exactLength]
      simp [unmarshalBinary, magic, header, exactLength,
        bigUint64_positional _ tableFits, bigUint64_positional _ crcFits]
    · simp [unmarshalBinary, magic, header, Nat.not_lt_of_ge length, exactLength]
  · simp [unmarshalBinary, magic, header]

end GoLean.Hash.Crc64
