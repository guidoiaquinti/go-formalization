import GoLean.Regexp.Inputs

namespace GoLean.Regexp.BitState

structure Shape where
  length : Nat
  capacity : Nat

structure ResetState where
  jobs : Shape
  visited : Shape
  captures : Shape
  matchCaptures : Shape

/-- Go 1.27.0 src/regexp/backtrack.go:49–55. Keep a staged pool hit
or create fresh zero state on a miss. -/
def newBitState (pooled : Option Int) : Bool × Int :=
  (pooled.isSome, pooled.getD 0)

theorem newBitState_hit (marker : Int) : newBitState (some marker) = (true, marker) := rfl

/-- Go 1.27.0 src/regexp/backtrack.go:57–60. Clear the active input
reference before returning the state to the pool. -/
def freeBitState (state : Inputs.State) : Inputs.State := Inputs.clear state

theorem freeBitState_clearsBytes (state : Inputs.State) (present : state.bytes ≠ -1) :
    (freeBitState state).bytes = -1 := by simp [freeBitState, Inputs.clear, present]

/-- Go 1.27.0 src/regexp/backtrack.go:73–75. Check the inclusive instruction limit. -/
def shouldBacktrack (instructions : Nat) : Bool := instructions ≤ 500

theorem shouldBacktrack_limit : shouldBacktrack 500 = true ∧ shouldBacktrack 501 = false :=
  ⟨rfl, rfl⟩

/-- Go 1.27.0 src/regexp/backtrack.go:64–69. A zero instruction count
divides by zero; longer programs return zero. -/
def maxBitStateLen (instructions : Nat) : Option Nat :=
  if !shouldBacktrack instructions then some 0
  else if instructions = 0 then none
  else some (262144 / instructions)

theorem maxBitStateLen_above (instructions : Nat) (above : 500 < instructions) :
    maxBitStateLen instructions = some 0 := by
  simp [maxBitStateLen, shouldBacktrack, Nat.not_le.mpr above]

/-- Go 1.27.0 src/regexp/backtrack.go:80–114. Reset logical shapes.
Go separately checks zeroing, -1 capture sentinels, and backing preservation. -/
def reset (s : ResetState) (instructions finish ncap : Nat) : Nat × ResetState :=
  let visited := (instructions*(finish+1)+31)/32
  (finish, ⟨⟨0, if s.jobs.capacity = 0 then 256 else s.jobs.capacity⟩,
    ⟨visited, if s.visited.capacity < visited then 8192 else s.visited.capacity⟩,
    ⟨ncap, max ncap s.captures.capacity⟩, ⟨ncap, max ncap s.matchCaptures.capacity⟩⟩)

theorem reset_jobsEmpty (s : ResetState) (instructions finish ncap : Nat) :
    (reset s instructions finish ncap).2.jobs.length = 0 := rfl

structure Job where
  pc : Nat
  position : Nat
  continuation : Bool

structure VisitState where
  finish : Nat
  visited : List Nat
  jobs : List Job

/-- Go 1.27.0 src/regexp/backtrack.go:118–127. Map the instruction and
input position to the visited bit and set it only on a first visit. -/
def shouldVisit (s : VisitState) (pc position : Nat) : Bool × VisitState :=
  let bit := pc*(s.finish+1)+position
  let slot := bit/32
  let mask := 2^(bit%32)
  let word := s.visited[slot]!
  if word &&& mask ≠ 0 then (false, s)
  else (true, {s with visited := s.visited.set slot (word ||| mask)})

theorem shouldVisit_keepsJobs (s : VisitState) (pc position : Nat) :
    (shouldVisit s pc position).2.jobs = s.jobs := by
  simp only [shouldVisit]
  split <;> rfl

/-- Go 1.27.0 src/regexp/backtrack.go:129–135. Ignore failed instructions.
Continuations bypass the visited check. -/
def push (s : VisitState) (pc position : Nat) (failed continuation : Bool) : VisitState :=
  if failed then s
  else
    let (fresh, next) := if continuation then (true, s) else shouldVisit s pc position
    if fresh then {next with jobs := next.jobs ++ [⟨pc, position, continuation⟩]} else next

theorem push_failed (s : VisitState) (pc position : Nat) (continuation : Bool) :
    push s pc position true continuation = s := rfl

end GoLean.Regexp.BitState
