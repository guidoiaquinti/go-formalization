namespace GoLean.Sync

inductive PoolPinRoute where
  | panicNil
  | cached (index : Nat)
  | slow
  deriving DecidableEq

/-- Go 1.27.0 src/sync/pool.go:203–222. The runtime supplies the P index
and the acquired local size. Slow-path return values are delegated. -/
def poolPin (receiverPresent : Bool) (pid size : Nat) : PoolPinRoute :=
  if !receiverPresent then .panicNil
  else if pid < size then .cached pid
  else .slow

theorem poolPin_nil (pid size : Nat) : poolPin false pid size = .panicNil := rfl

theorem poolPin_cached (pid size : Nat) (fits : pid < size) :
    poolPin true pid size = .cached pid := by
  simp [poolPin, fits]

theorem poolPin_slow (pid size : Nat) (missing : size ≤ pid) :
    poolPin true pid size = .slow := by
  simp [poolPin, Nat.not_lt.mpr missing]

end GoLean.Sync
