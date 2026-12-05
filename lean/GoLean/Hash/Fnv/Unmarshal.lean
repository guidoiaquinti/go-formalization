import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Hash.Fnv.Unmarshal

open GoLean.Encoding.Binary

private def magic (variant : Nat) : List (BitVec 8) :=
  [102, 110, 118, BitVec.ofNat 8 variant]

private def decode (variant width state : Nat) (input : List (BitVec 8))
    (payload : List (BitVec 8) → Nat) : Nat × Nat :=
  if input.length < 4 || input.take 4 != magic variant then (1, state)
  else if input.length != 4 + width then (2, state)
  else (0, payload (input.drop 4))

private def widePayload (input : List (BitVec 8)) : Nat :=
  (bigUint64 input).getD 0 * 2^64 + (bigUint64 (input.drop 8)).getD 0

private theorem decode_errors_preserve (variant width state : Nat) (input : List (BitVec 8))
    (payload : List (BitVec 8) → Nat) :
    (decode variant width state input payload).1 ≠ 0 →
    (decode variant width state input payload).2 = state := by
  unfold decode
  split
  · simp
  · split <;> simp

private def appendDigit (word : Nat) (byte : BitVec 8) : Nat :=
  256 * word + byte.toNat

private theorem foldDigits (bytes : List (BitVec 8)) (initial : Nat) :
    bytes.foldl appendDigit initial =
      initial * 256 ^ bytes.length + bytes.foldl appendDigit 0 := by
  induction bytes generalizing initial with
  | nil => simp
  | cons byte tail ih =>
    simp only [List.foldl_cons, List.length_cons, appendDigit, Nat.mul_zero, Nat.zero_add]
    rw [ih (256 * initial + byte.toNat), ih byte.toNat]
    simp only [Nat.pow_succ, Nat.add_mul, Nat.add_assoc]
    ac_rfl

private theorem readExact (width : Nat) (data : List (BitVec 8)) (exact : data.length = width) :
    (readWord true width data).getD 0 = data.foldl appendDigit 0 := by
  subst width
  simp [readWord]
  rfl

private theorem wideExact (data : List (BitVec 8)) (exact : data.length = 16) :
    widePayload data = data.foldl appendDigit 0 := by
  have highLength : (data.take 8).length = 8 := by simp [exact]
  have lowLength : (data.drop 8).length = 8 := by simp [exact]
  unfold widePayload
  rw [bigUint64_prefix data]
  change (readWord true 8 (data.take 8)).getD 0 * 2 ^ 64 +
    (readWord true 8 (data.drop 8)).getD 0 = _
  rw [readExact _ _ highLength, readExact _ _ lowLength]
  symm
  calc
    data.foldl appendDigit 0 =
      ((data.take 8) ++ data.drop 8).foldl appendDigit 0 :=
        congrArg (List.foldl appendDigit 0) (List.take_append_drop 8 data).symm
    _ = _ := by
      simp only [List.foldl_append]
      rw [foldDigits (data.drop 8) ((data.take 8).foldl appendDigit 0), lowLength]

private theorem decode_spec (variant width state : Nat) (input : List (BitVec 8))
    (payload : List (BitVec 8) → Nat)
    (value : ∀ bytes, bytes.length = width → payload bytes = bytes.foldl appendDigit 0) :
    decode variant width state input payload =
      if input.take 4 ≠ magic variant then (1, state)
      else if input.length ≠ 4 + width then (2, state)
      else (0, (input.drop 4).foldl appendDigit 0) := by
  by_cases header : input.take 4 = magic variant
  · have len := congrArg List.length header
    simp [magic] at len
    have notShort : ¬ input.length < 4 := by omega
    by_cases exact : input.length = 4 + width
    · have payloadLength : (input.drop 4).length = width := by simp [exact]
      simp [decode, header, exact, value _ payloadLength]
    · simp [decode, header, notShort, exact]
  · simp [decode, header]

/-- Go 1.27.0 hash/fnv/fnv.go:284. Validate the identifier and length before storing the accumulator. -/
def unmarshal32 (state : Nat) (input : List (BitVec 8)) : Nat × Nat :=
  decode 1 4 state input (fun input => (bigUint32 input).getD 0)

theorem unmarshal32_errors_preserve (state : Nat) (input : List (BitVec 8)) :
    (unmarshal32 state input).1 ≠ 0 → (unmarshal32 state input).2 = state :=
  decode_errors_preserve 1 4 state input (fun input => (bigUint32 input).getD 0)

theorem unmarshal32_spec (state : Nat) (input : List (BitVec 8)) :
    unmarshal32 state input =
      if input.take 4 ≠ [102, 110, 118, 1] then (1, state)
      else if input.length ≠ 8 then (2, state)
      else (0, (input.drop 4).foldl (fun word byte => 256 * word + byte.toNat) 0) :=
  decode_spec 1 4 state input _ (fun _ exact => readExact 4 _ exact)

/-- Go 1.27.0 hash/fnv/fnv.go:295. Validate the identifier and length before storing the accumulator. -/
def unmarshal32a (state : Nat) (input : List (BitVec 8)) : Nat × Nat :=
  decode 2 4 state input (fun input => (bigUint32 input).getD 0)

theorem unmarshal32a_errors_preserve (state : Nat) (input : List (BitVec 8)) :
    (unmarshal32a state input).1 ≠ 0 → (unmarshal32a state input).2 = state :=
  decode_errors_preserve 2 4 state input (fun input => (bigUint32 input).getD 0)

theorem unmarshal32a_spec (state : Nat) (input : List (BitVec 8)) :
    unmarshal32a state input =
      if input.take 4 ≠ [102, 110, 118, 2] then (1, state)
      else if input.length ≠ 8 then (2, state)
      else (0, (input.drop 4).foldl (fun word byte => 256 * word + byte.toNat) 0) :=
  decode_spec 2 4 state input _ (fun _ exact => readExact 4 _ exact)

/-- Go 1.27.0 hash/fnv/fnv.go:306. Validate the identifier and length before storing the accumulator. -/
def unmarshal64 (state : Nat) (input : List (BitVec 8)) : Nat × Nat :=
  decode 3 8 state input (fun input => (bigUint64 input).getD 0)

theorem unmarshal64_errors_preserve (state : Nat) (input : List (BitVec 8)) :
    (unmarshal64 state input).1 ≠ 0 → (unmarshal64 state input).2 = state :=
  decode_errors_preserve 3 8 state input (fun input => (bigUint64 input).getD 0)

theorem unmarshal64_spec (state : Nat) (input : List (BitVec 8)) :
    unmarshal64 state input =
      if input.take 4 ≠ [102, 110, 118, 3] then (1, state)
      else if input.length ≠ 12 then (2, state)
      else (0, (input.drop 4).foldl (fun word byte => 256 * word + byte.toNat) 0) :=
  decode_spec 3 8 state input _ (fun _ exact => readExact 8 _ exact)

/-- Go 1.27.0 hash/fnv/fnv.go:317. Validate the identifier and length before storing the accumulator. -/
def unmarshal64a (state : Nat) (input : List (BitVec 8)) : Nat × Nat :=
  decode 4 8 state input (fun input => (bigUint64 input).getD 0)

theorem unmarshal64a_errors_preserve (state : Nat) (input : List (BitVec 8)) :
    (unmarshal64a state input).1 ≠ 0 → (unmarshal64a state input).2 = state :=
  decode_errors_preserve 4 8 state input (fun input => (bigUint64 input).getD 0)

theorem unmarshal64a_spec (state : Nat) (input : List (BitVec 8)) :
    unmarshal64a state input =
      if input.take 4 ≠ [102, 110, 118, 4] then (1, state)
      else if input.length ≠ 12 then (2, state)
      else (0, (input.drop 4).foldl (fun word byte => 256 * word + byte.toNat) 0) :=
  decode_spec 4 8 state input _ (fun _ exact => readExact 8 _ exact)

/-- Go 1.27.0 hash/fnv/fnv.go:328. Validate the identifier and length before storing the accumulator. -/
def unmarshal128 (state : Nat) (input : List (BitVec 8)) : Nat × Nat :=
  decode 5 16 state input widePayload

theorem unmarshal128_errors_preserve (state : Nat) (input : List (BitVec 8)) :
    (unmarshal128 state input).1 ≠ 0 → (unmarshal128 state input).2 = state :=
  decode_errors_preserve 5 16 state input widePayload

theorem unmarshal128_spec (state : Nat) (input : List (BitVec 8)) :
    unmarshal128 state input =
      if input.take 4 ≠ [102, 110, 118, 5] then (1, state)
      else if input.length ≠ 20 then (2, state)
      else (0, (input.drop 4).foldl (fun word byte => 256 * word + byte.toNat) 0) :=
  decode_spec 5 16 state input _ wideExact

/-- Go 1.27.0 hash/fnv/fnv.go:340. Validate the identifier and length before storing the accumulator. -/
def unmarshal128a (state : Nat) (input : List (BitVec 8)) : Nat × Nat :=
  decode 6 16 state input widePayload

theorem unmarshal128a_errors_preserve (state : Nat) (input : List (BitVec 8)) :
    (unmarshal128a state input).1 ≠ 0 → (unmarshal128a state input).2 = state :=
  decode_errors_preserve 6 16 state input widePayload

theorem unmarshal128a_spec (state : Nat) (input : List (BitVec 8)) :
    unmarshal128a state input =
      if input.take 4 ≠ [102, 110, 118, 6] then (1, state)
      else if input.length ≠ 20 then (2, state)
      else (0, (input.drop 4).foldl (fun word byte => 256 * word + byte.toNat) 0) :=
  decode_spec 6 16 state input _ wideExact

end GoLean.Hash.Fnv.Unmarshal
