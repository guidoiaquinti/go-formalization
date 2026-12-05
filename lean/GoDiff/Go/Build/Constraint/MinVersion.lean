import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.MinVersion

open GoLean.Go.Build.Constraint

def main : IO Unit := runTuple fun row => do
  let minInt :: sign :: count :: rest := row | throw (IO.userError "expected version profile")
  let versions := (rest.take count.toNat).toArray
  let mut stack : List VersionExpr := []
  for token in rest.drop count.toNat do
    match token with
    | -4 => stack := .absent :: stack
    | -1 =>
      let child :: tail := stack | throw (IO.userError "missing negation child")
      stack := .neg child :: tail
    | -2 | -3 =>
      let right :: left :: tail := stack | throw (IO.userError "missing binary children")
      stack := (if token == -2 then .conj left right else .disj left right) :: tail
    | _ =>
      let some version := versions[token.toNat]? | throw (IO.userError "unknown tag index")
      stack := .tag version :: stack
  let [expr] := stack | throw (IO.userError "expected one tree")
  return s!"{minVersion minInt expr sign}|{goVersion minInt expr}"
