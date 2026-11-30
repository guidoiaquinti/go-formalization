import GoLean.Runtime.MergeSummaries
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.MergeSummaries

def main : IO Unit := runTuple fun row => do
  match row with
  | amount :: words =>
    return (mergeSummaries (words.map (·.toNat.toUInt64)) amount.toNat.toUInt64).map toString |>.getD "fatal"
  | _ => throw (IO.userError "missing merge summary shift")
