import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintNewline

open GoLean.Runtime.PrintNewline

def main : IO Unit := runTuple fun row => do
  let spare :: existing := row | throw (IO.userError "expected spare capacity and byte existing")
  let bytes ← existing.mapM (wordInput 8)
  return String.intercalate " " ((printnl bytes spare.toNat).map (fun b => toString b.toNat))
