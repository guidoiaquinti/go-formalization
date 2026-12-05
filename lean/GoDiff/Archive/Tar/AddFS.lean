import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.AddFS

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let [mask, fault, budget, firstSize, lastSize, variant] := row
    | throw (IO.userError "expected AddFS profile")
  let (reply, beforeClose, closed, afterClose, entries) :=
    writerAddFS ⟨mask.toNat, fault.toNat, budget.toNat, firstSize.toNat, lastSize.toNat, variant.toNat⟩
  return s!"{reply}:{beforeClose}:{closed}:{afterClose}[{String.intercalate "," entries}]"
