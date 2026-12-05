import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.StringTable

open GoLean.Internal.Coverage.StringTable

def main : IO Unit := runTuple fun row => do
  let frozen :: duplicate :: length :: filler :: suffix := row
    | throw (IO.userError "expected flags, size, filler and suffix")
  let entry := List.replicate length.toNat filler.toNat ++ suffix.map Int.toNat
  let initial : Writer := ⟨[],[],false,false,[]⟩
  let initialized := initWriter initial
  let (first,a) := lookup initialized entry
  let configured := if frozen != 0 then freeze first else first
  let (next,b) := lookup configured (if duplicate != 0 then entry else entry ++ [0])
  let (result,total) := size next
  let render (value : Option Nat) := value.elim "panic" toString
  let scratch := String.intercalate "," (result.scratch.map toString)
  return s!"{initialized.scratch.length} {render a} {render b} {nentries next} {next.frozen} {total}:{scratch}"
