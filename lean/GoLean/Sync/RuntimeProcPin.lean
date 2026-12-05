namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:308 and src/runtime/proc.go:7936–7942,
7963–7965. The running goroutine supplies its current P and the runtime
thread supplies its current lock depth. -/
def runtimeProcPin (pid depth : Nat) : Nat × Nat :=
  (pid, depth + 1)

theorem runtimeProcPin_keepsProcessor (pid depth : Nat) :
    (runtimeProcPin pid depth).1 = pid := rfl

theorem runtimeProcPin_incrementsDepth (pid depth : Nat) :
    (runtimeProcPin pid depth).2 = depth + 1 := rfl

theorem runtimeProcPin_inRange (pid depth processors : Nat) (valid : pid < processors) :
    (runtimeProcPin pid depth).1 < processors :=
  valid

end GoLean.Sync
