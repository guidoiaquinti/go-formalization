namespace GoLean.Sync

/-- Slot selected by poolRaceAddr in Go 1.27.0 src/sync/pool.go:93–97,
given the data word extracted from the interface. -/
def poolRaceAddrSlot (ptr : Nat) : Nat :=
  let lowWord := ptr % 2^32
  let hash := (lowWord * 0x85ebca6b / 2^16) % 2^32
  hash % 128

theorem poolRaceAddrSlot_inBounds (ptr : Nat) : poolRaceAddrSlot ptr < 128 :=
  Nat.mod_lt _ (by decide)

theorem poolRaceAddrSlot_lowWord (ptr : Nat) :
    poolRaceAddrSlot (ptr + 2^32) = poolRaceAddrSlot ptr := by
  simp [poolRaceAddrSlot]

end GoLean.Sync
