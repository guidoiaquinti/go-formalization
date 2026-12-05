import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NodeQueuePush

open GoLean.Go.Types.NodeQueuePush

def main : IO Unit := runTuple fun row => do
  let arg :: observedState := row | throw (IO.userError "expected argument and queue snapshot")
  return match push observedState arg with
  | .returned next => "returned:" ++ String.intercalate "," (next.map toString)
  | .panicked message next => message ++ ":" ++ String.intercalate "," (next.map toString)
