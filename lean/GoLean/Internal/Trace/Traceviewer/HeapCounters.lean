import GoLean.Internal.Trace.Traceviewer.Arrows

namespace GoLean.Internal.Trace.Traceviewer

structure HeapStats where
  allocated : UInt64
  goal : UInt64
  deriving DecidableEq

structure HeapCounterEvent where
  time : Float
  allocated : UInt64
  remaining : UInt64

structure HeapCounterState where
  current : HeapStats
  previous : HeapStats

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:579–597.
The optional event records an attempted delivery. A callback panic leaves
the previous snapshot unchanged. -/
def emitHeapCounters (lo hi ts : Int) (failed : Bool) (state : HeapCounterState) :
    HeapCounterState × Option HeapCounterEvent × Bool :=
  if state.previous = state.current then (state, none, false)
  else
    let visible := tsWithinRange lo hi ts
    let current := state.current
    let event := if visible then
      some ⟨viewerTime ts, current.allocated,
        if current.allocated < current.goal then current.goal - current.allocated else 0⟩
      else none
    if visible && failed then (state, event, true)
    else ({ state with previous := current }, event, false)

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:515–518. -/
def heapAlloc (lo hi ts : Int) (failed : Bool) (state : HeapCounterState) (value : UInt64) :
    HeapCounterState × Option HeapCounterEvent × Bool :=
  emitHeapCounters lo hi ts failed { state with current := { state.current with allocated := value } }

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:567–577. -/
def heapGoal (lo hi ts : Int) (failed : Bool) (state : HeapCounterState) (value : UInt64) :
    HeapCounterState × Option HeapCounterEvent × Bool :=
  let goal := if value > 2^50 then 0 else value
  emitHeapCounters lo hi ts failed { state with current := { state.current with goal } }

theorem emitHeapCounters_unchanged (lo hi ts : Int) (failed : Bool) (state : HeapCounterState)
    (same : state.previous = state.current) : emitHeapCounters lo hi ts failed state = (state, none, false) := by
  simp [emitHeapCounters, same]

theorem heapAlloc_sets (lo hi ts : Int) (failed : Bool) (state : HeapCounterState) (value : UInt64) :
    heapAlloc lo hi ts failed state value =
      emitHeapCounters lo hi ts failed { state with current := { state.current with allocated := value } } := rfl

theorem heapGoal_cutoff (lo hi ts : Int) (failed : Bool) (state : HeapCounterState) (value : UInt64)
    (large : value > (2^50 : UInt64)) :
    heapGoal lo hi ts failed state value =
      emitHeapCounters lo hi ts failed { state with current := { state.current with goal := 0 } } := by
  simp [heapGoal, large]

end GoLean.Internal.Trace.Traceviewer
