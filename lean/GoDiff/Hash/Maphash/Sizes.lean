import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Maphash.Sizes

open GoLean.Hash.Maphash.Sizes

def main : IO Unit := runTuple fun row => do
  let [present, value] := row | throw (IO.userError "expected presence and buffer byte")
  let byte ← wordInput 8 value
  let buffer : Option Buffer :=
    if present = 0 then none else some (Vector.replicate 128 (UInt8.ofNat byte.toNat))
  return s!"{size buffer} {blockSize buffer}"
