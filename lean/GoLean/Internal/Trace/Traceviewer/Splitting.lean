import GoLean.Time.DurationText

namespace GoLean.Internal.Trace.Traceviewer

structure SplitEvent where
  time : Int
  size : Nat
  frames : List Nat

structure SplitRange where
  start : Nat
  stop : Nat
  firstTime : Int
  lastTime : Int

private def makeRange (events : List SplitEvent) (start stop last : Nat) : SplitRange :=
  ⟨start, stop, (events[start]?.map SplitEvent.time).getD 0,
    (events[last]?.map SplitEvent.time).getD 0⟩

private structure SplitAccumulator where
  start : Nat := 0
  eventsSize : Nat := 0
  framesSize : Nat := 0
  frames : List Nat := []
  ranges : List SplitRange := []

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:77–207.
Encoding supplies event and mandatory sizes. Stack walks supply the referenced
frame IDs. Time inputs are nanosecond values after conversion at range creation. -/
def splittingTraceConsumer (limit : Int) (required : Nat) (frameSize : Nat → Nat)
    (events : List SplitEvent) : List SplitRange :=
  let accumulated := events.zipIdx.foldl (fun (acc : SplitAccumulator) (event, i) =>
    let (seen, frameBytes) := event.frames.foldl (fun (seen, size) id =>
      if seen.contains id then (seen, size) else (id :: seen, size + frameSize id))
      (acc.frames, acc.framesSize)
    let eventBytes := acc.eventsSize + event.size
    if Int.ofNat (required + frameBytes + eventBytes) < limit then
      { acc with eventsSize := eventBytes, framesSize := frameBytes, frames := seen }
    else
      ⟨i + 1, 0, 0, [], makeRange events acc.start (i + 1) i :: acc.ranges⟩) {}
  if accumulated.ranges.length ≤ 1 then []
  else
    let last := events.length - 1
    let ranges := accumulated.ranges.reverse
    if accumulated.start < last then ranges ++ [makeRange events accumulated.start last last]
    else ranges

def splitRangeName (range : SplitRange) : String :=
  GoLean.Time.durationString range.firstTime ++ "-" ++ GoLean.Time.durationString range.lastTime

theorem splittingTraceConsumer_empty (limit : Int) (required : Nat) (frameSize : Nat → Nat) :
    splittingTraceConsumer limit required frameSize [] = [] := rfl

end GoLean.Internal.Trace.Traceviewer
