import Init.Data.Nat.Div.Lemmas

namespace GoLean.Runtime.PCValueCacheKey

/-- Cache bucket for a PC and native pointer size in bytes. -/
def key (pointerBytes pc : Nat) : Nat :=
  (pc / pointerBytes) % 2

theorem key_of_block (pointerBytes block offset : Nat) (within : offset < pointerBytes) :
    key pointerBytes (pointerBytes * block + offset) = block % 2 := by
  have positive : 0 < pointerBytes := Nat.zero_lt_of_lt within
  rw [key, Nat.mul_add_div positive, Nat.div_eq_of_lt within, Nat.add_zero]

theorem key_lt_two (pointerBytes pc : Nat) : key pointerBytes pc < 2 :=
  Nat.mod_lt _ (by decide)

end GoLean.Runtime.PCValueCacheKey
