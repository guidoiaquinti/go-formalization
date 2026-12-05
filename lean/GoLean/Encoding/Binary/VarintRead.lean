import GoLean.Encoding.Binary.VarintDecode

namespace GoLean.Encoding.Binary

inductive ReaderError where
  | eof
  | unexpectedEOF
  | overflow
  | other
  deriving DecidableEq, Repr

structure VarintReadResult (α : Type) where
  value : α
  error : Option ReaderError
  calls : Nat
  deriving DecidableEq, Repr

private def readGroups (onEnd : ReaderError) (consumed : Nat) (value : BitVec 64) :
    List (BitVec 8) → VarintReadResult (BitVec 64)
  | [] =>
    let err := if consumed > 0 && onEnd == .eof then ReaderError.unexpectedEOF else onEnd
    ⟨value, some err, consumed + 1⟩
  | byte :: tail =>
    let calls := consumed + 1
    let group := BitVec.ofNat 64 (byte.toNat % 128) <<< (7 * consumed)
    let combined := value ||| group
    if byte.toNat < 128 then
      if consumed == 9 && byte.toNat > 1 then ⟨value, some .overflow, calls⟩
      else ⟨combined, none, calls⟩
    else if calls == 10 then ⟨combined, some .overflow, calls⟩
    else readGroups onEnd calls combined tail

def readUvarint (bytes : List (BitVec 8)) (onEnd : ReaderError) : VarintReadResult (BitVec 64) :=
  readGroups onEnd 0 0 bytes

private theorem readGroups_prefix (onEnd : ReaderError) (start : Nat)
    (initial : BitVec 64) (prefixBytes rest : List (BitVec 8)) (fits : start + prefixBytes.length ≤ 9)
    (continued : ∀ b ∈ prefixBytes, 128 ≤ b.toNat) :
    readGroups onEnd start initial (prefixBytes ++ rest) =
      readGroups onEnd (start + prefixBytes.length) (varintPayload start initial prefixBytes) rest := by
  induction prefixBytes generalizing start initial with
  | nil => simp [varintPayload]
  | cons byte tail ih =>
    have room : start + 1 ≠ 10 := by simp at fits; omega
    have high : ¬ byte.toNat < 128 := Nat.not_lt_of_ge (continued byte (by simp))
    have tailFits : start + 1 + tail.length ≤ 9 := by simp at fits; omega
    have tailContinued : ∀ next ∈ tail, 128 ≤ next.toNat := by
      intro next found
      exact continued next (by simp [found])
    simp only [List.cons_append, List.length_cons, readGroups, room, high,
      beq_iff_eq, ↓reduceIte, varintPayload, List.foldl_cons]
    rw [ih _ _ tailFits tailContinued]
    simp [varintPayload, show start + 1 + tail.length = start + (tail.length + 1) by omega]

/-- A source error preserves the whole accumulated prefix. Only EOF
after a successful byte is changed to unexpected EOF. -/
theorem readUvarint_source (prefixBytes : List (BitVec 8)) (onEnd : ReaderError)
    (fits : prefixBytes.length ≤ 9) (continued : ∀ b ∈ prefixBytes, 128 ≤ b.toNat) :
    readUvarint prefixBytes onEnd =
      ⟨varintPayload 0 0 prefixBytes,
        some (if prefixBytes.length > 0 ∧ onEnd = .eof then .unexpectedEOF else onEnd),
        prefixBytes.length + 1⟩ := by
  have steps := readGroups_prefix onEnd 0 0 prefixBytes [] (by omega) continued
  simpa [readUvarint, readGroups] using steps

/-- A terminating byte contributes its payload unless it overflows the
tenth lane, in which case the already collected prefix is returned. -/
theorem readUvarint_terminal (prefixBytes rest : List (BitVec 8)) (byte : BitVec 8)
    (onEnd : ReaderError) (fits : prefixBytes.length ≤ 9)
    (continued : ∀ b ∈ prefixBytes, 128 ≤ b.toNat) (terminal : byte.toNat < 128) :
    readUvarint (prefixBytes ++ byte :: rest) onEnd =
      if prefixBytes.length = 9 ∧ 1 < byte.toNat then
        ⟨varintPayload 0 0 prefixBytes, some .overflow, prefixBytes.length + 1⟩
      else ⟨varintPayload 0 0 (prefixBytes ++ [byte]), none, prefixBytes.length + 1⟩ := by
  rw [readUvarint, readGroups_prefix onEnd 0 0 _ _ (by omega) continued, varintPayload_snoc]
  simp [readGroups, terminal]

/-- A continued tenth byte is taken into the 64-bit accumulator, and
overflow is reported without asking the reader for another byte. -/
theorem readUvarint_limit (prefixBytes rest : List (BitVec 8)) (byte : BitVec 8)
    (onEnd : ReaderError) (full : prefixBytes.length = 9)
    (continued : ∀ b ∈ prefixBytes, 128 ≤ b.toNat) (high : 128 ≤ byte.toNat) :
    readUvarint (prefixBytes ++ byte :: rest) onEnd =
      ⟨varintPayload 0 0 (prefixBytes ++ [byte]), some .overflow, 10⟩ := by
  rw [readUvarint, readGroups_prefix onEnd 0 0 _ _ (by omega) continued, varintPayload_snoc]
  simp [readGroups, full, Nat.not_lt_of_ge high]

def readVarint (bytes : List (BitVec 8)) (onEnd : ReaderError) : VarintReadResult Int :=
  let result := readUvarint bytes onEnd
  let magnitude := Int.ofNat (result.value.toNat / 2)
  let value := if result.value.toNat % 2 == 0 then magnitude else -magnitude - 1
  ⟨value, result.error, result.calls⟩

theorem readUvarint_empty (err : ReaderError) :
    readUvarint [] err = ⟨0, some err, 1⟩ := rfl

theorem readUvarint_eof_after_continuation :
    readUvarint [129] .eof = ⟨1, some .unexpectedEOF, 2⟩ := by decide

theorem readUvarint_tenth_continuation :
    readUvarint (List.replicate 9 128 ++ [129, 0]) .eof =
      ⟨BitVec.ofNat 64 (2^63), some .overflow, 10⟩ := by decide

theorem readVarint_status (bytes : List (BitVec 8)) (err : ReaderError) :
    ((readVarint bytes err).error, (readVarint bytes err).calls) =
      ((readUvarint bytes err).error, (readUvarint bytes err).calls) := rfl

theorem readVarint_partial :
    readVarint [129] .unexpectedEOF = ⟨-1, some .unexpectedEOF, 2⟩ := by decide

/-- Signed conversion applies even when the delegated read returns a
partial word with an error. It never requests another byte. -/
theorem readVarint_spec (bytes : List (BitVec 8)) (onEnd : ReaderError)
    (word : BitVec 64) (err : Option ReaderError) (calls : Nat)
    (read : readUvarint bytes onEnd = ⟨word, err, calls⟩) :
    readVarint bytes onEnd =
      ⟨if word.toNat % 2 = 1 then -Int.ofNat ((word.toNat + 1) / 2)
        else Int.ofNat (word.toNat / 2), err, calls⟩ := by
  unfold readVarint
  rw [read]
  by_cases even : word.toNat % 2 = 0
  · simp [even]
  · have odd : word.toNat % 2 = 1 := by omega
    simp [odd]
    omega

end GoLean.Encoding.Binary
