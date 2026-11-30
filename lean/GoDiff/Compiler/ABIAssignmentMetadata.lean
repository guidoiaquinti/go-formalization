import GoLean.Compiler.ABIAssignmentMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.ABIAssignmentMetadata

private def wire (xs : Assignments) : String :=
  s!"{xs.nilSlice}:{xs.capacity}:{String.intercalate "," (xs.offsets.map toString)}"

def main : IO Unit := runTuple fun row => do
  let n :: inCap :: inNil :: outCap :: outNil :: inIndex :: outIndex ::
      off :: ints :: floats :: reg :: rest := row |
    throw (IO.userError "expected assignment slices and register metadata")
  let a : AssignmentInfo := ⟨⟨rest.take n.toNat, inCap.toNat, inNil != 0⟩,
    ⟨rest.drop n.toNat, outCap.toNat, outNil != 0⟩⟩
  let inAt := (inParam a inIndex.toNat).map toString |>.getD "-"
  let outAt := (outParam a outIndex.toNat).map toString |>.getD "-"
  return s!"{wire (inParams a)}|{wire (outParams a)}|{inAt}|{outAt}|{assignmentOffset off}|{registerString ints.toNat floats.toNat reg.toNat}"
