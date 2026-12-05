import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.SchedulerCounters

open GoLean.Internal.Trace.Traceviewer

private def render (result : CounterOutcome) (ts : Int) (isGoroutine : Bool) : String :=
  let emit := if !result.emitted then "-" else
    let values := if isGoroutine then (goroutinePayload result.counters.current).map toString
      else (threadPayload result.counters.current).map toString
    s!"{(viewerTime ts).toBits}:{String.intercalate "," values}"
  let current := String.intercalate "," (result.counters.current.map toString)
  let previous := String.intercalate "," (result.counters.previous.map toString)
  s!"{result.code}:{current}:{previous}:{emit}"

def main : IO Unit := runTuple fun row => do
  let lo :: hi :: ts :: fail :: source :: target :: thread :: delta :: counts := row
    | throw (IO.userError "expected scheduler profile")
  let g := SchedulerCounters.mk (counts.take 5) ((counts.drop 5).take 5)
  let t := SchedulerCounters.mk ((counts.drop 10).take 3) (counts.drop 13)
  let visible := tsWithinRange lo hi ts
  let goroutines := goroutineTransition visible (fail != 0) g source target
  let threads := incThreadStateCount visible (fail != 0) t thread delta
  return s!"{render goroutines ts true}|{render threads ts false}"
