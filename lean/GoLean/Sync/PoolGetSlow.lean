namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:161–196. Each shared entry summarizes one
tail pop, with a successful nil pop and an empty pop both represented by none.
The result includes flags for clearing the private slot and the victim size. -/
def poolGetSlow (pid : Nat) (primary victim : List (Option Nat)) (privateSlot : Option Nat) :
    Option Nat × Bool × Bool :=
  let order (slots : List (Option Nat)) (start : Nat) :=
    (List.range slots.length).filterMap fun i =>
      (slots[(start + i) % slots.length]?).join
  match (order primary (pid + 1)).head? with
  | some x => (some x, false, false)
  | none =>
    if pid ≥ victim.length then (none, false, false)
    else match privateSlot with
    | some x => (some x, true, false)
    | none =>
      let found := (order victim pid).head?
      (found, false, found.isNone)

theorem poolGetSlow_noVictims (pid : Nat) (privateSlot : Option Nat) :
    poolGetSlow pid [] [] privateSlot = (none, false, false) := by
  simp [poolGetSlow]

theorem poolGetSlow_private (pid : Nat) (victim : List (Option Nat)) (x : Nat)
    (eligible : pid < victim.length) :
    poolGetSlow pid [] victim (some x) = (some x, true, false) := by
  simp [poolGetSlow, Nat.not_le.mpr eligible]

end GoLean.Sync
