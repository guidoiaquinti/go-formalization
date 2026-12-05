import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Adler32.Update

open GoLean.Hash.Adler32

def main : IO Unit := runTuple fun row => do
  let present :: startingWord :: raw := row |
    throw (IO.userError "expected receiver flag, starting state and bytes")
  let bits ← wordInput 32 startingWord
  let word := bits.toNat.toUInt32
  let state := if present == 0 then none else some word
  let bytes ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  let written := (digestWrite state bytes).elim "panic" (fun (digest, n) => s!"{digest.toNat} {n} nil")
  return s!"{(updateWord word bytes).toNat}|{written}|{(checksum bytes).toNat}"
