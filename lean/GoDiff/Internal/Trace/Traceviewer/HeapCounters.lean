import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.HeapCounters

open GoLean.Internal.Trace.Traceviewer

private def word (n : Int) : IO UInt64 := do
  let value ← wordInput 64 n
  return value.toNat.toUInt64

private def render (result : HeapCounterState × Option HeapCounterEvent × Bool) : String :=
  let (state, emitted, panic) := result
  let event := match emitted with
    | none => "-"
    | some e => s!"{e.time.toBits}:{e.allocated}:{e.remaining}"
  s!"{state.current.allocated}:{state.current.goal}:{state.previous.allocated}:{state.previous.goal}:{panic}:{event}"

def main : IO Unit := runTuple fun row => do
  let [lo, hi, ts, failure, currentAlloc, currentGoal, prevAlloc, prevGoal, value] := row
    | throw (IO.userError "expected heap state and observation")
  let state := HeapCounterState.mk ⟨← word currentAlloc, ← word currentGoal⟩ ⟨← word prevAlloc, ← word prevGoal⟩
  let value ← word value
  let failed := failure != 0
  return s!"{render (emitHeapCounters lo hi ts failed state)}|{render (heapAlloc lo hi ts failed state value)}|{render (heapGoal lo hi ts failed state value)}"
