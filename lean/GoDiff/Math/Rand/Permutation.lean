import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.Permutation

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: n :: words =>
    let r := randPerm n (words.map Int.toNat)
    return s!"{r.status} {r.pulls} {String.intercalate "," (r.output.map toString)};"
  | 1 :: n :: stop :: words =>
    let r := randShuffle n (words.map Int.toNat) stop.toNat
    return s!"{r.status} {r.pulls} {String.intercalate "," (r.swaps.map fun (i, j) => s!"{i}:{j}")};"
  | [2, source, wide] =>
    let r := randNew source.toNat (wide == 1)
    return s!"{r.source} {r.wide.elim "-" toString} {r.readVal} {r.readPos}"
  | _ => throw (IO.userError "expected permutation input profile")
