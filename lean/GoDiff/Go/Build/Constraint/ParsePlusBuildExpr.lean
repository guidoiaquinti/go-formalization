import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.ParsePlusBuildExpr

open GoLean.Go.Build.Constraint

private def encode : LegacyExpr → List Int
  | .tag bytes => bytes.map Int.ofNat ++ [-4]
  | .neg child => encode child ++ [-1]
  | .conj left right => encode left ++ encode right ++ [-2]
  | .disj left right => encode left ++ encode right ++ [-3]

def main : IO Unit := runTuple fun row => do
  let 0 :: tokens := row | throw (IO.userError "expected legacy expression row")
  let mut clauses := []
  let mut literals := []
  let mut bytes := []
  for token in tokens do
    if token == -3 then
      clauses := literals.reverse :: clauses
      literals := []
    else if token < 0 then
      literals := (bytes.reverse, token == -1) :: literals
      bytes := []
    else
      bytes := token.toNat :: bytes
  match parsePlusBuildExpr clauses.reverse with
  | .error _ => return "complex"
  | .ok expr => return String.intercalate " " ((encode expr).map toString)
