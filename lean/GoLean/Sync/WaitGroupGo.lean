namespace GoLean.Sync

inductive WaitGroupGoExit where
  | returned
  | goexit

/-- Go 1.27.0 src/sync/waitgroup.go:236–257. For a callback that
returns or exits via Goexit, record the task count after Add(1) and after
the deferred Done. Other tasks are held fixed and the increment is in range. -/
def waitGroupGo (counter : Option Nat) (exit : WaitGroupGoExit) : Option (Nat × Nat) :=
  counter.map fun count =>
    let active := count + 1
    match exit with
    | .returned | .goexit => (active, active - 1)

theorem waitGroupGo_nil (exit : WaitGroupGoExit) :
    waitGroupGo none exit = none := rfl

theorem waitGroupGo_returns (count : Nat) :
    waitGroupGo (some count) .returned = some (count + 1, count) := rfl

theorem waitGroupGo_goexit (count : Nat) :
    waitGroupGo (some count) .goexit = some (count + 1, count) := rfl

end GoLean.Sync
