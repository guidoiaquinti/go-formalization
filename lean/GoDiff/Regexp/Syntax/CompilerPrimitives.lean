import GoLean.Regexp.Syntax.CompilerPrimitives
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.CompilerPrimitives
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def insts : List Int → Array Inst → Option (Array Inst)
  | [], result => some result
  | opcode :: out :: arg :: remaining, result =>
    insts remaining (result.push ⟨opcode.toNat, out.toNat, arg.toNat, #[]⟩)
  | _, _ => none

private def linkWire (list : LinkList) : String := s!"{list.head},{list.tail}"
private def fragmentWire (f : Fragment) : String := s!"{f.index},{linkWire f.exits},{f.nullable}"

private def programWire (p : Program) : String :=
  s!"{p.start},{p.numCap}:" ++ String.intercalate ";" (p.instructions.toList.map fun i =>
    s!"{i.op},{i.out},{i.arg}")

private def receipt (format : α → String) (r : Update α) : String :=
  s!"{r.failure}:{format r.value}:{programWire r.program}"

def main : IO Unit := runTuple fun row => do
  let bits :: opcode :: arg :: start :: captures :: lh :: lt :: rh :: rt :: target :: rest := row
    | throw (IO.userError "expected compiler primitive fixture")
  let some body := insts rest #[] | throw (IO.userError "invalid instruction fields")
  let p : Program := ⟨body, start, captures⟩
  let left : LinkList := ⟨lh.toNat, lt.toNat⟩
  let right : LinkList := ⟨rh.toNat, rt.toNat⟩
  return String.intercalate "|" [
    linkWire (makePatchList target.toNat), programWire init, fragmentWire (fail p),
    receipt fragmentWire (addInst p opcode.toNat), receipt fragmentWire (nop p),
    receipt fragmentWire (capture p bits.toNat arg.toNat),
    receipt (fun _ => "") (patch p left target.toNat), receipt linkWire (append p left right)]
