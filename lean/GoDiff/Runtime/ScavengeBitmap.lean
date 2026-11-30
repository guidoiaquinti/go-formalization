import GoLean.Runtime.ScavengeBitmap
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.ScavengeBitmap

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, word, n] =>
    return (fillAligned word.toNat.toUInt64 n.toNat).map toString |>.getD "bad m value"
  | 1 :: search :: least :: hint :: huge :: rest =>
    let words := rest.map (·.toNat.toUInt64)
    return match findScavengeCandidate (words.take 8) (words.drop 8) search.toNat
        least.toNat hint.toNat.toUInt64 huge.toNat with
    | .ok (start, size) => s!"{start}:{size}"
    | .error .invalidMinimum => "min must be a non-zero power of 2"
    | .error .excessiveMinimum => "min too large"
  | _ => throw (IO.userError "invalid scavenge bitmap fixture")
