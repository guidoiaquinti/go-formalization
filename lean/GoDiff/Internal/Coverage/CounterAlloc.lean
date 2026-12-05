import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.CounterAlloc

open GoLean.Internal.Coverage.CounterAlloc

def main : IO Unit := runTuple fun row => do
  let [available,request] := row | throw (IO.userError "expected capacity and request")
  match allocateCounters available.toNat request with
  | none => return "panic"
  | some result =>
    return s!"{result.length} {result.capacity} {result.remaining} {result.fresh}"
