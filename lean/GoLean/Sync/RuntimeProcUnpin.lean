import GoLean.Sync.RuntimeProcPin

namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:309 and src/runtime/proc.go:7955–7958,
7967–7971. The input represents a positive runtime thread lock depth. -/
def runtimeProcUnpin (depth : Nat) : Nat :=
  depth - 1

theorem runtimeProcUnpin_afterPin (pid depth : Nat) :
    runtimeProcUnpin (runtimeProcPin pid depth).2 = depth := rfl

theorem runtimeProcUnpin_last :
    runtimeProcUnpin 1 = 0 := rfl

theorem runtimeProcUnpin_nested (depth : Nat) (remaining : 1 < depth) :
    0 < runtimeProcUnpin depth := by
  unfold runtimeProcUnpin
  omega

end GoLean.Sync
