import Init.Data.BitVec.Lemmas

namespace GoLean.Go.Types.NamedStateHas

/-- State is the single uint32 snapshot read by the method. -/
def stateHas (state mask : BitVec 32) : Bool :=
  state &&& mask != 0

theorem shared_bit (state mask : BitVec 32) :
    stateHas state mask = true ↔
      ∃ bit : Nat, state.getLsbD bit = true ∧ mask.getLsbD bit = true := by
  classical
  by_cases common : ∃ bit : Nat, state.getLsbD bit = true ∧ mask.getLsbD bit = true
  · rcases common with ⟨bit, hs, hm⟩
    have nonzero : state &&& mask ≠ 0 := by
      intro equal
      have impossible := congrArg (fun word : BitVec 32 => word.getLsbD bit) equal
      simp [hs, hm] at impossible
    simpa [stateHas, show ∃ bit : Nat,
      state.getLsbD bit = true ∧ mask.getLsbD bit = true from ⟨bit, hs, hm⟩] using nonzero
  · have zero : state &&& mask = 0 := by
      apply BitVec.eq_of_getLsbD_eq
      intro bit _
      cases hs : state.getLsbD bit <;> cases hm : mask.getLsbD bit
      all_goals simp [hs, hm]
      exact False.elim (common ⟨bit, hs, hm⟩)
    simp [stateHas, zero, common]

theorem zero_mask (state : BitVec 32) : stateHas state 0 = false := by
  simp [stateHas]

end GoLean.Go.Types.NamedStateHas
