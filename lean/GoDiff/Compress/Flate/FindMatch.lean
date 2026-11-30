import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Flate.FindMatch

open GoLean.Compress.Flate

def main : IO Unit := runTuple fun row => do
  let [a, b, width, chain, nice, cost, linked] := row | throw (IO.userError "expected search inputs")
  let bytes : List (BitVec 8) := (List.range 96).map fun i =>
    if (32 ≤ i && i < 32 + a.toNat) || (4 ≤ i && i < 4 + b.toNat) || 72 ≤ i then 42 else 0
  let previous := fun n => if n == 32 && linked != 0 then some 4 else none
  let r := findMatch bytes 72 32 width.toNat chain.toNat nice.toNat previous
    (fun bytes => bytes.length * max 1 cost.toNat)
  return s!"{r.length} {r.offset} {r.found}"
