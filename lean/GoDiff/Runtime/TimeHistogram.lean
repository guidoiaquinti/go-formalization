import GoLean.Runtime.TimeHistogram
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.TimeHistogram

private def targetIndex : Target → Nat
  | .underflow => 0
  | .normal i => i + 1
  | .overflow => 161

def main : IO Unit := runTuple fun row => do
  match row with
  | [0] =>
    return String.intercalate "|" (([float64Inf, float64NegInf] ++ metricsBuckets).map (fun x => toString x.toBits.toNat))
  | [1, d, c] =>
    let (target, after) := record d (← wordInput 64 c)
    return s!"{targetIndex target}|{after.toNat}"
  | _ => throw (IO.userError "invalid time histogram fixture")
