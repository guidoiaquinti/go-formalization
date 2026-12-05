import GoDiff.Math.Bits.Tuple
import GoLean.Sync.NoCopyLock

private def render : Except Unit Unit → String
  | .ok _ => "returned"
  | .error _ => "panic"

def main : IO Unit := runTuple fun row => do
  let [present] := row | throw (IO.userError "expected receiver flag")
  let receiver := if present == 0 then none else some ()
  return render (GoLean.Sync.noCopyLock receiver) ++ " " ++
    render (GoLean.Sync.noCopyUnlock receiver)
