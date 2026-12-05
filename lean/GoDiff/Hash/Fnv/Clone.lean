import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.Clone

open GoLean.Hash.Fnv.Clone

def main : IO Unit := runTuple fun row => do
  let [variant, original] := row
    | throw (IO.userError "expected variant and accumulator state")
  let (original, copy, failed) ← match variant with
    | 0 =>
      let (original, copy, failed) := clone32 (← wordInput 32 original)
      pure (original.toNat, copy.toNat, failed)
    | 1 =>
      let (original, copy, failed) := clone32a (← wordInput 32 original)
      pure (original.toNat, copy.toNat, failed)
    | 2 =>
      let (original, copy, failed) := clone64 (← wordInput 64 original)
      pure (original.toNat, copy.toNat, failed)
    | 3 =>
      let (original, copy, failed) := clone64a (← wordInput 64 original)
      pure (original.toNat, copy.toNat, failed)
    | 4 =>
      let (original, copy, failed) := clone128 (← wordInput 128 original)
      pure (original.toNat, copy.toNat, failed)
    | 5 =>
      let (original, copy, failed) := clone128a (← wordInput 128 original)
      pure (original.toNat, copy.toNat, failed)
    | _ => throw (IO.userError "unknown FNV variant")
  return s!"{original} {copy} {failed}"
