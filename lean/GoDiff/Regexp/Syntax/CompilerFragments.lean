import GoLean.Regexp.Syntax.CompilerPrimitives
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.CompilerPrimitives
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def instructions : List Int → Array Inst → Option (Array Inst)
  | [], result => some result
  | op :: out :: arg :: rest, result =>
    instructions rest (result.push ⟨op.toNat, out.toNat, arg.toNat, #[]⟩)
  | _, _ => none

private def receipt (r : Update Fragment) : String :=
  let f := r.value
  let p := r.program
  let code := String.intercalate ";" (p.instructions.toList.map fun i => s!"{i.op},{i.out},{i.arg}")
  s!"{r.failure}:{f.index},{f.exits.head},{f.exits.tail},{f.nullable}:{p.start},{p.numCap}:{code}"

def main : IO Unit := runTuple fun row => do
  let start :: caps :: li :: lh :: lt :: ln :: ri :: rh :: rt :: rn :: ng :: op :: rest := row
    | throw (IO.userError "expected compiler fragment fixture")
  let some code := instructions rest #[] | throw (IO.userError "invalid instruction fields")
  let p : Program := ⟨code, start, caps⟩
  let left : Fragment := ⟨li.toNat, ⟨lh.toNat, lt.toNat⟩, ln != 0⟩
  let right : Fragment := ⟨ri.toNat, ⟨rh.toNat, rt.toNat⟩, rn != 0⟩
  let nongreedy := ng != 0
  return String.intercalate "|" <| ([
    concat p left right, alternate p left right,
    quest p left nongreedy, loop p left nongreedy, star p left nongreedy,
    plus p left nongreedy, emptyWidth p op.toNat]).map receipt
