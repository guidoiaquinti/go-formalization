namespace GoLean.Internal.LazyRegexp

structure State where
  source : List Nat
  compiled : Option (List Nat)
  attempted : Bool

/-- Compilation itself is delegated to regexp. The wrapper clears its pending
source only when compilation succeeds. -/
def build (valid : List Nat → Bool) (state : State) : State × Bool :=
  if valid state.source then
    ({ state with source := [], compiled := some state.source }, false)
  else (state, true)

def re (valid : List Nat → Bool) (state : State) : State × Bool :=
  if state.attempted then (state, false)
  else build valid { state with attempted := true }

def newRegexp (valid : List Nat → Bool) (eager : Bool) (source : List Nat) : Option State :=
  let initial : State := ⟨source, none, false⟩
  if eager then
    let (built, failed) := re valid initial
    if failed then none else some built
  else some initial

theorem build_invalid (valid : List Nat → Bool) (state : State)
    (invalid : valid state.source = false) : build valid state = (state, true) := by
  simp [build, invalid]

theorem re_once (valid : List Nat → Bool) (state : State)
    (attempted : state.attempted = true) : re valid state = (state, false) := by
  simp [re, attempted]

theorem newRegexp_lazy (valid : List Nat → Bool) (source : List Nat) :
    newRegexp valid false source = some ⟨source, none, false⟩ := rfl

end GoLean.Internal.LazyRegexp
