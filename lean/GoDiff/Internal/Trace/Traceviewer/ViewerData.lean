import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.ViewerData

open GoLean.Internal.Trace.Traceviewer

private def stringFrom (xs : List Int) : String :=
  String.fromUTF8! ⟨(xs.map (UInt8.ofNat ∘ Int.toNat)).toArray⟩

private def splitEventLines (row : List Int) : List (List Int) :=
  (row.foldl (fun (complete, current) byte =>
    if byte == -1 then (current.reverse :: complete, [])
    else (complete, byte :: current)) ([], [])).1.reverse

def main : IO Unit := runTuple fun row => do
  let start :: stop :: unitLen :: row := row | throw (IO.userError "expected viewer data inputs")
  let unit := if unitLen < 0 then none else some (stringFrom (row.take unitLen.toNat))
  let events ← (splitEventLines (row.drop unitLen.toNat)).mapM fun fields => do
    let required :: stack :: ending :: encoded := fields | throw (IO.userError "expected event profile")
    return ViewerEvent.mk (stringFrom encoded) stack ending (required != 0)
  let frames := [
    ViewerFrame.mk "1" 0 "{\"name\":\"root\"}",
    ViewerFrame.mk "2" 1 "{\"name\":\"leaf\",\"parent\":1}",
    ViewerFrame.mk "3" 0 "{\"name\":\"unused\"}"]
  return "viewer|" ++ (viewerDataTraceConsumer start stop unit frames events).replace "\n" (String.singleton (Char.ofNat 30))
