import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.RoundToBlock

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  let offset ← match row with
    | [-1] => pure none
    | [value] => some <$> wordInput 64 value
    | _ => throw (IO.userError "expected a CTR offset")
  return match roundToBlock offset with
  | none => "nil"
  | some (stored, overflow) => s!"{stored.toNat} {if overflow then 1 else 0}"
