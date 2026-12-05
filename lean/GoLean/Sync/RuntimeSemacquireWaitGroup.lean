import GoLean.Sync.RuntimeSemacquire

namespace GoLean.Sync

inductive WaitGroupAcquireResult where
  | immediate (remaining : Nat)
  | parked (durable : Bool)

/-- Go 1.27.0 src/sync/runtime.go:17 and src/runtime/sema.go:109–115.
The adapter supplies the ordinary or durable wait reason to semacquire1. -/
def runtimeSemacquireWaitGroup (permits : Nat) (durable : Bool) : WaitGroupAcquireResult :=
  match runtimeSemacquire permits with
  | some remaining => .immediate remaining
  | none => .parked durable

theorem runtimeSemacquireWaitGroup_reason (durable : Bool) :
    runtimeSemacquireWaitGroup 0 durable = .parked durable := rfl

theorem runtimeSemacquireWaitGroup_consumes (remaining : Nat) (durable : Bool) :
    runtimeSemacquireWaitGroup (remaining + 1) durable = .immediate remaining := rfl

end GoLean.Sync
