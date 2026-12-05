import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.ParseAnd

open GoLean.Go.Build.Constraint

private def render (operator : String) : AndOperand String → String
  | .term value => value
  | .join left right => "(" ++ render operator left ++ operator ++ render operator right ++ ")"

def main : IO Unit := runTuple fun row => do
  let mode :: endOffset :: lookahead :: tokens := row | throw (IO.userError "expected operand profile")
  let operand := fun n : Int =>
    if n < 0 then Except.error endOffset else Except.ok ("a" ++ toString n)
  let conjunction := fun group : List Int => do
    let first :: rest := group | throw endOffset
    return render "&&" (← parseAnd (operand first) (rest.map operand))
  let result := if mode == 0 then conjunction tokens else do
    let first :: rest := tokens.splitOn (-2) | throw endOffset
    return render "||" (← parseOr (conjunction first) (rest.map conjunction))
  let chain := match result with
    | .ok expr => expr
    | .error offset => s!"error {offset} unexpected end of expression"
  if mode == 0 then return chain
  let token := if lookahead == 1 then ")" else if lookahead == 2 then "a0" else ""
  let parsed := result.map (fun expr => (expr, endOffset.toNat - token.utf8ByteSize, token))
  let (expr, problem) := parseExpr (parsed.mapError (fun offset =>
    (offset.toNat, "unexpected end of expression")))
  let errorText := match problem with
    | none => "ok"
    | some (offset, message) => s!"error {offset} {message}"
  return chain ++ "#" ++ expr.getD "-" ++ "|" ++ errorText
