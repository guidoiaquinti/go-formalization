import GoDiff.Math.Bits.Tuple
import GoLean.Sync.CopyChecker

def main : IO Unit := runTuple fun row => do
  let [address, first, last, casOK] := row | throw (IO.userError "expected checker observations")
  let self := if address < 0 then none else some address.toNat
  match GoLean.Sync.copyCheckerCheck self first.toNat last.toNat (casOK == 1) with
  | .ok id => return s!"returned {id}"
  | .error problem => return problem
