import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RuntimeProcUnpin

def main : IO Unit := runTuple fun row => do
  let [depth, releases] := row | throw (IO.userError "expected pin depth and release count")
  let remaining := (List.range releases.toNat).foldl (fun n _ => GoLean.Sync.runtimeProcUnpin n) depth.toNat
  return if remaining = 0 then "can yield" else "still pinned"
