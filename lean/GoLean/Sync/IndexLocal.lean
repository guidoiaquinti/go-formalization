namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:301–304. The index is represented by its
uintptr residue. The stride is the native sizeof(poolLocal). -/
def indexLocal (wordBits base index stride : Nat) : Nat :=
  (base + (index * stride) % 2^wordBits) % 2^wordBits

theorem indexLocal_noWrap (wordBits base index stride : Nat)
    (fits : base + index * stride < 2^wordBits) :
    indexLocal wordBits base index stride = base + index * stride := by
  have offsetFits : index * stride < 2^wordBits :=
    Nat.lt_of_le_of_lt (Nat.le_add_left _ _) fits
  simp [indexLocal, Nat.mod_eq_of_lt offsetFits, Nat.mod_eq_of_lt fits]

end GoLean.Sync
