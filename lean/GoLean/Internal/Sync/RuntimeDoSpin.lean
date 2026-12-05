namespace GoLean.Internal.Sync

/-- Go 1.27.0 src/internal/sync/runtime.go:43 and src/runtime/proc.go:8004–8008.
Reports the cycle argument passed to procyield. The pin fixes active_spin_cnt
at 30 in the runtime lock implementations. -/
def runtimeDoSpin (_ : Unit) : Nat := 30

theorem runtimeDoSpin_cycles : runtimeDoSpin () = 30 := rfl

end GoLean.Internal.Sync
