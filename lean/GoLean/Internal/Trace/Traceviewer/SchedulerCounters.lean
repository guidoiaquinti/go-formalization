import GoLean.Internal.Trace.Traceviewer.Arrows

namespace GoLean.Internal.Trace.Traceviewer

structure SchedulerCounters where
  current : List Int
  previous : List Int

structure CounterOutcome where
  counters : SchedulerCounters
  emitted : Bool
  code : Nat

private def modifyCount (counts : List Int) (index : Nat) (delta : Int) : List Int :=
  counts.zipIdx.map fun (value, i) =>
    if i = index then (BitVec.ofInt 64 (value + delta)).toInt else value

private def validIndex (counts : List Int) (index : Int) : Bool :=
  decide (0 ≤ index ∧ index < Int.ofNat counts.length)

private def finishCounters (visible failed : Bool) (state : SchedulerCounters) :
    CounterOutcome :=
  if state.previous = state.current then ⟨state, false, 0⟩
  else if visible && failed then ⟨state, true, 1⟩
  else ⟨{ state with previous := state.current }, visible, 0⟩

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:524–544.
Code 2 represents an index panic, after any prior decrement. -/
def goroutineTransition (visible failed : Bool) (state : SchedulerCounters) (source target : Int) :
    CounterOutcome :=
  if !validIndex state.current source then ⟨state, false, 2⟩
  else
    let decremented := { state with current := modifyCount state.current source.toNat (-1) }
    if !validIndex decremented.current target then ⟨decremented, false, 2⟩
    else finishCounters visible failed
      { decremented with current := modifyCount decremented.current target.toNat 1 }

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:546–565. -/
def incThreadStateCount (visible failed : Bool) (state : SchedulerCounters) (index delta : Int) :
    CounterOutcome :=
  if validIndex state.current index then
    finishCounters visible failed { state with current := modifyCount state.current index.toNat delta }
  else ⟨state, false, 2⟩

theorem goroutineTransition_invalidSource (visible failed : Bool) (state : SchedulerCounters)
    (source target : Int) (invalid : validIndex state.current source = false) :
    goroutineTransition visible failed state source target = ⟨state, false, 2⟩ := by
  simp [goroutineTransition, invalid]

theorem incThreadStateCount_invalid (visible failed : Bool) (state : SchedulerCounters)
    (index delta : Int) (invalid : validIndex state.current index = false) :
    incThreadStateCount visible failed state index delta = ⟨state, false, 2⟩ := by
  simp [incThreadStateCount, invalid]

def goroutinePayload (counts : List Int) : List UInt64 :=
  [2, 1, 4].map fun i => (BitVec.ofInt 64 (counts[i]?.getD 0)).toNat.toUInt64

def threadPayload (counts : List Int) : List Int :=
  [2, 0].map fun i => counts[i]?.getD 0

end GoLean.Internal.Trace.Traceviewer
