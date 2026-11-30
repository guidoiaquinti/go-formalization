import GoLean.Time.LayoutScan
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (s : List Nat) := String.intercalate "," (s.map toString)

def main : IO Unit := runTuple fun row => do
  let input := row.drop 1 |>.map Int.toNat
  let (before, code, after) := nextStdChunk input
  return s!"{bytes before}|{code}|{bytes after}"
