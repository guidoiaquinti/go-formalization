import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.TagIsExpr

private def encode (result : Except Unit (Option (List (BitVec 8)))) : String :=
  match result with
  | .error _ => "panic"
  | .ok none => "nil"
  | .ok (some bytes) =>
    String.intercalate " " ("tag" :: bytes.map (fun b => toString b.toNat))

private def encodePair (result : Except Unit (Option (List (BitVec 8) × List (BitVec 8)))) :
    String :=
  match result with
    | .error _ => "panic"
    | .ok none => "nil"
    | .ok (some (x, y)) => encode (.ok (some x)) ++ " & " ++ encode (.ok (some y))

def main : IO Unit := runTuple fun row => do
  let present :: bytes := row | throw (IO.userError "expected receiver flag")
  let tag ← bytes.mapM (wordInput 8)
  let receiver := if present == 0 then none else some tag
  let tagResult := GoLean.Go.Build.Constraint.tagIsExpr receiver
  let notResult := GoLean.Go.Build.Constraint.notIsExpr receiver
  let andResult := GoLean.Go.Build.Constraint.andIsExpr (receiver.map (fun x => (x, [])))
  let orResult := GoLean.Go.Build.Constraint.orIsExpr (receiver.map (fun x => (x, [])))
  let constructor := match receiver with
    | none => "skip"
    | some bytes => encode (.ok (some (GoLean.Go.Build.Constraint.makeTag bytes).bytes))
  let negation := GoLean.Go.Build.Constraint.makeNot receiver
  let conjunction := GoLean.Go.Build.Constraint.makeAnd receiver (some [])
  let disjunction := GoLean.Go.Build.Constraint.makeOr (some []) receiver
  let orChildren := encode (.ok disjunction.left) ++ " | " ++ encode (.ok disjunction.right)
  let children := encode (.ok conjunction.left) ++ " & " ++ encode (.ok conjunction.right)
  return String.intercalate " | " [encode tagResult, encode notResult, encodePair andResult,
    encodePair orResult, constructor, "not " ++ encode (.ok negation.child), "and " ++ children, "or " ++ orChildren]
