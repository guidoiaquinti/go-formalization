import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintIndented

open GoLean.Runtime.PrintIndented

def main : IO Unit := runTuple fun row => do
  let size :: input := row | throw (IO.userError "expected byte count")
  if size != Int.ofNat input.length then
    throw (IO.userError "incorrect byte count")
  let bytes ← input.mapM (wordInput 8)
  let output := printindented bytes
  return String.intercalate " " (toString output.length :: output.map (fun b => toString b.toNat))
