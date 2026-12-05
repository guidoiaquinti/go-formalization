import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.Sizes

open GoLean.Hash.Fnv.Sizes

def main : IO Unit := runTuple fun row => do
  let [variant, present, word] := row | throw (IO.userError "expected variant, presence, and state")
  match variant with
  | 0 =>
    let state : Option (BitVec 32) := if present = 0 then none else some (BitVec.ofNat 32 word.toNat)
    return s!"{size32 state} {blockSize32 state}"
  | 1 =>
    let state : Option (BitVec 32) := if present = 0 then none else some (BitVec.ofNat 32 word.toNat)
    return s!"{size32a state} {blockSize32a state}"
  | 2 =>
    let state : Option (BitVec 64) := if present = 0 then none else some (BitVec.ofNat 64 word.toNat)
    return s!"{size64 state} {blockSize64 state}"
  | 3 =>
    let state : Option (BitVec 64) := if present = 0 then none else some (BitVec.ofNat 64 word.toNat)
    return s!"{size64a state} {blockSize64a state}"
  | 4 =>
    let state : Option (BitVec 128) := if present = 0 then none else some (BitVec.ofNat 128 word.toNat)
    return s!"{size128 state} {blockSize128 state}"
  | 5 =>
    let state : Option (BitVec 128) := if present = 0 then none else some (BitVec.ofNat 128 word.toNat)
    return s!"{size128a state} {blockSize128a state}"
  | _ => throw (IO.userError "unknown FNV variant")
