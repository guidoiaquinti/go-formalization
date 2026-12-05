import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.InverseBWT

open GoLean.Compress.Bzip2

def main : IO Unit := runTuple fun row => do
  let origin :: raw := row | throw (IO.userError "expected origin and transformed bytes")
  let table := (raw.map Int.toNat).toArray
  let counts := table.foldl (fun hist b => hist.set! b (hist[b]! + 1)) (Array.replicate 256 0)
  let result := inverseBWT table origin.toNat counts
  let changes := (List.range 256).filterMap fun i =>
    if result.counts[i]! != (if i == 0 then 0 else result.counts[i-1]!) then
      some s!"{i}:{result.counts[i]!}"
    else none
  return s!"{result.first}|{String.intercalate "," (result.table.toList.map toString)}|{String.intercalate "," changes}"
