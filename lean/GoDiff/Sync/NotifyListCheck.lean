import GoDiff.Math.Bits.Tuple
import GoLean.Sync.NotifyListCheck

def main : IO Unit := runTuple fun row => do
  let [mode, supplied, runtimeSize] := row | throw (IO.userError "expected sizes")
  let result := if mode == 0 then GoLean.Sync.notifyListCheck supplied.toNat runtimeSize.toNat
    else GoLean.Sync.notifyListInit supplied.toNat runtimeSize.toNat
  match result with
  | .ok _ => return "returned"
  | .error _ => return "fatal"
