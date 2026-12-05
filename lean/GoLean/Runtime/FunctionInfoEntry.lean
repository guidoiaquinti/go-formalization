import Init.Data.Nat.Div.Lemmas

namespace GoLean.Runtime.FunctionInfoEntry

/-- Contiguous native text uses word-sized addition. -/
def entry (width base offset : Nat) : Nat :=
  (base + offset) % 2 ^ width

theorem entry_without_wrap (width base offset : Nat) (fits : base + offset < 2 ^ width) :
    entry width base offset = base + offset :=
  Nat.mod_eq_of_lt fits

theorem entry_with_one_wrap (width base offset : Nat)
    (low : 2 ^ width ≤ base + offset) (high : base + offset < 2 ^ width + 2 ^ width) :
    entry width base offset = base + offset - 2 ^ width := by
  rw [entry, Nat.mod_eq_sub_mod low]
  exact Nat.mod_eq_of_lt (by omega)

end GoLean.Runtime.FunctionInfoEntry
