namespace GoLean.Sync

/-- Go 1.27.0 sync/mutex.go:54–56 and internal/sync/mutex.go:76–93.
With no waiters or concurrent changes, the wrapper returns the result of
acquiring the lock bit. -/
def mutexTryLock (held : Bool) : Bool × Bool :=
  if held then (false, true) else (true, true)

theorem mutexTryLock_free : mutexTryLock false = (true, true) := rfl
theorem mutexTryLock_held : mutexTryLock true = (false, true) := rfl

end GoLean.Sync
