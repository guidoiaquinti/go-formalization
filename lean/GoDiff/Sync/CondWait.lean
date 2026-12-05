import GoDiff.Math.Bits.Tuple
import GoLean.Sync.CondWait

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected wait profile")
  let (trace, returned) := GoLean.Sync.condWait (profile != 3) (profile != 1) (profile != 2)
  let steps := trace.map fun
    | .check => "check"
    | .register => "register"
    | .unlock => "unlock"
    | .wait => "wait"
    | .relock => "relock"
  return String.intercalate " " (steps ++ [toString returned])
