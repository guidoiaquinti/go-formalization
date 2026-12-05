import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Backtrack

open GoLean.Regexp.Backtrack
open GoLean.Regexp.Match (Compiled)
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def decode : Nat → List Int → List Inst
  | fuel+1, op :: out :: arg :: runeCount :: rest =>
    let runes := (rest.take runeCount.toNat).toArray
    ⟨op.toNat, out.toNat, arg.toNat, runes⟩ :: decode fuel (rest.drop runeCount.toNat)
  | _, _ => []

private def render (value : Option (List Int)) : String :=
  (value.map fun v => "[" ++ String.intercalate "," (v.map toString) ++ "]").getD "nil"

def main : IO Unit := runTuple fun row => do
  let start :: cond :: longest :: count :: pos :: dst :: length :: rest := row
    | throw (IO.userError "expected regexp backtrack fixture")
  let input := (rest.take length.toNat).map Int.toNat
  let code := (decode rest.length (rest.drop length.toNat)).toArray
  let p : Compiled := ⟨code, start.toNat, cond.toNat, 0, longest = 1⟩
  let dest := if dst = 0 then none else if dst = 1 then some [] else some [99]
  let direct := tryBacktrack p input start.toNat pos.toNat count.toNat
  return render (backtrack p input pos.toNat count.toNat dest) ++ " " ++ render direct
