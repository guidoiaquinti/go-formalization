import Init.Data.BitVec.Lemmas
import GoLean.Encoding.Binary.ReflectSize

namespace GoLean.Encoding.Binary

private def skipSize (layout : Layout) : Int :=
  ((dataSize layout).map Int.ofNat).getD (-1)

def decoderSkip (width : Nat) (layout : Layout) (offset : Int) : Int :=
  (BitVec.ofInt width (offset + skipSize layout)).toInt

def encoderSkip (width : Nat) (layout : Layout) (offset : Int) (cells : List (BitVec 8)) :
    Option (Int × List (BitVec 8)) :=
  let next := decoderSkip width layout offset
  if offset < 0 ∨ next < offset ∨ cells.length < next.toNat then none
  else some (next, cells.take offset.toNat ++
    List.replicate (next.toNat - offset.toNat) 0 ++ cells.drop next.toNat)

theorem decoderSkip_unsupported (width : Nat) (offset : Int) :
    decoderSkip width .unsupported offset = (BitVec.ofInt width (offset - 1)).toInt :=
  rfl

theorem encoderSkip_bounds (width : Nat) (layout : Layout) (offset : Int)
    (cells : List (BitVec 8))
    (invalid : offset < 0 ∨ decoderSkip width layout offset < offset ∨
      cells.length < (decoderSkip width layout offset).toNat) :
    encoderSkip width layout offset cells = none := by
  simp only [encoderSkip, invalid, ite_true]

/-- Decoder skips wrap as signed native words, independently of any buffer. -/
theorem decoderSkip_spec (width : Nat) (layout : Layout) (offset : Int) :
    decoderSkip width layout offset =
      (offset + ((dataSize layout).map Int.ofNat).getD (-1)).bmod (2 ^ width) := by
  simp [decoderSkip, skipSize]

/-- A valid skip clears exactly the interval between the old and wrapped
new cursors. The original backing supplies the capacity and the retained
prefix and tail. An absent result is the pre-clear bounds failure. -/
theorem encoderSkip_spec (width : Nat) (layout : Layout) (offset : Int)
    (cells : List (BitVec 8)) :
    encoderSkip width layout offset cells =
      let next := (offset + ((dataSize layout).map Int.ofNat).getD (-1)).bmod (2 ^ width)
      if 0 ≤ offset ∧ offset ≤ next ∧ next.toNat ≤ cells.length then
        some (next, cells.take offset.toNat ++
          List.replicate (next.toNat - offset.toNat) 0 ++ cells.drop next.toNat)
      else none := by
  dsimp only [encoderSkip]
  simp only [decoderSkip_spec]
  let next := (offset + ((dataSize layout).map Int.ofNat).getD (-1)).bmod (2 ^ width)
  let result := some (next, cells.take offset.toNat ++
    List.replicate (next.toNat - offset.toNat) 0 ++ cells.drop next.toNat)
  change (if offset < 0 ∨ next < offset ∨ cells.length < next.toNat then none else result) =
    (if 0 ≤ offset ∧ offset ≤ next ∧ next.toNat ≤ cells.length then result else none)
  by_cases valid : 0 ≤ offset ∧ offset ≤ next ∧ next.toNat ≤ cells.length
  · have notInvalid : ¬ (offset < 0 ∨ next < offset ∨ cells.length < next.toNat) := by omega
    rw [ite_eq_right notInvalid, ite_eq_left valid]
  · have invalid : offset < 0 ∨ next < offset ∨ cells.length < next.toNat := by omega
    rw [ite_eq_left invalid, ite_eq_right valid]

end GoLean.Encoding.Binary
