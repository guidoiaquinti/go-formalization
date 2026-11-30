import GoLean.Compiler.IRNameFields
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IRNameFields

private def wire (n : Metadata) : String :=
  s!"{n.subOp.toNat}:{n.offset}:{n.pragma.toNat}"

def main : IO Unit := runTuple fun row => do
  let [op, offset, flags, nextOp, nextOffset, nextFlags, tag] := row
    | throw (IO.userError "expected name field projections and replacements")
  let n : Metadata := ⟨← wordInput 8 op, offset, ← wordInput 16 flags⟩
  let x ← wordInput 8 nextOp
  let y ← wordInput 16 nextFlags
  let receiver := if tag = 0 then none else some tag.toNat
  let read : Metadata := ⟨subOp n, frameOffset n, pragma n⟩
  return String.intercalate "/" [toString ((nameIdentity receiver).getD 0), wire read,
    wire (setSubOp n x), wire (setFrameOffset n nextOffset), wire (setPragma n y)]
