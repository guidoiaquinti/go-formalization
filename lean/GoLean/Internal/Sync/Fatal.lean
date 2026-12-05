import GoLean.Sync.Fatal

namespace GoLean.Internal.Sync

/-- Go 1.27.0 src/internal/sync/runtime.go:52 and src/runtime/panic.go:1203–1206.
The internal adapter delegates to the same runtime user fatal as sync. -/
def fatal (message : List Nat) : GoLean.Sync.FatalResult :=
  GoLean.Sync.fatal message

theorem fatal_termination (message : List Nat) :
    (fatal message).exitStatus = 2 ∧ (fatal message).unwinds = false :=
  GoLean.Sync.fatal_noUnwind message

theorem fatal_diagnostic (message : List Nat) :
    (fatal message).diagnostic = (GoLean.Sync.fatal message).diagnostic := rfl

/-- Go 1.27.0 src/internal/sync/runtime.go:49 and src/runtime/panic.go:1198–1201.
The internal adapter delegates to the same runtime throw as sync. -/
def throw (message : List Nat) : GoLean.Sync.ThrowResult :=
  GoLean.Sync.throw message

theorem throw_termination (message : List Nat) :
    (throw message).termination.exitStatus = 2 ∧
    (throw message).termination.unwinds = false ∧ (throw message).runtimeFrames = true :=
  GoLean.Sync.throw_termination message

theorem throw_diagnostic (message : List Nat) :
    (throw message).termination.diagnostic = (fatal message).diagnostic := rfl

end GoLean.Internal.Sync
