namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:83–84 and src/runtime/rand.go:204–210.
The supplied word is the low uint32 of the runtime draw. For uint32
operands, the full product fits in uint64. -/
def runtimeRandn (word bound : Nat) : Nat :=
  word * bound / 2^32

theorem runtimeRandn_zero (word : Nat) : runtimeRandn word 0 = 0 := by
  simp [runtimeRandn]

theorem runtimeRandn_bounded (word bound : Nat) (fits : word < 2^32)
    (positive : 0 < bound) : runtimeRandn word bound < bound := by
  unfold runtimeRandn
  apply (Nat.div_lt_iff_lt_mul (by decide : 0 < 2^32)).2
  rw [Nat.mul_comm bound (2^32)]
  exact Nat.mul_lt_mul_of_pos_right fits positive

end GoLean.Sync
