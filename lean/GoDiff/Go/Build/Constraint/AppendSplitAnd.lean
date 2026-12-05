import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.AppendSplitAnd

open GoLean.Go.Build.Constraint

def main : IO Unit := runTuple fun row => do
  let size :: tokens := row | throw (IO.userError "expected initial length and tree")
  let initial := (tokens.take size.toNat).map Int.toNat
  let mut stack : List SplitTree := []
  for token in tokens.drop size.toNat do
    if token == -1 then
      let right :: left :: rest := stack | throw (IO.userError "missing branch children")
      stack := .branch left right :: rest
    else
      stack := .leaf token.toNat :: stack
  let [tree] := stack | throw (IO.userError "expected one tree")
  let conjunction := String.intercalate " " ((appendSplitAnd initial tree).map toString)
  let disjunction := String.intercalate " " ((appendSplitOr initial tree).map toString)
  return conjunction ++ " | " ++ disjunction
