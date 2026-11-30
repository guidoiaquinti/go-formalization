import GoLean.Compiler.IRMiniInit
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IRMiniInit

private def view (tag len cap : Int) : View :=
  ⟨if tag = 0 then none else some tag.toNat, len.toNat, cap.toNat⟩

private def wire (v : View) : String :=
  s!"{v.backing.getD 0}:{v.len}:{v.cap}"

def main : IO Unit := runTuple fun row => do
  let [a, al, ac, b, bl, bc, tag] := row
    | throw (IO.userError "expected two initializer slices and a receiver tag")
  let n : Node := ⟨view a al ac, tag.toNat⟩
  let x := view b bl bc
  let (ep, er, ew) := exprPtrInit n x
  let (sp, sr, sw) := stmtPtrInit n x
  let es := exprSetInit n x
  let ss := stmtSetInit n x
  return String.intercalate "/" [
    wire (exprInit n), wire es.init, toString es.tag, toString ep, wire er, wire ew.init, toString ew.tag,
    wire (stmtInit n), wire ss.init, toString ss.tag, toString sp, wire sr, wire sw.init, toString sw.tag]
