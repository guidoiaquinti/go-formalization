import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileLines

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let present :: cap :: offsets := row | throw (IO.userError "expected line-table fixture")
  let table : Option LineTable := if present = 0 then none else some ⟨offsets, cap.toNat⟩
  let shown := match fileLines table with
    | none => "nil"
    | some lines => s!"{lines.capacity} [{String.intercalate "," (lines.offsets.map toString)}]"
  return s!"{fileLineCount table} {shown}"
