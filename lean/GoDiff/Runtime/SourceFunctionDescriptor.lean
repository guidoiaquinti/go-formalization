import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.SourceFunctionDescriptor

open GoLean.Runtime.SourceFunctionDescriptor

def main : IO Unit := runTuple fun row => do
  let [present, moduleIdentity, offset, line, kind] := row
    | throw (IO.userError "incomplete source descriptor profile")
  let output := srcFunc (present == 1) ⟨moduleIdentity.toNat, offset, line, kind.toNat⟩
  return s!"{output.moduleIdentity} {output.nameOffset} {output.startLine} {output.functionID}"
