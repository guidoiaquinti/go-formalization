import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.Reset

open GoLean.Hash.Fnv.Reset

def main : IO Unit := runTuple fun row => do
  let [variant, state] := row | throw (IO.userError "expected variant and state")
  match variant with
  | 0 => return toString (reset32 (← wordInput 32 state)).toNat
  | 1 => return toString (reset32a (← wordInput 32 state)).toNat
  | 2 => return toString (reset64 (← wordInput 64 state)).toNat
  | 3 => return toString (reset64a (← wordInput 64 state)).toNat
  | 4 => return toString (reset128 (← wordInput 128 state)).toNat
  | 5 => return toString (reset128a (← wordInput 128 state)).toNat
  | _ => throw (IO.userError "unknown FNV variant")
