import GoDiff.Math.Bits.Tuple
import GoLean.IO.LimitedReaderRead

def main : IO Unit := runTuple fun row => do
  let [limit, size, available, problem] := row | throw (IO.userError "expected limit and reader profile")
  let err := if problem = 0 then none else some problem.toNat
  let (request, read, failure, remaining) :=
    GoLean.IO.limitedReaderRead limit size.toNat (fun n => (min n available.toNat, err)) 1
  let call := (request.map toString).getD "none"
  return s!"{call} {read} {failure.getD 0} {remaining}"
