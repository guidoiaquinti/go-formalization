namespace GoLean.Iter.Coro

inductive Thread where
  | caller
  | worker
  deriving DecidableEq

structure Coro where
  running : Thread
  waiting : Option Thread

/-- Only the caller is running until the first switch. -/
def newcoro : Coro := ⟨.caller, some .worker⟩

/-- A valid switch resumes the waiter and parks the running participant. -/
def coroswitch (state : Coro) : Option Coro :=
  state.waiting.map fun waiting => ⟨waiting, some state.running⟩

def coroReturn : Coro := ⟨.caller, none⟩

theorem newcoro_startsBlocked :
    newcoro.running = .caller ∧ newcoro.waiting = some .worker := ⟨rfl, rfl⟩

theorem coroswitch_handoff (running waiting : Thread) :
    coroswitch ⟨running, some waiting⟩ = some ⟨waiting, some running⟩ := rfl

theorem coroswitch_after_worker_return :
    coroReturn.running = .caller ∧ coroReturn.waiting = none ∧ coroswitch coroReturn = none :=
  ⟨rfl, rfl, rfl⟩

theorem coroswitch_twice (running waiting : Thread) :
    (coroswitch ⟨running, some waiting⟩).bind coroswitch =
      some ⟨running, some waiting⟩ := rfl

theorem coroswitch_closed : coroswitch coroReturn = none := rfl

end GoLean.Iter.Coro
