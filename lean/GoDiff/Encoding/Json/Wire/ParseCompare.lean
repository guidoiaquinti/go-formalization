import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Wire.ParseCompare

open GoLean.Encoding.Json.Wire

def main : IO Unit := runTuple fun row => do
  let [config, xs, ys] := row.splitOn (-2) | throw (IO.userError "expected config and byte sequences")
  let [rune, size, max] := config | throw (IO.userError "expected rune, size and pointer budget")
  let a := xs.map Int.toNat
  let b := ys.map Int.toNat
  let (v, ok) := parseUint a
  let pointer := String.intercalate "," ((truncatePointer b max.toNat).map toString)
  return s!"{compareUTF16 a b}|{v}:{ok}|{pointer}|{isInvalidUTF8 rune size.toNat}"
