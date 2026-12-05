import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Crc64.State

open GoLean.Hash.Crc64

def main : IO Unit := runTuple fun row => do
  let [present, word, table] := row | throw (IO.userError "expected presence, CRC and table identity")
  let bits ← wordInput 64 word
  let state := if present == 0 then none else some (bits, table.toNat)
  let render (value : Option (BitVec 64)) := value.elim "panic" (fun x => toString x.toNat)
  let renderDigest (value : Digest Nat) :=
    value.elim "panic" (fun (word, table) => s!"{word.toNat}:{table}")
  return s!"{render (sum64 state)} {renderDigest (reset state)} {size state} {blockSize state} {renderDigest (newDigest table.toNat)}"
