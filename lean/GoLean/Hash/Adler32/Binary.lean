import GoLean.Hash.Adler32.State
import Init.Data.UInt.Lemmas

namespace GoLean.Hash.Adler32

private def magic : List UInt8 := [97, 100, 108, 1]

private def wordBytes (word : UInt32) : List UInt8 :=
  [(word >>> 24).toUInt8, (word >>> 16).toUInt8, (word >>> 8).toUInt8, word.toUInt8]

private def readWord (b : List UInt8) : UInt32 :=
  match b with
  | [a, b, c, d] => (a.toUInt32 <<< 24) ||| (b.toUInt32 <<< 16) ||| (c.toUInt32 <<< 8) ||| d.toUInt32
  | _ => 0

/-- An append result projects its bytes, the original backing array, and whether
the returned slice shares that storage. None is a receiver panic. -/
structure SliceResult where
  bytes : Option (List UInt8)
  backing : List UInt8
  reused : Bool

private def appendStage (len : Nat) (backing bytes : List UInt8) : List UInt8 :=
  backing.take len ++ bytes ++ backing.drop (len + bytes.length)

/-- Go 1.27.0, src/hash/adler32/adler32.go:60–64. The header append may write
to the original array even if the word append must allocate or panics. -/
def appendBinary (state : Digest) (len : Nat) (backing : List UInt8) : SliceResult :=
  let hasMagicRoom := len + 4 ≤ backing.length
  let afterMagic := if hasMagicRoom then appendStage len backing magic else backing
  let bytes := backing.take len ++ magic
  match state with
  | none => ⟨none, afterMagic, false⟩
  | some word =>
    let reuse := len + 8 ≤ backing.length
    let final := if reuse then appendStage (len + 4) afterMagic (wordBytes word) else afterMagic
    ⟨some (bytes ++ wordBytes word), final, reuse⟩

/-- Go allocates a fresh eight-byte backing store and delegates to AppendBinary. -/
def marshalBinary (state : Digest) : Option (List UInt8) :=
  (appendBinary state 0 (List.replicate 8 0)).bytes

inductive StateError where
  | identifier
  | length
  | panic

/-- Header validation precedes length validation and the receiver write. -/
def unmarshalBinary (state : Digest) (bytes : List UInt8) : Except StateError UInt32 :=
  if bytes.take 4 != magic then .error .identifier
  else if bytes.length != 8 then .error .length
  else if state.isNone then .error .panic
  else .ok (readWord (bytes.drop 4))

/-- The state is loaded before any append to the caller's backing array. -/
def sum (state : Digest) (len : Nat) (backing : List UInt8) : SliceResult :=
  match state with
  | none => ⟨none, backing, false⟩
  | some word =>
    let bytes := wordBytes word
    let reuse := len + 4 ≤ backing.length
    ⟨some (backing.take len ++ bytes),
      if reuse then appendStage len backing bytes else backing, reuse⟩

/-- The state store contains the words of the live digest objects. An
allocation appends a slot, so its identity differs from every existing slot. -/
private def allocate (store : List UInt32) (value : UInt32) : Nat × List UInt32 :=
  (store.length, store ++ [value])

def clone (store : List UInt32) (source : Option Nat) : Option (Nat × List UInt32) :=
  source.bind fun location => store[location]?.map (allocate store)

def new (store : List UInt32) : Nat × List UInt32 :=
  (reset (some 0)).elim (allocate store 0) (allocate store)

/-- Four base-256 digits, from most significant to least significant. -/
private def bigEndian (word : UInt32) : List UInt8 :=
  [UInt8.ofNat (word.toNat / 16777216), UInt8.ofNat (word.toNat / 65536),
    UInt8.ofNat (word.toNat / 256), UInt8.ofNat word.toNat]

private theorem wordBytes_bigEndian (word : UInt32) :
    wordBytes word = bigEndian word := by
  simp [wordBytes, bigEndian, ← UInt8.toNat_inj, Nat.shiftRight_eq_div_pow]

theorem appendBinary_nil_layout (len : Nat) (backing : List UInt8) :
    appendBinary none len backing =
      ⟨none, if len + 4 ≤ backing.length then
        backing.take len ++ [97, 100, 108, 1] ++ backing.drop (len + 4)
      else backing, false⟩ := rfl

theorem appendBinary_layout (word : UInt32) (len : Nat) (backing : List UInt8) :
    appendBinary (some word) len backing =
      ⟨some (backing.take len ++ [97, 100, 108, 1] ++ bigEndian word),
        if len + 8 ≤ backing.length then
          backing.take len ++ [97, 100, 108, 1] ++ bigEndian word ++ backing.drop (len + 8)
        else if len + 4 ≤ backing.length then
          backing.take len ++ [97, 100, 108, 1] ++ backing.drop (len + 4)
        else backing,
        decide (len + 8 ≤ backing.length)⟩ := by
  by_cases full : len + 8 ≤ backing.length
  · have header : len + 4 ≤ backing.length := by omega
    have prefixFits : len ≤ backing.length := by omega
    have skipHeader : len + 4 + 4 - len = 8 := by omega
    simp [appendBinary, appendStage, magic, wordBytes_bigEndian, full, header,
      List.take_append, List.drop_append, Nat.min_eq_left prefixFits,
      List.take_take, bigEndian, skipHeader, List.drop_drop, List.append_assoc]
    omega
  · simp [appendBinary, appendStage, magic, wordBytes_bigEndian, full]

theorem marshalBinary_layout (word : UInt32) :
    marshalBinary (some word) = some ([97, 100, 108, 1] ++ bigEndian word) := by
  simp [marshalBinary, appendBinary_layout]

theorem sum_layout (word : UInt32) (len : Nat) (backing : List UInt8) :
    sum (some word) len backing =
      ⟨some (backing.take len ++ bigEndian word),
        if len + 4 ≤ backing.length then
          backing.take len ++ bigEndian word ++ backing.drop (len + 4)
        else backing,
        decide (len + 4 ≤ backing.length)⟩ := by
  simp [sum, appendStage, wordBytes_bigEndian, bigEndian]

theorem appendBinary_headerBeforePanic (len : Nat) (backing : List UInt8)
    (room : len + 4 ≤ backing.length) :
    (appendBinary none len backing).bytes = none ∧
    (appendBinary none len backing).backing =
      backing.take len ++ [97, 100, 108, 1] ++ backing.drop (len + 4) := by
  simp [appendBinary, appendStage, magic, room]

theorem appendBinary_exactFit (word : UInt32) (len : Nat) (backing : List UInt8)
    (exact : backing.length = len + 8) :
    (appendBinary (some word) len backing).reused = true := by
  simp [appendBinary, exact]

theorem marshalBinary_wireOrder :
    marshalBinary (some 0x80ff001a) = some [97, 100, 108, 1, 128, 255, 0, 26] := by
  decide

theorem marshalBinary_nil : marshalBinary none = none := rfl

theorem unmarshalBinary_wrongIdentifier (state : Digest) (frame : List UInt8)
    (invalid : frame.take 4 ≠ [97, 100, 108, 1]) :
    unmarshalBinary state frame = .error .identifier := by
  simp [unmarshalBinary, magic, invalid]

theorem unmarshalBinary_wrongSize (state : Digest) (frame : List UInt8)
    (header : frame.take 4 = [97, 100, 108, 1]) (invalid : frame.length ≠ 8) :
    unmarshalBinary state frame = .error .length := by
  simp [unmarshalBinary, magic, header, invalid]

theorem unmarshalBinary_validNil (a b c d : UInt8) :
    unmarshalBinary none [97, 100, 108, 1, a, b, c, d] = .error .panic := rfl

theorem unmarshalBinary_bigEndian (old : UInt32) (a b c d : UInt8) :
    unmarshalBinary (some old) [97, 100, 108, 1, a, b, c, d] =
      .ok ((a.toUInt32 <<< 24) ||| (b.toUInt32 <<< 16) ||| (c.toUInt32 <<< 8) ||| d.toUInt32) := rfl

theorem sum_nil (len : Nat) (backing : List UInt8) :
    (sum none len backing).bytes = none ∧ (sum none len backing).backing = backing :=
  ⟨rfl, rfl⟩

theorem sum_bigEndian (len : Nat) (backing : List UInt8) :
    (sum (some 0x80ff001a) len backing).bytes = some (backing.take len ++ [128, 255, 0, 26]) :=
  rfl

theorem clone_nil (store : List UInt32) : clone store none = none := rfl

theorem clone_layout (store : List UInt32) (location : Nat) (word : UInt32)
    (read : store[location]? = some word) :
    clone store (some location) = some (store.length, store ++ [word]) := by
  simp [clone, allocate, read]

theorem clone_independent (store : List UInt32) (location : Nat) (word replacement : UInt32)
    (read : store[location]? = some word) :
    ∃ identity final, clone store (some location) = some (identity, final) ∧
      identity ≠ location ∧ final[identity]? = some word ∧
      (final.set identity replacement)[location]? = some word := by
  have within : location < store.length := by
    by_cases inside : location < store.length
    · exact inside
    · rw [List.getElem?_eq_none (by omega)] at read
      contradiction
  refine ⟨store.length, store ++ [word], clone_layout store location word read, by omega, ?_, ?_⟩
  · simp
  · rw [List.getElem?_set_ne (by omega), List.getElem?_append_left within, read]

theorem new_initial (store : List UInt32) : new store = (store.length, store ++ [1]) := rfl

theorem new_independent (store : List UInt32) (replacement : UInt32) :
    let (first, withFirst) := new store
    let (second, withBoth) := new withFirst
    first ≠ second ∧ withBoth[first]? = some 1 ∧ withBoth[second]? = some 1 ∧
      (withBoth.set first replacement)[second]? = some 1 := by
  simp only [new_initial, List.length_append, List.length_cons, List.length_nil, Nat.zero_add]
  have firstIn : store.length < (store ++ [1] : List UInt32).length := by simp
  have secondAt : (store ++ [1] ++ [1] : List UInt32)[store.length + 1]? = some 1 := by
    rw [List.getElem?_append_right (by simp)]
    simp
  refine ⟨by omega, ?_, secondAt, ?_⟩
  · rw [List.getElem?_append_left firstIn, List.getElem?_append_right (by simp)]
    simp
  · rw [List.getElem?_set_ne (by omega), secondAt]

end GoLean.Hash.Adler32
