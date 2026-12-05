import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.PlusBuildLines

open GoLean.Go.Build.Constraint

private def encodeTree : BoolExpr → List Int
  | .tag id => [Int.ofNat id]
  | .neg child => encodeTree child ++ [-1]
  | .conj left right => encodeTree left ++ encodeTree right ++ [-2]
  | .disj left right => encodeTree left ++ encodeTree right ++ [-3]

def main : IO Unit := runTuple fun row => do
  let negate :: tokens := row | throw (IO.userError "expected polarity and tree")
  let mut stack : List BoolExpr := []
  for token in tokens do
    match token with
    | -1 =>
      let child :: rest := stack | throw (IO.userError "missing negation child")
      stack := .neg child :: rest
    | -2 | -3 =>
      let right :: left :: rest := stack | throw (IO.userError "missing binary children")
      stack := (if token == -2 then .conj left right else .disj left right) :: rest
    | _ => stack := .tag token.toNat :: stack
  let [expr] := stack | throw (IO.userError "expected one tree")
  let normalized := String.intercalate " " ((encodeTree (pushNot expr (negate == 1))).map toString)
  let lines := match plusBuildLines toString expr with
    | .error _ => "complex"
    | .ok lines => String.intercalate "|" lines
  return normalized ++ "|" ++ lines
