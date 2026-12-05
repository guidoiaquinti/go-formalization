namespace GoLean.Runtime.SchedulerQueries

/-- Stable native scheduler snapshots. Go 1.27.0 src/runtime/debug.go:70–106,
154–156 and 179–181, and src/runtime/proc.go:5750–5764. -/
def gomaxprocs (current : Nat) (requested : Int) : Nat × Nat :=
  (current, if requested > 0 then requested.toNat else current)

def numCPU (startupCount : Nat) : Nat := startupCount

/-- Quiescent goroutine accounting after excluding dead and runtime-system
goroutines. Separate inputs allow the model to express the floor of gcount. -/
def numGoroutine (all dead system : Nat) : Nat :=
  max 1 (all - dead - system)

theorem gomaxprocs_query (current : Nat) (requested : Int) (h : requested ≤ 0) :
    gomaxprocs current requested = (current, current) := by
  simp [gomaxprocs, show ¬ requested > 0 from Int.not_lt.mpr h]

theorem numCPU_snapshot (startupCount : Nat) :
    numCPU startupCount = startupCount := rfl

theorem numGoroutine_active (workers : Nat) :
    numGoroutine (workers + 1) 0 0 = workers + 1 := by
  simp [numGoroutine]

end GoLean.Runtime.SchedulerQueries
