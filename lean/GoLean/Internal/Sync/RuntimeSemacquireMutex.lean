import GoLean.Sync.RuntimeSemacquireRWMutexR

namespace GoLean.Internal.Sync

/-- Go 1.27.0 src/internal/sync/runtime.go:21 and src/runtime/sema.go:94–96.
The adapter forwards the queue policy and sets the Mutex wait reason. -/
def runtimeSemacquireMutex (permits : Nat) (lifo : Bool) : GoLean.Sync.MutexAcquireResult :=
  GoLean.Sync.runtimeSemacquireMutexWithReason permits lifo "sync.Mutex.Lock"

theorem runtimeSemacquireMutex_wait (lifo : Bool) :
    runtimeSemacquireMutex 0 lifo = .parked lifo "sync.Mutex.Lock" := rfl

theorem runtimeSemacquireMutex_consumes (remaining : Nat) (lifo : Bool) :
    runtimeSemacquireMutex (remaining + 1) lifo = .immediate remaining := rfl

end GoLean.Internal.Sync
