namespace GoLean.Path.Lazybuf

structure Buffer where
  source : List Nat
  storage : Option (List Nat)
  written : Nat

private def backing (buffer : Buffer) : List Nat :=
  buffer.storage.getD buffer.source

def index (buffer : Buffer) (i : Int) : Option Nat :=
  if i < 0 then none else (backing buffer)[i.toNat]?

def string (buffer : Buffer) : List Nat :=
  (backing buffer).take buffer.written

/-- The caller maintains written ≤ source.length and any materialized
storage has source.length bytes. The Boolean reports a bounds panic. -/
def append (buffer : Buffer) (byte : Nat) : Buffer × Bool :=
  if buffer.storage.isNone && buffer.source[buffer.written]? == some byte then
    ({ buffer with written := buffer.written + 1 }, false)
  else
    let storage := buffer.storage.getD (buffer.source.take buffer.written ++
      List.replicate (buffer.source.length - buffer.written) 0)
    if buffer.written ≥ storage.length then
      ({ buffer with storage := some storage }, true)
    else
      ({ buffer with storage := some (storage.set buffer.written byte),
                     written := buffer.written + 1 }, false)

theorem index_negative (buffer : Buffer) (i : Int) (negative : i < 0) :
    index buffer i = none := by simp [index, negative]

theorem string_empty (buffer : Buffer) (empty : buffer.written = 0) :
    string buffer = [] := by simp [string, empty]

theorem append_matching (source : List Nat) (written byte : Nat)
    (sameByte : source[written]? = some byte) :
    append ⟨source, none, written⟩ byte = (⟨source, none, written + 1⟩, false) := by
  simp [append, sameByte]

/-- Indexing tests the selected backing length, regardless of bytes written. -/
theorem index_spec (buffer : Buffer) (i : Int) :
    index buffer i =
      let bytes := match buffer.storage with
        | none => buffer.source
        | some storage => storage
      if 0 ≤ i ∧ i.toNat < bytes.length then (bytes.drop i.toNat).head? else none := by
  rcases buffer with ⟨source, storage, written⟩
  cases storage <;> by_cases negative : i < 0 <;>
    simp [index, backing, negative, Int.not_lt.mp, show i < 0 → ¬ 0 ≤ i by omega]

/-- Every visible byte comes from the same backing as index, and the output
has exactly the written length on states maintained by the caller. -/
theorem string_spec (buffer : Buffer) (valid : buffer.written ≤ (backing buffer).length) :
    (string buffer).length = buffer.written ∧
      ∀ i : Nat, (string buffer)[i]? =
        if i < buffer.written then index buffer (Int.ofNat i) else none := by
  constructor
  · simp [string, Nat.min_eq_left valid]
  · intro i
    have nonnegative : ¬ ((i : Int) < 0) := by omega
    simp [string, index, List.getElem?_take, nonnegative]

theorem append_spec (source : List Nat) (storage : Option (List Nat)) (written byte : Nat)
    (valid : written ≤ source.length)
    (sameLength : ∀ bytes, storage = some bytes → bytes.length = source.length) :
    append ⟨source, storage, written⟩ byte =
      if written = source.length then (⟨source, some (storage.getD source), written⟩, true)
      else
        match storage with
        | some bytes => (⟨source, some (bytes.take written ++ byte :: bytes.drop (written + 1)),
            written + 1⟩, false)
        | none =>
          if source[written]? = some byte then (⟨source, none, written + 1⟩, false)
          else (⟨source, some (source.take written ++ byte ::
              List.replicate (source.length - (written + 1)) 0), written + 1⟩, false) := by
  cases storage with
  | none =>
    by_cases full : written = source.length
    · simp [append, full]
    · have room : written < source.length := Nat.lt_of_le_of_ne valid full
      by_cases same : source[written]? = some byte
      · simp [append, full, same]
      · have takeLength : (source.take written).length = written := by
          simp [Nat.min_eq_left valid]
        have capacity :
            (source.take written ++ List.replicate (source.length - written) (0 : Nat)).length =
              source.length := by simp [takeLength]; omega
        simp [append, full, same, capacity, Nat.not_le_of_lt room]
        rw [List.set_eq_take_append_cons_drop, capacity, ite_eq_left room]
        have prefixBound : written ≤ (source.take written).length := by omega
        have dropPrefix : (source.take written).drop (written + 1) = [] :=
          List.drop_eq_nil_of_le (by omega)
        simp [List.take_append_of_le_length prefixBound, List.drop_append, takeLength,
          List.take_take, dropPrefix,
          show source.length - written - 1 =
            source.length - (written + 1) by omega]
  | some bytes =>
    have length := sameLength bytes rfl
    by_cases full : written = source.length
    · simp [append, full, length]
    · have room : written < bytes.length := by omega
      simp [append, full, Nat.not_le_of_lt room, List.set_eq_take_append_cons_drop, room]

end GoLean.Path.Lazybuf
