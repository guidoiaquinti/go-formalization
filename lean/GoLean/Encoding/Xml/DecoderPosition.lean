import Init.Data.BitVec.Lemmas

namespace GoLean.Encoding.Xml

structure SavedBytes where
  length : Nat
  consumed : Nat

structure PositionState (w : Nat) where
  offset : BitVec 64
  lineStart : BitVec 64
  line : BitVec w
  nextByte : BitVec w
  saved : Option SavedBytes

/-- xml.go:938–943. A missing result represents nil-receiver panic. -/
def decoderInputOffset {w : Nat} (d : Option (PositionState w)) : Option (BitVec 64) :=
  d.map (fun state => state.offset)

/-- xml.go:945–950. Subtract as int64, convert to native int,
    then add the one-based column adjustment. -/
def decoderInputPos {w : Nat} (d : Option (PositionState w)) : Option (BitVec w × BitVec w) :=
  d.map (fun state => (state.line, (state.offset - state.lineStart).setWidth w + 1))

/-- xml.go:952–960 and bytes/buffer.go:96–97. A nonnil buffer's Len
    is the unread suffix length. The nil receiver or buffer panics. -/
def decoderSavedOffset {w : Nat} (d : Option (PositionState w)) : Option (BitVec w) := do
  let state ← d
  let buffer ← state.saved
  let unread := BitVec.ofNat w buffer.length - BitVec.ofNat w buffer.consumed
  return if 0 ≤ state.nextByte.toInt then unread - 1 else unread

theorem decoderInputOffset_spec {w : Nat} (d : PositionState w) :
    decoderInputOffset (some d) = some d.offset ∧
    decoderInputOffset (w := w) none = none := ⟨rfl, rfl⟩

private theorem nativeColumn {w : Nat} (width : w ≤ 64) (offset lineStart : BitVec 64) :
    (offset - lineStart).setWidth w + 1 =
      offset.setWidth w + 1 - lineStart.setWidth w := by
  apply BitVec.eq_sub_iff_add_eq.mpr
  rw [BitVec.add_assoc, BitVec.add_comm (1 : BitVec w), ← BitVec.add_assoc,
    ← BitVec.setWidth_add _ _ width, BitVec.sub_add_cancel]

theorem decoderInputPos_spec {w : Nat} (width : w ≤ 64) (d : PositionState w) :
    decoderInputPos (some d) =
      some (d.line, d.offset.setWidth w + 1 - d.lineStart.setWidth w) ∧
    decoderInputPos (w := w) none = none :=
  ⟨congrArg (fun column => some (d.line, column)) (nativeColumn width d.offset d.lineStart), rfl⟩

theorem decoderSavedOffset_spec {w : Nat} (d : PositionState w) (buffer : SavedBytes)
    (present : d.saved = some buffer) (valid : buffer.consumed ≤ buffer.length) :
    decoderSavedOffset (some d) =
      some (BitVec.ofNat w (buffer.length - buffer.consumed) -
        if d.nextByte.toInt < 0 then 0 else 1) := by
  have unread : BitVec.ofNat w buffer.length - BitVec.ofNat w buffer.consumed =
      BitVec.ofNat w (buffer.length - buffer.consumed) := by
    have lengths := congrArg (BitVec.ofNat w) (Nat.sub_add_cancel valid)
    rw [BitVec.ofNat_add] at lengths
    rw [← lengths]
    exact BitVec.add_sub_cancel _ _
  by_cases negative : d.nextByte.toInt < 0
  · simp [decoderSavedOffset, present, unread, negative, show ¬ 0 ≤ d.nextByte.toInt by omega]
  · simp [decoderSavedOffset, present, unread, negative, show 0 ≤ d.nextByte.toInt by omega]

theorem decoderSavedOffset_panics {w : Nat} (d : PositionState w) (empty : d.saved = none) :
    decoderSavedOffset (some d) = none ∧ decoderSavedOffset (w := w) none = none := by
  simp [decoderSavedOffset, empty]

end GoLean.Encoding.Xml
