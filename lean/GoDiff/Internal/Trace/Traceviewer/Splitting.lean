import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.Splitting

open GoLean.Internal.Trace.Traceviewer

private def frames (stack : Int) : List Nat :=
  if stack = 2 then [2, 1] else if stack = 1 then [1] else []

private def parseEvents : List Int → List SplitEvent
  | ts :: size :: stack :: ending :: tail =>
    ⟨ts * 1000, size.toNat, frames stack ++ frames ending⟩ :: parseEvents tail
  | _ => []

def main : IO Unit := runTuple fun row => do
  let limit :: required :: frame1 :: frame2 :: series := row
    | throw (IO.userError "expected splitter input")
  let sizes := fun (id : Nat) => if id = 1 then frame1.toNat else frame2.toNat
  let ranges := splittingTraceConsumer limit required.toNat sizes (parseEvents series)
  let render := ranges.map fun r => s!"{r.start}:{r.stop}:{r.firstTime}:{r.lastTime}:{splitRangeName r}"
  return "ranges|" ++ String.intercalate ";" render
