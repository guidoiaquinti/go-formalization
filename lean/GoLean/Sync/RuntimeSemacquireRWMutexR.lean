import GoLean.Sync.RuntimeSemacquire

namespace GoLean.Sync

inductive MutexAcquireResult where
  | immediate (remaining : Nat)
  | parked (lifo : Bool) (reason : String)

def runtimeSemacquireMutexWithReason (permits : Nat) (lifo : Bool)
    (reason : String) : MutexAcquireResult :=
  match runtimeSemacquire permits with
  | some remaining => .immediate remaining
  | none => .parked lifo reason

/-- Go 1.27.0 src/sync/runtime.go:27 and src/runtime/sema.go:99–101. -/
def runtimeSemacquireRWMutexR (permits : Nat) (lifo : Bool) : MutexAcquireResult :=
  runtimeSemacquireMutexWithReason permits lifo "sync.RWMutex.RLock"

/-- Go 1.27.0 src/sync/runtime.go:28 and src/runtime/sema.go:104–106. -/
def runtimeSemacquireRWMutex (permits : Nat) (lifo : Bool) : MutexAcquireResult :=
  runtimeSemacquireMutexWithReason permits lifo "sync.RWMutex.Lock"

theorem runtimeSemacquireRWMutexR_wait (lifo : Bool) :
    runtimeSemacquireRWMutexR 0 lifo = .parked lifo "sync.RWMutex.RLock" := rfl

theorem runtimeSemacquireRWMutexR_consumes (remaining : Nat) (lifo : Bool) :
    runtimeSemacquireRWMutexR (remaining + 1) lifo = .immediate remaining := rfl

theorem runtimeSemacquireRWMutex_wait (lifo : Bool) :
    runtimeSemacquireRWMutex 0 lifo = .parked lifo "sync.RWMutex.Lock" := rfl

theorem runtimeSemacquireRWMutex_consumes (remaining : Nat) (lifo : Bool) :
    runtimeSemacquireRWMutex (remaining + 1) lifo = .immediate remaining := rfl

end GoLean.Sync
