import GoLean.Regexp.Syntax.AlternationClasses
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.AlternationClasses

private def expr (data : List Nat) : Expression × List Nat :=
  match data with
  | op :: flags :: len :: rest => (⟨op,flags,rest.take len⟩,rest.drop len)
  | _ => (default,[])

private def showExpr (x : Expression) : String :=
  s!"{x.op},{x.flags}/" ++ String.intercalate "," (x.runes.map toString)

private def snapStack (stack : Stack) : String :=
  String.intercalate ":" (stack.map fun (id, x) => s!"{id}={showExpr x}")

def main : IO Unit := runTuple fun row => do
  let capacity :: count :: bar :: free :: args := row.map Int.toNat
    | throw (IO.userError "expected alternation class row")
  let (cleanable, args) := expr args
  let (left, args) := expr args
  let (right, args) := expr args
  let (bottom, _) := expr args
  let cleaned := cleanAlt cleanable capacity
  let mergeRight := if right.op == 2 then left else right
  let (dst, src) := if left.op ≥ mergeRight.op then (left,mergeRight) else (mergeRight,left)
  let merged := mergeCharClass dst src
  let stack : Stack := [(1,bottom),(2,left),(3,⟨bar,0,[]⟩),(4,right)]
  let swapped := swapVerticalBar (stack.drop (4-count))
  let freeHead := if swapped.freed != 0 then swapped.freed else free
  return s!"{showExpr cleaned.expression}:{cleaned.origin}|{showExpr merged}|{swapped.swapped},{freeHead},{swapped.freed};{snapStack swapped.stack}"
