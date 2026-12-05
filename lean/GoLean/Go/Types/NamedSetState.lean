import Init.Data.BitVec.Lemmas

namespace GoLean.Go.Types.NamedSetState

/-- State is the single uint32 word updated by the pinned atomic OR. -/
def setState (state mask : BitVec 32) : BitVec 32 :=
  state ||| mask

theorem bit_update (state mask : BitVec 32) (bit : Nat) :
    (setState state mask).getLsbD bit =
      if mask.getLsbD bit then true else state.getLsbD bit := by
  cases h : mask.getLsbD bit <;> simp [setState, h]

theorem zero_mask (state : BitVec 32) : setState state 0 = state := by
  simp [setState]

end GoLean.Go.Types.NamedSetState
