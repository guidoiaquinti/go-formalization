import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintQuoted

open GoLean.Runtime.PrintQuoted

def main : IO Unit := runTuple fun row => do
  let size :: input := row | throw (IO.userError "expected byte count")
  if size != Int.ofNat input.length then
    throw (IO.userError "incorrect byte count")
  let bytes ← input.mapM (wordInput 8)
  return String.ofList (printquoted (bytes.map BitVec.toNat))
