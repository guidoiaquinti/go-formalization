namespace GoLean.Sync

/-- Go 1.27.0 src/sync/runtime.go:37 and src/runtime/sema.go:89–91,
207–216. Without a competing acquirer, the initial atomic increment is
the only change to the semaphore word. -/
def runtimeSemrelease (permits : Nat) : Nat :=
  (permits + 1) % 2^32

theorem runtimeSemrelease_increment (permits : Nat) (room : permits + 1 < 2^32) :
    runtimeSemrelease permits = permits + 1 :=
  Nat.mod_eq_of_lt room

theorem runtimeSemrelease_wrap :
    runtimeSemrelease (2^32 - 1) = 0 := rfl

end GoLean.Sync
