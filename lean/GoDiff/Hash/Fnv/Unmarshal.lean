import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.Unmarshal

open GoLean.Hash.Fnv.Unmarshal

def main : IO Unit := runTuple fun row => do
  let variant :: state :: input := row | throw (IO.userError "expected variant, state and bytes")
  let input ← input.mapM (wordInput 8)
  let (code, result) ← match variant with
    | 0 => pure (unmarshal32 state.toNat input)
    | 1 => pure (unmarshal32a state.toNat input)
    | 2 => pure (unmarshal64 state.toNat input)
    | 3 => pure (unmarshal64a state.toNat input)
    | 4 => pure (unmarshal128 state.toNat input)
    | 5 => pure (unmarshal128a state.toNat input)
    | _ => throw (IO.userError "unknown FNV variant")
  return s!"{code} {result}"
