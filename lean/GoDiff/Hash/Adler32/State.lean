import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Adler32.State

open GoLean.Hash.Adler32

def main : IO Unit := runTuple fun row => do
  let [present, word] := row | throw (IO.userError "expected receiver flag and digest word")
  let bits ← wordInput 32 word
  let state := if present == 0 then none else some bits.toNat.toUInt32
  let render (value : Option UInt32) := value.elim "panic" (fun x => toString x.toNat)
  return s!"{render (sum32 state)} {render (reset state)} {size state} {blockSize state}"
