namespace GoLean.Go.Types.TypeParamsByIdLen

/-- Only logical slot occupancy matters to the length operation. The
    projection keeps capacity and nil/nonnull pointer identities separate. -/
structure Slice where
  slots : List (Option Nat)
  capacity : Nat

def len (s : Slice) : Nat := s.slots.length

theorem counts_every_slot (slots : List (Option Nat)) (capacity : Nat) :
    len ⟨slots, capacity⟩ = slots.length := rfl

theorem append_one (slots : List (Option Nat)) (slot : Option Nat) (capacity : Nat) :
    len ⟨slots ++ [slot], capacity⟩ = len ⟨slots, capacity⟩ + 1 := by
  simp [len]

end GoLean.Go.Types.TypeParamsByIdLen
