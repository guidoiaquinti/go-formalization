namespace GoLean.Encoding.Binary

private def decodeGroups (consumed : Nat) (value : BitVec 64) :
    List (BitVec 8) → BitVec 64 × Int
  | [] => (0, 0)
  | byte :: tail =>
      let next := consumed + 1
      let group := BitVec.ofNat 64 (byte.toNat % 128) <<< (7 * consumed)
      if consumed == 10 then (0, -(Int.ofNat next))
      else if byte.toNat < 128 then
        if consumed == 9 && byte.toNat > 1 then (0, -(Int.ofNat next))
        else (value ||| group, Int.ofNat next)
      else decodeGroups next (value ||| group) tail

def uvarint (input : List (BitVec 8)) : BitVec 64 × Int :=
  decodeGroups 0 0 input

/-- Little-endian accumulation of the seven-bit groups in a prefix. -/
def varintPayload (start : Nat) (initial : BitVec 64) (bytes : List (BitVec 8)) : BitVec 64 :=
  (bytes.foldl (fun (index, word) byte =>
    (index + 1, word ||| (BitVec.ofNat 64 (byte.toNat % 128) <<< (7 * index))))
    (start, initial)).2

private theorem decodeGroups_prefix (start : Nat) (initial : BitVec 64)
    (prefixBytes rest : List (BitVec 8)) (fits : start + prefixBytes.length ≤ 10)
    (continued : ∀ byte ∈ prefixBytes, 128 ≤ byte.toNat) :
    decodeGroups start initial (prefixBytes ++ rest) =
      decodeGroups (start + prefixBytes.length) (varintPayload start initial prefixBytes) rest := by
  induction prefixBytes generalizing start initial with
  | nil => simp [varintPayload]
  | cons byte tail ih =>
    have room : start ≠ 10 := by simp at fits; omega
    have high : ¬ byte.toNat < 128 := Nat.not_lt_of_ge (continued byte (by simp))
    have tailFits : start + 1 + tail.length ≤ 10 := by simp at fits; omega
    have tailContinued : ∀ next ∈ tail, 128 ≤ next.toNat := by
      intro next found
      exact continued next (by simp [found])
    simp only [List.cons_append, List.length_cons, decodeGroups, room, high,
      beq_iff_eq, ↓reduceIte, varintPayload, List.foldl_cons]
    rw [ih _ _ tailFits tailContinued]
    simp [varintPayload, show start + 1 + tail.length = start + (tail.length + 1) by omega]

/-- Add the last group at the byte position immediately after the prefix. -/
theorem varintPayload_snoc (prefixBytes : List (BitVec 8)) (byte : BitVec 8) :
    varintPayload 0 0 (prefixBytes ++ [byte]) =
      varintPayload 0 0 prefixBytes ||| (BitVec.ofNat 64 (byte.toNat % 128) <<< (7 * prefixBytes.length)) := by
  have advance (start : Nat) (value : BitVec 64) (xs : List (BitVec 8)) :
      (xs.foldl (fun (i, w) b =>
        (i + 1, w ||| (BitVec.ofNat 64 (b.toNat % 128) <<< (7 * i)))) (start, value)).1 =
        start + xs.length := by
    induction xs generalizing start value with
    | nil => simp
    | cons b tail ih => simp [ih] <;> omega
  simp [varintPayload, List.foldl_append, advance]

/-- A terminating byte contributes its payload unless it overflows the
tenth lane. Bytes after the terminator are ignored. -/
theorem uvarint_terminal (prefixBytes rest : List (BitVec 8)) (byte : BitVec 8)
    (fits : prefixBytes.length < 10)
    (continued : ∀ b ∈ prefixBytes, 128 ≤ b.toNat) (terminal : byte.toNat < 128) :
    uvarint (prefixBytes ++ byte :: rest) =
      if prefixBytes.length = 9 ∧ 1 < byte.toNat then
        (0, -(Int.ofNat (prefixBytes.length + 1)))
      else (varintPayload 0 0 (prefixBytes ++ [byte]), Int.ofNat (prefixBytes.length + 1)) := by
  rw [uvarint, decodeGroups_prefix 0 0 _ _ (by omega) continued]
  have room : prefixBytes.length ≠ 10 := by omega
  rw [varintPayload_snoc]
  simp [decodeGroups, room, terminal]

theorem uvarint_incomplete (prefixBytes : List (BitVec 8))
    (fits : prefixBytes.length ≤ 10) (continued : ∀ b ∈ prefixBytes, 128 ≤ b.toNat) :
    uvarint prefixBytes = (0, 0) := by
  have steps := decodeGroups_prefix 0 0 prefixBytes [] (by omega) continued
  simpa [uvarint, decodeGroups] using steps

theorem uvarint_extra (prefixBytes : List (BitVec 8)) (byte : BitVec 8) (rest : List (BitVec 8))
    (full : prefixBytes.length = 10) (continued : ∀ b ∈ prefixBytes, 128 ≤ b.toNat) :
    uvarint (prefixBytes ++ byte :: rest) = (0, -11) := by
  rw [uvarint, decodeGroups_prefix 0 0 _ _ (by omega) continued]
  simp [decodeGroups, full]

def varint (input : List (BitVec 8)) : Int × Int :=
  let (value, count) := uvarint input
  let magnitude := Int.ofNat (value.toNat / 2)
  (if value.toNat % 2 == 1 then -magnitude - 1 else magnitude, count)

theorem uvarint_empty : uvarint [] = (0, 0) := rfl

theorem uvarint_one (byte : BitVec 8) (terminal : byte.toNat < 128) :
    uvarint [byte] = (BitVec.ofNat 64 byte.toNat, 1) := by
  simp [uvarint, decodeGroups, terminal, Nat.mod_eq_of_lt terminal]

theorem uvarint_ten_continued :
    uvarint (List.replicate 10 128) = (0, 0) ∧
    uvarint (List.replicate 10 128 ++ [0]) = (0, -11) :=
  by decide

theorem varint_report (input : List (BitVec 8)) : (varint input).2 = (uvarint input).2 := rfl

theorem varint_value (input : List (BitVec 8)) :
    (varint input).1 =
      let value := (uvarint input).1.toNat
      let magnitude := Int.ofNat (value / 2)
      if value % 2 == 1 then -magnitude - 1 else magnitude :=
  rfl

end GoLean.Encoding.Binary
