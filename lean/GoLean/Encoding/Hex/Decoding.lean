namespace GoLean.Encoding.Hex

inductive DecodeStatus where
  | ok
  | length
  | shortBuffer
  | invalid (byte : Nat)
  deriving DecidableEq

structure Decoded where
  count : Nat
  dst : List Nat
  status : DecodeStatus
  deriving DecidableEq

/-- Classifies the byte entries of reverseHexTable in Go 1.27.0,
src/encoding/hex/hex.go:21–36. -/
private def nibble (b : Nat) : Option Nat :=
  if 48 ≤ b && b ≤ 57 then some (b - 48)
  else if 65 ≤ b && b ≤ 70 then some (b - 55)
  else if 97 ≤ b && b ≤ 102 then some (b - 87)
  else none

/-- Go 1.27.0, src/encoding/hex/hex.go:87–112. Each pair is
validated before indexing the destination, and the first error stops writes. -/
def decode (dst : List Nat) : List Nat → Decoded
  | [] => ⟨0, dst, .ok⟩
  | [p] => ⟨0, dst, if (nibble p).isSome then .length else .invalid p⟩
  | p :: q :: rest =>
    match nibble p with
    | none => ⟨0, dst, .invalid p⟩
    | some a =>
      match nibble q with
      | none => ⟨0, dst, .invalid q⟩
      | some b =>
        match dst with
        | [] => ⟨0, [], .shortBuffer⟩
        | _ :: tail =>
          let next := decode tail rest
          ⟨next.count + 1, (a * 16 + b) :: next.dst, next.status⟩

/-- Go 1.27.0, src/encoding/hex/hex.go:118–123. Abstracts the
allocation to a reuse decision and the available suffix to enough slots. -/
def appendDecode (dst src : List Nat) (capacity : Nat) : Bool × List Nat × DecodeStatus :=
  let slots := src.length / 2
  let next := decode (List.replicate slots 0) src
  (decide (dst.length + slots ≤ capacity), dst ++ next.dst.take next.count, next.status)

/-- Go 1.27.0, src/encoding/hex/hex.go:138–142. The returned
slice has the successfully written prefix and full decoded-length capacity. -/
def decodeString (src : List Nat) : List Nat × Nat × DecodeStatus :=
  let slots := src.length / 2
  let next := decode (List.replicate slots 0) src
  (next.dst.take next.count, slots, next.status)

/-- Go 1.27.0, src/encoding/hex/hex.go:255–260. -/
def toChar (b : Nat) : Nat := if b < 32 || b > 126 then 46 else b

/-- The maximal decoded prefix and its source error, computed without a
destination. A malformed complete pair reports its first invalid digit;
a lone digit reports odd length only when it is valid. -/
private def decodedPrefix : List Nat → List Nat × DecodeStatus
  | [] => ([], .ok)
  | [p] => ([], if (nibble p).isSome then .length else .invalid p)
  | p :: q :: rest =>
    match nibble p, nibble q with
    | none, _ => ([], .invalid p)
    | some _, none => ([], .invalid q)
    | some a, some b =>
      let (bytes, status) := decodedPrefix rest
      ((a * 16 + b) :: bytes, status)

private theorem decodedPrefix_bound (src : List Nat) :
    (decodedPrefix src).1.length ≤ src.length / 2 := by
  match src with
  | [] => simp [decodedPrefix]
  | [p] => simp [decodedPrefix]
  | p :: q :: rest =>
    cases high : nibble p with
    | none => simp [decodedPrefix, high]
    | some a =>
      cases low : nibble q with
      | none => simp [decodedPrefix, high, low]
      | some b =>
        have bound := decodedPrefix_bound rest
        simp [decodedPrefix, high, low] at *
        omega
termination_by src.length

/-- Writes exactly the valid source prefix that fits. The first valid pair
outside the destination wins over any later source error, while an invalid
pair immediately after the final write still reports its invalid digit. -/
theorem decode_spec (dst src : List Nat) :
    let (bytes, status) := decodedPrefix src
    decode dst src =
      ⟨min bytes.length dst.length, bytes.take dst.length ++ dst.drop bytes.length,
        if dst.length < bytes.length then .shortBuffer else status⟩ := by
  match src with
  | [] => simp [decode, decodedPrefix]
  | [p] => simp [decode, decodedPrefix]
  | p :: q :: rest =>
    cases high : nibble p with
    | none => simp [decode, decodedPrefix, high]
    | some a =>
      cases low : nibble q with
      | none => simp [decode, decodedPrefix, high, low]
      | some b =>
        cases dst with
        | nil => simp [decode, decodedPrefix, high, low]
        | cons old tail =>
          have ih := decode_spec tail rest
          rcases hPrefix : decodedPrefix rest with ⟨bytes, status⟩
          simp [hPrefix] at ih
          simp [decode, decodedPrefix, high, low, hPrefix, ih, Nat.succ_min_succ]
termination_by src.length

private theorem decode_full (src : List Nat) :
    let slots := src.length / 2
    let next := decode (List.replicate slots 0) src
    (next.dst.take next.count, next.status) = decodedPrefix src := by
  have bound := decodedPrefix_bound src
  rcases hPrefix : decodedPrefix src with ⟨bytes, status⟩
  simp [hPrefix] at bound
  dsimp only
  rw [decode_spec]
  simp [hPrefix, Nat.min_eq_left bound, Nat.not_lt_of_ge bound,
    List.take_of_length_le bound]

theorem appendDecode_spec (dst src : List Nat) (capacity : Nat) :
    let (bytes, status) := decodedPrefix src
    appendDecode dst src capacity =
      (decide (dst.length + src.length / 2 ≤ capacity), dst ++ bytes, status) := by
  have full := decode_full src
  rcases hPrefix : decodedPrefix src with ⟨bytes, status⟩
  simp [hPrefix] at full
  simp [appendDecode, full.1, full.2]

theorem decodeString_spec (src : List Nat) :
    let (bytes, status) := decodedPrefix src
    decodeString src = (bytes, src.length / 2, status) := by
  have full := decode_full src
  rcases hPrefix : decodedPrefix src with ⟨bytes, status⟩
  simp [hPrefix] at full
  simp [decodeString, full.1, full.2]

theorem decode_validPair (p q a b old : Nat) (dst src : List Nat)
    (high : nibble p = some a) (low : nibble q = some b) :
    decode (old :: dst) (p :: q :: src) =
      let next := decode dst src
      ⟨next.count + 1, (a * 16 + b) :: next.dst, next.status⟩ := by
  simp [decode, high, low]

theorem decode_invalidHigh (p q : Nat) (dst src : List Nat) (bad : nibble p = none) :
    decode dst (p :: q :: src) = ⟨0, dst, .invalid p⟩ := by
  simp [decode, bad]

theorem decode_invalidLow (p q a : Nat) (dst src : List Nat)
    (high : nibble p = some a) (bad : nibble q = none) :
    decode dst (p :: q :: src) = ⟨0, dst, .invalid q⟩ := by
  simp [decode, high, bad]

theorem decode_oddInvalid (p : Nat) (dst : List Nat) (bad : nibble p = none) :
    decode dst [p] = ⟨0, dst, .invalid p⟩ := by
  simp [decode, bad]

theorem appendDecode_growsBeforeError (dst : List Nat) (capacity : Nat) :
    appendDecode dst [255, 48] capacity =
      (decide (dst.length + 1 ≤ capacity), dst, .invalid 255) := by
  simp [appendDecode, decode, nibble]

theorem appendDecode_retainsPartial (dst : List Nat) (capacity : Nat) :
    appendDecode dst [48, 65, 255, 48] capacity =
      (decide (dst.length + 2 ≤ capacity), dst ++ [10], .invalid 255) := by
  simp [appendDecode, decode, nibble]

theorem decodeString_retainsPartial :
    decodeString [48, 65, 255, 48] = ([10], 2, .invalid 255) := rfl

theorem decodeString_oddPreservesCapacity :
    decodeString [70, 102, 48] = ([255], 1, .length) := rfl

theorem toChar_printable (b : Nat) (low : 32 ≤ b) (high : b ≤ 126) :
    toChar b = b := by
  simp [toChar, Nat.not_lt_of_ge low, Nat.not_lt_of_ge high]

theorem toChar_outside (b : Nat) (outside : b < 32 ∨ 126 < b) :
    toChar b = 46 := by
  rcases outside with low | high <;> simp [toChar, *]

end GoLean.Encoding.Hex
