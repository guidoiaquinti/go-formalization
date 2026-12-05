namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:224–244, after taking the mutex and pinning.
Returns whether a local array is allocated, whether the pool is registered,
the resulting size, and the index of the selected local. -/
def poolPinSlow (pid size gomaxprocs : Nat) (hasLocal : Bool) :
    Bool × Bool × Nat × Nat :=
  if pid < size then (false, false, size, pid)
  else (true, !hasLocal, gomaxprocs, pid)

theorem poolPinSlow_reuse (pid size gomaxprocs : Nat) (hasLocal : Bool)
    (fits : pid < size) :
    poolPinSlow pid size gomaxprocs hasLocal = (false, false, size, pid) := by
  simp [poolPinSlow, fits]

theorem poolPinSlow_allocate (pid size gomaxprocs : Nat) (hasLocal : Bool)
    (miss : size ≤ pid) :
    poolPinSlow pid size gomaxprocs hasLocal = (true, !hasLocal, gomaxprocs, pid) := by
  simp [poolPinSlow, Nat.not_lt.mpr miss]

end GoLean.Sync
