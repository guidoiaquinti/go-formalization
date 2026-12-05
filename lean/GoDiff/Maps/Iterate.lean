import GoDiff.Math.Bits.Tuple
import GoLean.Maps.Iterate

open GoLean.Maps.Iterate

private def pairs : List Int → IO (List (Int × Int))
  | [] => pure []
  | k :: v :: rest => do return (k, v) :: (← pairs rest)
  | _ => throw (IO.userError "expected key/value pairs")

def main : IO Unit := runTuple fun row => do
  let limit :: fields := row | throw (IO.userError "expected an iteration limit")
  let entries ← pairs fields
  let complete := entries.length ≤ limit.toNat
  let counts := s!"{(all entries limit.toNat).length} {(keys entries limit.toNat).length} {(values entries limit.toNat).length}"
  if !complete then return counts
  let kv := ((all entries limit.toNat).mergeSort fun a b => a.1 ≤ b.1).map fun (k, v) => s!"{k}:{v}"
  let ks := (keys entries limit.toNat).mergeSort (· ≤ ·) |>.map toString
  let vs := (values entries limit.toNat).mergeSort (· ≤ ·) |>.map toString
  return String.intercalate " " (counts :: kv ++ ["|"] ++ ks ++ ["|"] ++ vs)
