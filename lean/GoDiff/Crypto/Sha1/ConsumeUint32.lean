import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.ConsumeUint32

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  let _ :: raw := row | throw (IO.userError "expected input length")
  return match consumeUint32 (raw.map fun n => BitVec.ofNat 8 n.toNat) with
    | .error status => status
    | .ok (tail, word) =>
      s!"{word}|{String.intercalate "," (tail.map fun b => toString b.toNat)}"
