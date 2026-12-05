namespace GoLean.Runtime.BuildQueries

/-- Go 1.27.0 src/runtime/extern.go:344–376 and env_posix.go:9–19.
The environment argument is the startup value, and root is supplied by the linker. -/
def goroot (startup root : String) : String :=
  if startup.isEmpty then root else startup

def version (buildVersion : String) : String := buildVersion

/-- Go 1.27.0 src/runtime/debug.go:159–165. Counts are an observed
snapshot of the retired-thread total and current per-thread counters. -/
def numCgoCall (retired : Nat) (threads : List Nat) : Nat :=
  threads.foldl (· + ·) retired % (2 ^ 64)

theorem goroot_fallback (root : String) : goroot "" root = root := rfl

theorem goroot_startup (startup root : String) (nonempty : startup.isEmpty = false) :
    goroot startup root = startup := by
  simp [goroot, nonempty]

theorem version_build (buildVersion : String) : version buildVersion = buildVersion := rfl
theorem numCgoCall_zero (threads : List Nat) (h : threads = []) :
    numCgoCall 0 threads = 0 := by simp [numCgoCall, h]

end GoLean.Runtime.BuildQueries
