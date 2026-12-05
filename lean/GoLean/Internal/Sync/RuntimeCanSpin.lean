namespace GoLean.Internal.Sync

/-- Go 1.27.0 src/internal/sync/runtime.go:38 and src/runtime/proc.go:7989–8002.
Scheduler counts are the observations made by the guard. -/
def runtimeCanSpin (iteration : Int) (cpuStartup processors idle spinning : Nat)
    (queueEmpty : Bool) : Bool :=
  if iteration ≥ 4 ∨ cpuStartup ≤ 1 ∨ processors ≤ idle + spinning + 1 then false
  else queueEmpty

theorem runtimeCanSpin_limit (iteration : Int) (cpus processors idle spinning : Nat)
    (empty : Bool) (limit : iteration ≥ 4) :
    runtimeCanSpin iteration cpus processors idle spinning empty = false := by
  simp [runtimeCanSpin, limit]

theorem runtimeCanSpin_singleP (iteration : Int) (cpus idle spinning : Nat) (empty : Bool) :
    runtimeCanSpin iteration cpus 1 idle spinning empty = false := by
  have within : 1 ≤ idle + spinning + 1 := by omega
  simp [runtimeCanSpin, within]

theorem runtimeCanSpin_eligible (iteration : Int) (cpus processors idle spinning : Nat)
    (iterationOK : iteration < 4) (multi : 1 < cpus) (running : idle + spinning + 1 < processors) :
    runtimeCanSpin iteration cpus processors idle spinning true = true := by
  simp [runtimeCanSpin, Int.not_le.mpr iterationOK, Nat.not_le.mpr multi, Nat.not_le.mpr running]

end GoLean.Internal.Sync
