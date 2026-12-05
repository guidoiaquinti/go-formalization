namespace GoLean.Internal.Coverage.Uleb128

private def encode (value : Nat) : List Nat :=
  let low := value % 128
  let next := value / 128
  if next = 0 then [low]
  else (low+128) :: encode next
termination_by value
decreasing_by omega

private def decode : List Nat → Nat
  | [] => 0
  | digit :: tail => digit % 128 + 128 * decode tail

/-- Go 1.27.0 internal/coverage/uleb128/uleb128.go:7–21.
The fixed-width Go input is lifted to its unsigned natural value. -/
def appendUleb128 (initial : List Nat) (value : Nat) : List Nat :=
  initial ++ encode value

private theorem decode_encode (value : Nat) : decode (encode value) = value := by
  induction value using Nat.strongRecOn with
  | ind value ih =>
    rw [encode]
    split
    · simp [decode]
      omega
    · rw [decode, ih (value / 128) (by omega)]
      omega

/-- A canonical unsigned encoding ends with a byte below 128. Each
    earlier byte carries the continuation bit, and its remaining digits
    encode a nonzero quotient. -/
inductive Canonical : List Nat → Prop where
  | last (byte : Nat) (low : byte < 128) : Canonical [byte]
  | continued (byte : Nat) (tail : List Nat)
      (high : 128 ≤ byte) (fits : byte < 256)
      (rest : Canonical tail) (nonzero : 0 < decode tail) :
      Canonical (byte :: tail)

private theorem encode_canonical (value : Nat) : Canonical (encode value) := by
  induction value using Nat.strongRecOn with
  | ind value ih =>
    rw [encode]
    split
    · exact .last _ (Nat.mod_lt _ (by decide))
    · have low := Nat.mod_lt value (by decide : 0 < 128)
      apply Canonical.continued _ _ (by omega) (by omega) (ih _ (by omega))
      rw [decode_encode]
      omega

private theorem canonical_decode (bytes : List Nat) (valid : Canonical bytes) :
    encode (decode bytes) = bytes := by
  induction valid with
  | last byte low =>
    simp [decode, encode, Nat.mod_eq_of_lt low, Nat.div_eq_of_lt low]
  | continued byte tail high fits _ nonzero ih =>
    have low : byte % 128 + 128 = byte := by omega
    have digit : (byte % 128 + 128 * decode tail) % 128 = byte % 128 := by omega
    have quotient : (byte % 128 + 128 * decode tail) / 128 = decode tail := by omega
    simp [decode, encode, digit, quotient, Nat.ne_of_gt nonzero, low, ih]

theorem appendUleb128_canonical (initial : List Nat) (value : Nat) :
    Canonical ((appendUleb128 initial value).drop initial.length) := by
  simpa [appendUleb128] using encode_canonical value

theorem appendUleb128_unique (initial bytes : List Nat) (value : Nat)
    (valid : Canonical bytes) (represents : decode bytes = value) :
    appendUleb128 initial value = initial ++ bytes := by
  rw [← represents, appendUleb128, canonical_decode bytes valid]

theorem appendUleb128_roundtrip (initial : List Nat) (value : Nat) :
    decode ((appendUleb128 initial value).drop initial.length) = value := by
  simpa [appendUleb128] using decode_encode value

theorem appendUleb128_zero (initial : List Nat) :
    appendUleb128 initial 0 = initial ++ [0] := by
  rw [appendUleb128, encode]
  rfl

theorem appendUleb128_prefix (initial : List Nat) (value : Nat) :
    (appendUleb128 initial value).take initial.length = initial := by
  simp [appendUleb128]

end GoLean.Internal.Coverage.Uleb128
