import GoLean.Sync.RuntimeSemrelease

namespace GoLean.Internal.Sync

/-- Go 1.27.0 src/internal/sync/runtime.go:32 and src/runtime/sema.go:123–125.
The internal adapter delegates to the same runtime release implementation as sync. -/
def runtimeSemrelease (permits : Nat) : Nat :=
  GoLean.Sync.runtimeSemrelease permits

theorem runtimeSemrelease_increment (permits : Nat) (room : permits + 1 < 2^32) :
    runtimeSemrelease permits = permits + 1 :=
  GoLean.Sync.runtimeSemrelease_increment permits room

theorem runtimeSemrelease_wrap : runtimeSemrelease (2^32 - 1) = 0 :=
  GoLean.Sync.runtimeSemrelease_wrap

end GoLean.Internal.Sync
