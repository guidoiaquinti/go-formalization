import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.Sum

open GoLean.Hash.Fnv.Sum

def main : IO Unit := runTuple fun row => do
  let variant :: high :: low :: initial := row
    | throw (IO.userError "expected variant, two words and initial bytes")
  let initial := initial.map Int.toNat
  let result ← match variant with
    | 0 => pure (sum32 (← wordInput 32 low) initial)
    | 1 => pure (sum32a (← wordInput 32 low) initial)
    | 2 => pure (sum64 (← wordInput 64 low) initial)
    | 3 => pure (sum64a (← wordInput 64 low) initial)
    | 4 => pure (sum128 (← wordInput 64 high) (← wordInput 64 low) initial)
    | 5 => pure (sum128a (← wordInput 64 high) (← wordInput 64 low) initial)
    | _ => throw (IO.userError "unknown FNV variant")
  return String.intercalate " " (result.map toString)
