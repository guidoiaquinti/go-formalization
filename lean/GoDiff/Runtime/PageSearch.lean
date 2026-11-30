import GoLean.Runtime.PageSearch
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.PageSearch

def main : IO Unit := runTuple fun row => do
  match row with
  | need :: search :: raw =>
    let words := raw.map (·.toNat.toUInt64)
    let n := need.toNat
    let i := search.toNat
    let (a, b) := find words n i
    let (c, d) := findSmallN words (min n 64) i
    let (e, f) := findLargeN words (max n 65) i
    return s!"{summarize words} {findBitRange64 words[0]! n} {find1 words i} {a} {b} {c} {d} {e} {f}"
  | _ => throw (IO.userError "invalid page search row")
