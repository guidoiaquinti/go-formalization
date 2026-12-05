import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Hash.CRC32

open GoLean.Encoding.Binary

private def wordBytes (word : BitVec 32) : List (BitVec 8) :=
  (List.range 4).map fun i => BitVec.ofNat 8 (word.toNat >>> (8 * (3 - i)))

private def magic : List (BitVec 8) := [99, 114, 99, 1]

/-- Go 1.27.0 hash/crc32/crc32.go:171–176. The table checksum is supplied
by the caller to keep the framing operation separate from table traversal. -/
def appendBinary (crc tableHash : BitVec 32) (initial : List (BitVec 8)) :
    List (BitVec 8) × Bool :=
  (initial ++ magic ++ wordBytes tableHash ++ wordBytes crc, false)

def marshalBinary (crc tableHash : BitVec 32) : List (BitVec 8) × Bool :=
  appendBinary crc tableHash []

def unmarshalBinary (crc tableHash : BitVec 32) (input : List (BitVec 8)) :
    Nat × BitVec 32 :=
  if input.length < 4 || input.take 4 != magic then (1, crc)
  else if input.length != 12 then (2, crc)
  else if bigUint32 (input.drop 4) != some tableHash.toNat then (3, crc)
  else (0, BitVec.ofNat 32 ((bigUint32 (input.drop 8)).getD 0))

/-- Express wire bytes as base-256 digits, from most to least significant. -/
theorem appendBinary_bytes (crc tableHash : BitVec 32) (initial : List (BitVec 8)) :
    appendBinary crc tableHash initial =
      (initial ++ [99, 114, 99, 1] ++ ([tableHash, crc].flatMap fun word =>
        (List.range 4).map (fun i => BitVec.ofNat 8 (word.toNat / 256 ^ (3 - i)))), false) := by
  simp [appendBinary, magic, wordBytes, Nat.shiftRight_eq_div_pow, Nat.pow_mul, List.append_assoc]

theorem marshalBinary_bytes (crc tableHash : BitVec 32) :
    marshalBinary crc tableHash =
      ([99, 114, 99, 1] ++ ([tableHash, crc].flatMap fun word =>
        (List.range 4).map (fun i => BitVec.ofNat 8 (word.toNat / 256 ^ (3 - i)))), false) := by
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

private theorem bigUint32_positional (bytes : List (BitVec 8)) (enough : 4 ≤ bytes.length) :
    bigUint32 bytes = some (positionalValue (bytes.take 4)) := by
  simp [bigUint32, readWord, Nat.not_lt_of_ge enough, fold_positional]

/-- Reject an invalid marker before inspecting length or table. A valid
frame installs the final four bytes interpreted by their positional weight. -/
theorem unmarshalBinary_spec (crc tableHash : BitVec 32) (input : List (BitVec 8)) :
    unmarshalBinary crc tableHash input =
      if input.take 4 ≠ [99#8, 114#8, 99#8, 1#8] then (1, crc)
      else if input.length ≠ 12 then (2, crc)
      else if positionalValue (input.drop 4 |>.take 4) ≠ tableHash.toNat then (3, crc)
      else (0, BitVec.ofNat 32 (positionalValue (input.drop 8 |>.take 4))) := by
  by_cases header : input.take 4 = [99#8, 114#8, 99#8, 1#8]
  · have length : 4 ≤ input.length := by
      have count := congrArg List.length header
      simp only [List.length_take, List.length_cons, List.length_nil] at count
      omega
    by_cases exactLength : input.length = 12
    · have tableFits : 4 ≤ (input.drop 4).length := by simp [exactLength]
      have crcFits : 4 ≤ (input.drop 8).length := by simp [exactLength]
      simp [unmarshalBinary, magic, header, exactLength,
        bigUint32_positional _ tableFits, bigUint32_positional _ crcFits]
    · simp [unmarshalBinary, magic, header, Nat.not_lt_of_ge length, exactLength]
  · simp [unmarshalBinary, magic, header]

end GoLean.Hash.CRC32
