namespace GoLean.Internal.Trace.Traceviewer

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:328–332. -/
def gomaxprocs (stored candidate : UInt64) : UInt64 :=
  if candidate > stored then candidate else stored

theorem gomaxprocs_max (stored candidate : UInt64) :
    (gomaxprocs stored candidate).toNat = max stored.toNat candidate.toNat := by
  by_cases less : stored.toNat < candidate.toNat
  · simp [gomaxprocs, UInt64.lt_iff_toNat_lt, less, Nat.max_eq_right (Nat.le_of_lt less)]
  · simp [gomaxprocs, UInt64.lt_iff_toNat_lt, less, Nat.max_eq_left (Nat.le_of_not_gt less)]

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:600–611. -/
def emitterErr (runnable running syscall runtimeSyscall : Int) : Option String :=
  if runnable < 0 ∨ running < 0 ∨ syscall < 0 ∨ runtimeSyscall < 0 then
    some s!"runnable={runnable} running={running} insyscall={syscall} insyscallRuntime={runtimeSyscall}"
  else none

theorem emitterErr_none (runnable running syscall runtimeSyscall : Int) :
    emitterErr runnable running syscall runtimeSyscall = none ↔
      0 ≤ runnable ∧ 0 ≤ running ∧ 0 ≤ syscall ∧ 0 ≤ runtimeSyscall := by
  simp [emitterErr, not_or]

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:613–615. -/
def tsWithinRange (start stop timestamp : Int) : Bool :=
  decide (start ≤ timestamp ∧ timestamp ≤ stop)

theorem tsWithinRange_spec (start stop timestamp : Int) :
    tsWithinRange start stop timestamp = true ↔ start ≤ timestamp ∧ timestamp ≤ stop := by
  simp [tsWithinRange]

end GoLean.Internal.Trace.Traceviewer
