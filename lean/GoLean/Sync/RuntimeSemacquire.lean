namespace GoLean.Sync

/-- Go 1.27.0 src/sync/runtime.go:14 and src/runtime/sema.go:70–72, 291–300.
A successful probe consumes one available permit at the CAS snapshot.
A zero count requires the caller to obtain a permit on the waiting path. -/
def runtimeSemacquire (permits : Nat) : Option Nat :=
  match permits with
  | 0 => none
  | n + 1 => some n

theorem runtimeSemacquire_zero : runtimeSemacquire 0 = none := rfl

theorem runtimeSemacquire_consumes (remaining : Nat) :
    runtimeSemacquire (remaining + 1) = some remaining := rfl

end GoLean.Sync
